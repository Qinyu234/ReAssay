package gateway

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// This file pins exec-ticket consumption: the second security kill-zone.
//
// Every predicate in schema_and_contracts.md §3 is asserted in BOTH directions —
// a ticket that satisfies it is consumed, a ticket that violates only that
// predicate is refused with the matching machine code. A one-directional test would
// let a mutation that drops a WHERE clause survive, which is precisely the
// revocation-TOCTOU bug the single UPDATE exists to prevent.
//
// The fake engine applies the same predicates in Go (a differential reference), so
// a change to either side makes the two disagree.

// ticketFixture builds a fully valid ticket at the fixed test clock.
func ticketFixture(overrides func(*fakeTicket)) map[string]*fakeTicket {
	t := &fakeTicket{
		consumed:    0,
		expiresAtMs: testNowMs + 60_000,
		revoked:     0,
		turnExpMs:   testNowMs + 60_000,
		waitState:   execReadyState,
	}
	if overrides != nil {
		overrides(t)
	}
	return map[string]*fakeTicket{"tkt_1": t}
}

// TestConsumeExecTicketPredicateMatrix is the both-directions table.
func TestConsumeExecTicketPredicateMatrix(t *testing.T) {
	cases := []struct {
		name     string
		override func(*fakeTicket)
		wantCode string
	}{
		// --- the accepting arm: every predicate satisfied
		{"all predicates hold", nil, ""},

		// --- consumed = 0
		{"already consumed", func(t *fakeTicket) { t.consumed = 1 }, ErrTicketConsumed},

		// --- expires_at_ms > now
		{"ticket expired exactly now", func(t *fakeTicket) { t.expiresAtMs = testNowMs }, ErrTicketExpired},
		{"ticket expired in the past", func(t *fakeTicket) { t.expiresAtMs = testNowMs - 1 }, ErrTicketExpired},

		// --- turn_tokens.revoked = 0
		{"turn revoked", func(t *fakeTicket) { t.revoked = 1 }, ErrTurnRevoked},

		// --- turn_tokens.expires_at_ms > now
		{"turn token expired", func(t *fakeTicket) { t.turnExpMs = testNowMs }, ErrTurnRevoked},

		// --- sessions.wait_state = 'Ready'
		{"session waiting on tool", func(t *fakeTicket) { t.waitState = "WaitingTool" }, ErrSessionNotReady},
		{"session waiting on human", func(t *fakeTicket) { t.waitState = "WaitingHuman" }, ErrSessionNotReady},
		{"session stopped", func(t *fakeTicket) { t.waitState = "Stopped" }, ErrSessionNotReady},
		{"session state empty", func(t *fakeTicket) { t.waitState = "" }, ErrSessionNotReady},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine := newFakeEngine(ticketFixture(tc.override))
			_, err := ConsumeExecTicket(context.Background(), engine, TicketRef{TicketID: "tkt_1"})

			if tc.wantCode == "" {
				if err != nil {
					t.Fatalf("valid ticket refused with %s (%v)", err.Code, err.Detail)
				}
				if engine.tickets["tkt_1"].consumed != 1 {
					t.Fatal("success reported but the row was not marked consumed")
				}
				return
			}
			if err == nil {
				t.Fatalf("ticket was consumed despite a violated predicate; the gate is open")
			}
			if err.Code != tc.wantCode {
				t.Fatalf("code = %s, want %s", err.Code, tc.wantCode)
			}
			// A refusal must not change the row. For the already-consumed case the
			// row legitimately stays at 1, so the invariant is "unchanged", not "0".
			wantConsumed := 0
			if tc.wantCode == ErrTicketConsumed {
				wantConsumed = 1
			}
			if got := engine.tickets["tkt_1"].consumed; got != wantConsumed {
				t.Fatalf("refused ticket consumed = %d, want %d (a refusal must not spend)", got, wantConsumed)
			}
		})
	}
}

