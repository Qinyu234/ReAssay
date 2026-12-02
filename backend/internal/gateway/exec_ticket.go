package gateway

import (
	"context"
	"fmt"
)

// This file is the exec-ticket consumption helper: the second security kill-zone
// (with auth/routes), and the one place a turn's authority is spent.
//
// Semantics come from schema_and_contracts.md §3 verbatim:
//
//   "The PEP consumes it atomically inside one SQLite UPDATE verifying consumed = 0,
//    expires_at_ms > now, turn_tokens.revoked = 0, turn_tokens.expires_at_ms > now,
//    and sessions.wait_state = 'Ready' (closing revocation TOCTOU)."
//
// The WHERE clause IS the security policy. It is written as one statement with all
// five predicates so a concurrent revoke cannot slip between a read and a write —
// hence `UPDATE ... WHERE` and not `SELECT` followed by `UPDATE`.
//
// invariant: RowsAffected() == 1 is the only success signal. Zero rows means "the
// ticket was already spent, expired, revoked, or the session was not Ready", and
// the helper distinguishes which by a follow-up read purely to name the error. The
// authority decision was already made by the UPDATE.

// execTicketTable is the DDL table this helper consumes.
const execTicketTable = "exec_tickets"

// SQL text is kept as constants so tests can assert the exact predicates rather
// than a substring of a formatted string (mutation-resistant: changing a predicate
// changes a constant that a test pins).
const (
	// consumeExecTicketSQL spends a ticket atomically. Parameters, in order:
	// 1 ticket_id, 2 now_ms.
	consumeExecTicketSQL = `
UPDATE ` + execTicketTable + ` AS t
   SET consumed = 1
 WHERE t.ticket_id = ?
   AND t.consumed = 0
   AND t.expires_at_ms > ?
   AND EXISTS (
         SELECT 1
           FROM turn_tokens tt
           JOIN sessions s ON s.session_id = tt.session_id
          WHERE tt.token_sha256 = t.token_sha256
            AND tt.grant_id     = t.grant_id
            AND tt.turn_id      = t.turn_id
            AND tt.revoked      = 0
            AND tt.expires_at_ms > ?
       )
   AND EXISTS (
         SELECT 1
           FROM turn_tokens tt2
           JOIN sessions s2 ON s2.session_id = tt2.session_id
          WHERE tt2.token_sha256 = t.token_sha256
            AND tt2.grant_id     = t.grant_id
            AND tt2.turn_id      = t.turn_id
            AND s2.wait_state    = 'Ready'
       )`

	// ticketStateSQL reads the ticket's current state, used ONLY to name the
	// failure after a zero-row consume. It never authorises anything.
	ticketStateSQL = `
SELECT t.consumed,
       t.expires_at_ms,
       tt.revoked,
       tt.expires_at_ms,
       s.wait_state
  FROM ` + execTicketTable + ` AS t
  LEFT JOIN turn_tokens tt
         ON tt.token_sha256 = t.token_sha256
        AND tt.grant_id     = t.grant_id
        AND tt.turn_id      = t.turn_id
  LEFT JOIN sessions s ON s.session_id = tt.session_id
 WHERE t.ticket_id = ?`
)

// ExecStatus is the session wait state the ticket gate requires.
const execReadyState = "Ready"

// rowScanner is the one-method read surface the helper needs, satisfied by
// *sql.Row and by the in-memory fake. Keeping it to one method is what lets the
// helper be unit-tested without a database.
type rowScanner interface {
	Scan(dest ...any) error
}

// ExecEngine is the minimal store surface ticket consumption needs. It is
// deliberately one concept ("run this statement, tell me how many rows, give me a
// row") rather than the whole store.Engine, so the gateway does not depend on
// SQLite and tests use a fake with the same semantics.
//
// A concrete adapter over store.Engine is ~20 lines at integration:
//
//	func (a adapter) ExecTicket(ctx, args) (int64, error) { res, err := db.ExecContext(ctx, consumeExecTicketSQL, args...); ... }
type ExecEngine interface {
	// ExecUpdate runs a write statement and returns rows affected.
	ExecUpdate(ctx context.Context, query string, args ...any) (int64, error)
	// QueryRow runs a single-row read.
	QueryRow(ctx context.Context, query string, args ...any) rowScanner
	// NowMs is the injected clock, in the same epoch the DDL stores. Passing it in
	// keeps expiry comparisons on one clock (style.md §5.8).
	NowMs() int64
}

