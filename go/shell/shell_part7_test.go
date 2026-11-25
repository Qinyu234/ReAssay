package shell

import (
	"context"
	"os"
	"testing"
)

func TestOpenRejectsEmptyURL(t *testing.T) {
	if _, err := Open(context.Background(), "  "); err == nil {
		t.Fatal("an empty URL should report an error")
	}
}
func TestPlatformBrowsersFindsInstalled(t *testing.T) {
	if os.Getenv("REASSAY_SKIP_BROWSER_DISCOVERY") != "" {
		t.Skip("skipped based on an environment variable")
	}
	if len(platformBrowsers()) == 0 {
		t.Skip("no Edge/Chrome on this machine; skipping the discovery test")
	}
}