// TestConsumeExecTicketIsSingleUse spends a ticket twice: the second call must fail
// with ErrTicketConsumed. This is the single-use invariant, not a predicate.
func TestConsumeExecTicketIsSingleUse(t *testing.T) {
	engine := newFakeEngine(ticketFixture(nil))

	first, err := ConsumeExecTicket(context.Background(), engine, TicketRef{TicketID: "tkt_1"})
	if err != nil {
		t.Fatalf("first consume: %v", err.Code)
	}
	if first.TicketID != "tkt_1" || first.ConsumedAtMs != testNowMs {
		t.Fatalf("result = %+v, want {tkt_1, %d}", first, testNowMs)
	}

	if _, err := ConsumeExecTicket(context.Background(), engine, TicketRef{TicketID: "tkt_1"}); err == nil {
		t.Fatal("second consume succeeded; the ticket is not single-use")
	} else if err.Code != ErrTicketConsumed {
		t.Fatalf("second consume code = %s, want %s", err.Code, ErrTicketConsumed)
	}
}

// TestConsumeExecTicketUnknown checks the missing-ticket arm, including the empty id
// which must never reach a statement.
func TestConsumeExecTicketUnknown(t *testing.T) {
	engine := newFakeEngine(ticketFixture(nil))

	if _, err := ConsumeExecTicket(context.Background(), engine, TicketRef{TicketID: "nope"}); err == nil {
		t.Fatal("unknown ticket consumed")
	} else if err.Code != ErrTicketNotFound {
		t.Fatalf("code = %s, want %s", err.Code, ErrTicketNotFound)
	}
	if _, err := ConsumeExecTicket(context.Background(), engine, TicketRef{}); err == nil {
		t.Fatal("empty ticket id consumed")
	} else if err.Code != ErrTicketNotFound {
		t.Fatalf("empty id code = %s, want %s", err.Code, ErrTicketNotFound)
	}
}

// TestConsumeExecTicketEngineFailure checks a driver error maps to ErrInternal and
// never consumes. A swallowed error here would silently spend authority.
func TestConsumeExecTicketEngineFailure(t *testing.T) {
	engine := newFakeEngine(ticketFixture(nil))
	engine.execErr = errors.New("disk I/O error")

	if _, err := ConsumeExecTicket(context.Background(), engine, TicketRef{TicketID: "tkt_1"}); err == nil {
		t.Fatal("engine failure produced success")
	} else if err.Code != ErrInternal {
		t.Fatalf("code = %s, want %s", err.Code, ErrInternal)
	}
	if engine.tickets["tkt_1"].consumed != 0 {
		t.Fatal("engine failure still consumed the ticket")
	}
}

// TestConsumeExecTicketRowsAffectedAnomalies proves the helper refuses to guess: a
// zero-row update with every predicate satisfied is a bug (panic with the invariant
// named), and a multi-row update for a PRIMARY KEY lookup is too.
func TestConsumeExecTicketRowsAffectedAnomalies(t *testing.T) {
	t.Run("zero rows with all predicates true panics", func(t *testing.T) {
		engine := newFakeEngine(ticketFixture(nil))
		zero := int64(0)
		engine.rowsOverride = &zero
		assertPanics(t, "every consume predicate holds", func() {
			_, _ = ConsumeExecTicket(context.Background(), engine, TicketRef{TicketID: "tkt_1"})
		})
	})
	t.Run("two rows for one ticket_id panics", func(t *testing.T) {
		engine := newFakeEngine(ticketFixture(nil))
		two := int64(2)
		engine.rowsOverride = &two
		assertPanics(t, "updated", func() {
			_, _ = ConsumeExecTicket(context.Background(), engine, TicketRef{TicketID: "tkt_1"})
		})
	})
}

// TestConsumeSQLEncodesEveryPredicate is the mutation guard for the SQL text itself.
// The fake engine proves the Go classification; this proves the statement that will
// actually run carries all five schema §3 predicates. Deleting any one of them from
// the constant makes this test fail even though the fake would still "work".
func TestConsumeSQLEncodesEveryPredicate(t *testing.T) {
	required := []struct {
		fragment string
		why      string
	}{
		{"t.consumed = 0", "single-use: a spent ticket must not be re-spendable"},
		{"t.expires_at_ms > ?", "ticket expiry (expiry resolves to deny)"},
		{"tt.revoked      = 0", "turn revocation closes the gate"},
		{"tt.expires_at_ms > ?", "turn token expiry closes the gate"},
		{"s2.wait_state    = 'Ready'", "the session must be Ready to execute"},
		{"tt.token_sha256 = t.token_sha256", "the turn token must be the ticket's own"},
		{"tt.grant_id     = t.grant_id", "the grant must be the ticket's own"},
		{"tt.turn_id      = t.turn_id", "the turn must be the ticket's own"},
	}
	for _, req := range required {
		if !strings.Contains(consumeExecTicketSQL, req.fragment) {
			t.Errorf("consume statement is missing %q (%s)", req.fragment, req.why)
		}
	}
	// It must be an UPDATE, never a SELECT-then-write: the atomicity is the point.
	if !strings.Contains(consumeExecTicketSQL, "UPDATE "+execTicketTable) {
		t.Error("consume statement must be a single UPDATE over exec_tickets")
	}
	// The EXISTS subqueries are read-only predicates inside the one statement; what
	// must NOT appear is a bare top-level SELECT that a caller could run first.
	if strings.HasPrefix(strings.TrimSpace(consumeExecTicketSQL), "SELECT") {
		t.Error("consume statement must be an UPDATE, not a read")
	}
	if strings.Contains(consumeExecTicketSQL, ";") {
		t.Error("consume statement must be a single statement; a second statement would break atomicity")
	}
}

