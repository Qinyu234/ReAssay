package world

import (
	"os"
	"testing"
)

func TestCaptureScale(t *testing.T) {
	if testing.Short() {
		t.Skip("scale test skipped under -short")
	}
	captureAtScale(t, defaultScaleFiles)
}

func TestCaptureLargeWorld(t *testing.T) {
	if testing.Short() {
		t.Skip("scale test skipped under -short")
	}
	if os.Getenv("REASSAY_SCALE") == "" {
		t.Skip("set REASSAY_SCALE=1 to run the 20k-file large world")
	}
	captureAtScale(t, largeScaleFiles)
}
