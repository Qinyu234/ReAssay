package world

import (
	"runtime"
	"testing"
)

func TestJunctionAndSymlinkAreRejectedEverywhere(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("junctions are a Windows feature")
	}
	w := tempWorld(t)
	outside := t.TempDir()
	assertJunctionAccessRejected(t, w, outside)
	assertJunctionNotListed(t, w)
	assertStateJunctionsRejected(t, outside)
	assertFileSymlinkRejected(t, w, outside)
}