// TestClassifyRefusalOrder pins the precedence: when several predicates fail at
// once, the reported reason is the most specific actionable one. Both directions
// are covered by asserting the non-chosen codes are NOT returned.
func TestClassifyRefusalOrder(t *testing.T) {
	revoked := 1
	notRevoked := 0
	expiredTurn := testNowMs - 1
	liveTurn := testNowMs + 1000
	stopped := "Stopped"

	cases := []struct {
		name      string
		consumed  int
		ticketExp int64
		revoked   *int
		turnExp   *int64
		waitState *string
		want      string
	}{
		{"consumed beats everything", 1, testNowMs - 1, &revoked, &expiredTurn, &stopped, ErrTicketConsumed},
		{"ticket expiry beats revocation", 0, testNowMs, &revoked, &expiredTurn, &stopped, ErrTicketExpired},
		{"revocation beats turn expiry", 0, testNowMs + 1000, &revoked, &expiredTurn, &stopped, ErrTurnRevoked},
		{"turn expiry beats wait state", 0, testNowMs + 1000, &notRevoked, &expiredTurn, &stopped, ErrTurnRevoked},
		{"wait state is last", 0, testNowMs + 1000, &notRevoked, &liveTurn, &stopped, ErrSessionNotReady},
	}
	for _, tc := range cases {
		got := classifyRefusal("tkt_1", testNowMs, tc.consumed, tc.ticketExp, tc.revoked, tc.turnExp, tc.waitState)
		gotCode := ""
		if got != nil {
			gotCode = got.Code
		}
		if gotCode != tc.want {
			t.Errorf("%s: code = %s, want %s", tc.name, gotCode, tc.want)
		}
	}
}

// TestClassifyRefusalAllPredicatesHoldIsABug: classifyRefusal is only ever called
// after a zero-row UPDATE, so a fully satisfiable state means the engine lied about
// RowsAffected. That must panic with the invariant named, never return a soft error
// a caller could treat as "deny and move on".
func TestClassifyRefusalAllPredicatesHoldIsABug(t *testing.T) {
	notRevoked := 0
	liveTurn := testNowMs + 1000
	ready := execReadyState
	assertPanics(t, "every consume predicate holds", func() {
		classifyRefusal("tkt_1", testNowMs, 0, testNowMs+1000, &notRevoked, &liveTurn, &ready)
	})
}

// TestClassifyRefusalNilTurnFailsClosed: a ticket whose turn_token or session row is
// missing must never be consumable. The FK makes this unreachable in SQLite, so a nil
// here means a broken engine — fail closed, never open.
func TestClassifyRefusalNilTurnFailsClosed(t *testing.T) {
	got := classifyRefusal("tkt_1", testNowMs, 0, testNowMs+1000, nil, nil, nil)
	if got == nil {
		t.Fatal("missing turn/session rows were treated as consumable")
	}
	if got.Code != ErrTurnRevoked {
		t.Fatalf("code = %s, want %s", got.Code, ErrTurnRevoked)
	}
}

// assertPanics asserts that fn panics and that the panic message names want.
func assertPanics(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected a panic naming %q; got none", want)
		}
		msg, ok := r.(string)
		if !ok {
			t.Fatalf("panic value is %T, want string", r)
		}
		if !strings.Contains(msg, want) {
			t.Fatalf("panic %q does not name %q", msg, want)
		}
	}()
	fn()
}
