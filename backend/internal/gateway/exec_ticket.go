package gateway

import (
	"context"
	"fmt"
)

const execTicketTable = "exec_tickets"

const (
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

const execReadyState = "Ready"

type rowScanner interface {
	Scan(dest ...any) error
}

type ExecEngine interface {
	ExecUpdate(ctx context.Context, query string, args ...any) (int64, error)

	QueryRow(ctx context.Context, query string, args ...any) rowScanner

	NowMs() int64
}

type TicketRef struct {
	TicketID string
}

type ConsumeResult struct {
	TicketID string

	ConsumedAtMs int64
}

func ConsumeExecTicket(ctx context.Context, engine ExecEngine, ref TicketRef) (ConsumeResult, *Error) {
	if engine == nil {
		panic("gateway: invariant violated: ConsumeExecTicket needs an engine")
	}
	if ref.TicketID == "" {
		return ConsumeResult{}, errorf(ErrTicketNotFound, "reason", "empty ticket_id")
	}
	now := engine.NowMs()
	// SAFETY: one atomic UPDATE carries all five schema §3 predicates; a revoke

	affected, err := engine.ExecUpdate(ctx, consumeExecTicketSQL, ref.TicketID, now, now)
	if err != nil {
		return ConsumeResult{}, wrapExec(err)
	}
	if affected == 1 {
		return ConsumeResult{TicketID: ref.TicketID, ConsumedAtMs: now}, nil
	}
	if affected > 1 {

		panic("gateway: invariant violated: consuming one ticket_id updated " +
			fmt.Sprint(affected) + " rows")
	}
	return ConsumeResult{}, explainRefusal(ctx, engine, ref.TicketID, now)
}

func wrapExec(err error) *Error {
	return errorf(ErrInternal, "reason", "exec ticket update failed", "cause", fmt.Sprint(err))
}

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

		return errorf(ErrTicketNotFound, "ticket_id", ticketID)
	}
	return classifyRefusal(ticketID, now, consumed, ticketExp, revoked, turnExp, waitState)
}

func classifyRefusal(ticketID string, now int64, consumed int, ticketExp int64,
	revoked *int, turnExp *int64, waitState *string) *Error {

	switch {
	case consumed == 1:
		return errorf(ErrTicketConsumed, "ticket_id", ticketID)
	case ticketExp <= now:
		return errorf(ErrTicketExpired, "ticket_id", ticketID, "expires_at_ms", ticketExp)
	case revoked == nil || turnExp == nil || waitState == nil:

		return errorf(ErrTurnRevoked, "ticket_id", ticketID, "reason", "turn token or session is gone")
	case *revoked != 0:
		return errorf(ErrTurnRevoked, "ticket_id", ticketID)
	case *turnExp <= now:

		return errorf(ErrTurnRevoked, "ticket_id", ticketID, "reason", "turn token expired")
	case *waitState != execReadyState:
		return errorf(ErrSessionNotReady, "ticket_id", ticketID, "wait_state", *waitState)
	default:

		panic("gateway: invariant violated: ticket " + ticketID +
			" refused but every consume predicate holds")
	}
}
