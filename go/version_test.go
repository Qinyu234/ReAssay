package main

import (
	"strings"
	"testing"
)

// The version has to answer two questions a hand-edited constant cannot: when this
// binary was linked, and which bytes it is. Both come from the file being run, so
// they cannot describe a build that is not the one in front of you.

func TestVersionNamesTheBinaryByStampAndHash(t *testing.T) {
	stamp := buildStamp()
	if _, _, ok := ParseHLC(stamp); !ok {
		t.Fatalf("the build stamp must be an HLC id, got %q", stamp)
	}
	digest := binaryHash()
	if len(digest) != 64 {
		t.Fatalf("the binary hash must be a full sha256, got %q", digest)
	}
	line := VersionLine()
	for _, want := range []string{
		Product, ProductVersion, "format 3", "contract " + Contract(),
		"built " + stamp, "sha256 " + ShortHash(digest),
	} {
		if !strings.Contains(line, want) {
			t.Fatalf("the version line must name %q, got %q", want, line)
		}
	}
}

func TestShortHashKeepsShortDigestsIntact(t *testing.T) {
	if got := ShortHash("abc"); got != "abc" {
		t.Fatalf("a short digest must pass through, got %q", got)
	}
	if got := ShortHash("0123456789abcdef"); got != "0123456789ab" {
		t.Fatalf("a long digest must be cut to 12, got %q", got)
	}
}

// TestHealthNamesTheBuild is the machine-readable half: a client that wants to know
// which build it is talking to should not have to run a shell command.
func TestHealthNamesTheBuild(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, payload := getJSON(t, ts.URL+"/v1/health")
	if status != 200 {
		t.Fatalf("health must succeed, got %d", status)
	}
	if payload["product"] != Product {
		t.Fatalf("health must name the product, got %v", payload["product"])
	}
	if payload["version"] != ProductVersion {
		t.Fatalf("health must name the version, got %v", payload["version"])
	}
	if payload["built"] != buildStamp() {
		t.Fatalf("health must name the build stamp, got %v want %v", payload["built"], buildStamp())
	}
	if payload["contract"] != Contract() {
		t.Fatalf("health must name the vocabulary contract, got %v want %v", payload["contract"], Contract())
	}
}
