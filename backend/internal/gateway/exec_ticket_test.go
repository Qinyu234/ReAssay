package gateway

import (
	"context"
	"errors"
	"strings"
	"testing"
)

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

func TestConsumeExecTicketPredicateMatrix(t *testing.T) {
	cases := []struct {
		name     string
		override func(*fakeTicket)
		wantCode string
	}{

		{"all predicates hold", nil, ""},

		{"already consumed", func(t *fakeTicket) { t.consumed = 1 }, ErrTicketConsumed},

		{"ticket expired exactly now", func(t *fakeTicket) { t.expiresAtMs = testNowMs }, ErrTicketExpired},
		{"ticket expired in the past", func(t *fakeTicket) { t.expiresAtMs = testNowMs - 1 }, ErrTicketExpired},

		{"turn revoked", func(t *fakeTicket) { t.revoked = 1 }, ErrTurnRevoked},

		{"turn token expired", func(t *fakeTicket) { t.turnExpMs = testNowMs }, ErrTurnRevoked},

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

	if !strings.Contains(consumeExecTicketSQL, "UPDATE "+execTicketTable) {
		t.Error("consume statement must be a single UPDATE over exec_tickets")
	}

	if strings.HasPrefix(strings.TrimSpace(consumeExecTicketSQL), "SELECT") {
		t.Error("consume statement must be an UPDATE, not a read")
	}
	if strings.Contains(consumeExecTicketSQL, ";") {
		t.Error("consume statement must be a single statement; a second statement would break atomicity")
	}
}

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

func TestClassifyRefusalAllPredicatesHoldIsABug(t *testing.T) {
	notRevoked := 0
	liveTurn := testNowMs + 1000
	ready := execReadyState
	assertPanics(t, "every consume predicate holds", func() {
		classifyRefusal("tkt_1", testNowMs, 0, testNowMs+1000, &notRevoked, &liveTurn, &ready)
	})
}

func TestClassifyRefusalNilTurnFailsClosed(t *testing.T) {
	got := classifyRefusal("tkt_1", testNowMs, 0, testNowMs+1000, nil, nil, nil)
	if got == nil {
		t.Fatal("missing turn/session rows were treated as consumable")
	}
	if got.Code != ErrTurnRevoked {
		t.Fatalf("code = %s, want %s", got.Code, ErrTurnRevoked)
	}
}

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
