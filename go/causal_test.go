package main

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func currentPin(t *testing.T, server *Server) string {
	t.Helper()
	latest, ok := server.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("no checkpoint to pin")
	}
	return latest.ID
}

func worldText(t *testing.T, server *Server, path string) string {
	t.Helper()
	blob := server.Journal.Projected()[path]
	if blob == "" {
		t.Fatalf("no blob for %s", path)
	}
	body, err := server.Store.Get(blob)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestStaleWriteIsRejected(t *testing.T) {
	_, server := testHTTPServer(t)
	pin := currentPin(t, server)

	if _, err := server.dispatchAt("save", "a.md", "B write\n", pin); err != nil {
		t.Fatalf("B's write with a fresh pin must succeed: %v", err)
	}
	if _, err := server.dispatchAt("save", "a.md", "A write\n", pin); !errors.Is(err, errSuperseded) {
		t.Fatalf("A's write on the pin B already advanced must be rejected, got %v", err)
	}
	if got := worldText(t, server, "a.md"); got != "B write\n" {
		t.Fatalf("a stale write must not overwrite B, got %q", got)
	}
	if frames := len(server.Journal.Snapshots()); frames != 2 {
		t.Fatalf("the rejected write must not append a frame, got %d", frames)
	}
}

func TestFreshPinSucceedsAfterB(t *testing.T) {
	_, server := testHTTPServer(t)
	if _, err := server.dispatchAt("save", "a.md", "B write\n", currentPin(t, server)); err != nil {
		t.Fatal(err)
	}
	if _, err := server.dispatchAt("save", "a.md", "A write\n", currentPin(t, server)); err != nil {
		t.Fatalf("a write refreshed after B must succeed: %v", err)
	}
	if got := worldText(t, server, "a.md"); got != "A write\n" {
		t.Fatalf("refreshed write must land, got %q", got)
	}
}

func TestUnpinnedWriteStaysCompatible(t *testing.T) {
	_, server := testHTTPServer(t)
	if _, err := server.dispatch("save", "a.md", "legacy write\n"); err != nil {
		t.Fatalf("an unpinned write must keep the legacy API working: %v", err)
	}
	if got := worldText(t, server, "a.md"); got != "legacy write\n" {
		t.Fatalf("unpinned write lost, got %q", got)
	}
}

func TestEditPagePublishesPin(t *testing.T) {
	ts, server := testHTTPServer(t)
	resp, err := http.Get(ts.URL + "/edit?path=a.md")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `id="edit-base" type="hidden" name="base" value="`+currentPin(t, server)+`"`) {
		t.Fatal("the edit form must carry the full read-time frame id as its pin")
	}
}

func TestEditSaveStaleReturnsConflict(t *testing.T) {
	ts, server := testHTTPServer(t)
	pin := currentPin(t, server)
	form := func(body string) url.Values {
		return url.Values{"path": {"a.md"}, "body": {body}, "base": {pin}}
	}
	first, err := http.PostForm(ts.URL+"/ui/edit/save", form("B write\n"))
	if err != nil {
		t.Fatal(err)
	}
	first.Body.Close()

	resp, err := http.PostForm(ts.URL+"/ui/edit/save", form("A write\n"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("a stale save must be 409, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "superseded") {
		t.Fatalf("the conflict must name superseded, got %q", string(body))
	}
	if got := worldText(t, server, "a.md"); got != "B write\n" {
		t.Fatalf("the rejected save must not overwrite B, got %q", got)
	}
}

func TestEditInputRefreshesPinAndReportsStale(t *testing.T) {
	ts, server := testHTTPServer(t)
	pin := currentPin(t, server)
	form := func(body string) url.Values {
		return url.Values{"path": {"a.md"}, "body": {body}, "base": {pin}}
	}

	resp, err := http.PostForm(ts.URL+"/ui/edit/input", form("B write\n"))
	if err != nil {
		t.Fatal(err)
	}
	first, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(first), `hx-swap-oob="true"`) {
		t.Fatalf("a successful input must refresh the pin out of band, got %d / %q", resp.StatusCode, string(first))
	}
	next := currentPin(t, server)
	if next == pin || !strings.Contains(string(first), `value="`+next+`"`) {
		t.Fatal("the refreshed pin must be the new head frame")
	}

	resp, err = http.PostForm(ts.URL+"/ui/edit/input", form("A write\n"))
	if err != nil {
		t.Fatal(err)
	}
	second, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(second), "superseded") {
		t.Fatalf("a stale input must surface the conflict in the trace, got %d / %q", resp.StatusCode, string(second))
	}
	if strings.Contains(string(second), `hx-swap-oob="true"`) {
		t.Fatal("a stale input must not silently refresh the pin")
	}
	if got := worldText(t, server, "a.md"); got != "B write\n" {
		t.Fatalf("the stale input must not overwrite B, got %q", got)
	}
}
