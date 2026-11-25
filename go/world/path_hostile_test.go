package world

import (
	"errors"
	"testing"
)

func TestHostilePathsAreRejected(t *testing.T) {
	w := tempWorld(t)
	hostile := []struct {
		name string
		why  string
	}{
		{`a:b`, "NTFS alternate data stream"},
		{`a.txt:stream`, "NTFS alternate data stream"},
		{`dir/a.txt:$DATA`, "NTFS alternate data stream"},
		{`tail.`, "trailing dot is stripped by Windows"},
		{`tail `, "trailing space is stripped by Windows"},
		{`dir/tail.`, "trailing dot in a parent segment"},
		{`PROGRA~1`, "8.3 short name"},
		{`file~1.txt`, "8.3 short name with extension"},
		{`~1`, "8.3 short name with empty stem"},
		{`a~12.b`, "8.3 short name after Greedy prefix"},
		{"nul\x00byte", "NUL byte"},
		{"line\nbreak", "control character"},
		{"tab\there", "control character"},
		{"del\x7fbyte", "DEL control character"},
		{".env", "dot path is outside the world"},
		{`a/.git/config`, "dot path is outside the world"},
		{`a/../b`, "parent traversal"},
		{`a//b`, "empty segment aliases a/b under a different chain key"},
		{`a/`, "trailing slash aliases a under a different chain key"},
		{`a//`, "empty trailing segments"},
		{`a///b`, "empty segments"},
		{`/abs.txt`, "absolute path"},
		{`C:/abs.txt`, "drive-qualified path"},
		{`C:relative.txt`, "drive-relative path"},
		{`\\?\C:\abs.txt`, "Win32 device namespace"},
		{`a\\b`, "backslash separator"},
		{"bad\xffutf8", "invalid UTF-8 folds to U+FFFD on Windows"},
		{`CON`, "reserved device name"},
		{`con.txt`, "reserved device name with extension"},
		{`CONIN$`, "console device name"},
		{`dir/CONOUT$.log`, "console device name with extension"},
	}
	for _, tc := range hostile {
		t.Run(tc.name, func(t *testing.T) {
			if err := w.WriteBytes(tc.name, []byte("pwn")); !errors.Is(err, ErrInvalidPath) {
				t.Fatalf("WriteBytes(%q) = %v, want ErrInvalidPath (%s)", tc.name, err, tc.why)
			}
		})
	}
	files, err := w.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("hostile paths leaked into the world: %v", files)
	}
}