// TicketRef names the ticket to consume.
type TicketRef struct {
	TicketID string
}

// ConsumeResult reports a successful spend.
type ConsumeResult struct {
	TicketID string
	// ConsumedAtMs is the clock value the authority decision used, so the caller
	// can stamp audit rows with the same instant.
	ConsumedAtMs int64
}

// ConsumeExecTicket atomically spends a single-use ticket.
//
// On success exactly one row was updated and the ticket can never be spent again.
// On failure the returned *Error names which predicate refused it, using the
// contract's codes where they exist.
func ConsumeExecTicket(ctx context.Context, engine ExecEngine, ref TicketRef) (ConsumeResult, *Error) {
	if engine == nil {
		panic("gateway: invariant violated: ConsumeExecTicket needs an engine")
	}
	if ref.TicketID == "" {
		return ConsumeResult{}, errorf(ErrTicketNotFound, "reason", "empty ticket_id")
	}
	now := engine.NowMs()
	// SAFETY: one atomic UPDATE carries all five schema §3 predicates; a revoke
	// that lands mid-flight either wins before this statement or is seen by it.
	affected, err := engine.ExecUpdate(ctx, consumeExecTicketSQL, ref.TicketID, now, now)
	if err != nil {
		return ConsumeResult{}, wrapExec(err)
	}
	if affected == 1 {
		return ConsumeResult{TicketID: ref.TicketID, ConsumedAtMs: now}, nil
	}
	if affected > 1 {
		// ticket_id is the PRIMARY KEY; >1 row means the engine misbehaved.
		panic("gateway: invariant violated: consuming one ticket_id updated " +
			fmt.Sprint(affected) + " rows")
	}
	return ConsumeResult{}, explainRefusal(ctx, engine, ref.TicketID, now)
}

// wrapExec maps a driver failure to ErrInternal without leaking the statement.
func wrapExec(err error) *Error {
	return errorf(ErrInternal, "reason", "exec ticket update failed", "cause", fmt.Sprint(err))
}

// explainRefusal names why the consume updated nothing. It reads state only; the
// authority decision was already made by the UPDATE above.
func explainRefusal(ctx context.Context, engine ExecEngine, ticketID string, now int64) *Error {
	var (
		consumed  int
		ticketExp int64
		revoked   *int
		turnExp   *int64
		waitState *string
	)
	row := engine.QueryRow(ctx, ticketStateSQL, ticketID)
	if err := row.Scan(&consumed, &ticketExp, &revoked, &turnExp, &waitState); err != nil {
		// No such ticket (or an unreadable row): the ticket is not spendable.
		return errorf(ErrTicketNotFound, "ticket_id", ticketID)
	}
	return classifyRefusal(ticketID, now, consumed, ticketExp, revoked, turnExp, waitState)
}

// classifyRefusal is the pure decision table behind explainRefusal, split out so
// every branch is unit-tested without a fake engine. Order matters: it reports the
// reason a human can act on, preferring the most specific.
func classifyRefusal(ticketID string, now int64, consumed int, ticketExp int64,
	revoked *int, turnExp *int64, waitState *string) *Error {

	switch {
	case consumed == 1:
		return errorf(ErrTicketConsumed, "ticket_id", ticketID)
	case ticketExp <= now:
		return errorf(ErrTicketExpired, "ticket_id", ticketID, "expires_at_ms", ticketExp)
	case revoked == nil || turnExp == nil || waitState == nil:
		// The ticket references a turn_token or session that no longer exists; the
		// FK makes this unreachable in SQLite, so a nil here means a broken engine.
		return errorf(ErrTurnRevoked, "ticket_id", ticketID, "reason", "turn token or session is gone")
	case *revoked != 0:
		return errorf(ErrTurnRevoked, "ticket_id", ticketID)
	case *turnExp <= now:
		// The turn token expired: the authority is gone even though the ticket is
		// intact. Reported as turn revocation because that is what the operator
		// must re-establish.
		return errorf(ErrTurnRevoked, "ticket_id", ticketID, "reason", "turn token expired")
	case *waitState != execReadyState:
		return errorf(ErrSessionNotReady, "ticket_id", ticketID, "wait_state", *waitState)
	default:
		// Every predicate in the UPDATE is satisfied yet no row changed: the engine
		// lied about RowsAffected. That is a bug, not a client error.
		panic("gateway: invariant violated: ticket " + ticketID +
			" refused but every consume predicate holds")
	}
}
