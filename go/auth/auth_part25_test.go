package auth

import "testing"

func TestInvalidPathsAlwaysDenied(t *testing.T) {
	write := writeSet(t, "**")
	read := readSet(t, "**")
	bad := []string{"", "/etc/passwd", `C:\Windows\system32`,
		"C:/Windows/system32", `a\b`, "a//b", "a/", "a/./b", "a/../b", "../a", "a:b", "a\x00b", "a\nb"}
	for _, path := range bad {
		assertDenied(t, write.AllowsWrite(path), "write invalid path %q", path)
		assertDenied(t, read.AllowsRead(path), "read invalid path %q", path)
	}
}
func TestAttenuateCopiesSlices(t *testing.T) {
	child := Rights{read: []string{"src/**"}, maxBytes: 1}
	got := mustAttenuate(t, Rights{read: []string{"**"}, maxBytes: 10}, child)
	child.read[0] = "**"
	if got.read[0] != "src/**" {
		t.Fatalf("derived rights must not share the child's backing array, got %q", got.read[0])
	}
	if err := got.AllowsRead("etc/passwd"); err == nil {
		t.Fatal("derived rights were widened by a later change to the child")
	}
}
