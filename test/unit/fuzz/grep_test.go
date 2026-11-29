package fuzz

import (
	"fmt"
	"regexp"
	"regexp/syntax"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	filesystemB "reassay/internal/alt/kernel/filesystem"
	filesystemA "reassay/internal/kernel/filesystem"
)

func grepPattern(pattern string, mode uint8) string {
	if mode&1 != 0 {
		pattern = regexp.QuoteMeta(pattern)
	}
	if mode&2 != 0 {
		pattern = "(?i)" + pattern
	}
	return pattern
}

func regexNodes(expression *syntax.Regexp) int {
	if expression == nil {
		return 0
	}
	count := 1
	for _, child := range expression.Sub {
		count += regexNodes(child)
	}
	return count
}

func expectedBPattern(pattern string, mode uint8) (*regexp.Regexp, bool) {
	if len(pattern) == 0 || len(pattern) > 256 {
		return nil, false
	}
	effective := grepPattern(pattern, mode)
	parsed, err := syntax.Parse(effective, syntax.Perl)
	if err != nil || regexNodes(parsed) > 2048 {
		return nil, false
	}
	compiled, err := regexp.Compile(effective)
	return compiled, err == nil
}

func expectedGrepMatches(compiled *regexp.Regexp, text string) []filesystemA.GrepMatch {
	matches := make([]filesystemA.GrepMatch, 0)
	for lineNumber, line := range strings.Split(text, "\n") {
		for _, location := range compiled.FindAllStringIndex(line, -1) {
			low := location[0] - 40
			if low < 0 {
				low = 0
			}
			high := location[1] + 40
			if high > len(line) {
				high = len(line)
			}
			matches = append(matches, filesystemA.GrepMatch{Line: lineNumber + 1, Column: location[0] + 1, Excerpt: line[low:high]})
		}
	}
	return matches
}

func FuzzGrepSearch(f *testing.F) {
	f.Add("needle", "before needle after\nneedle", uint8(0))
	f.Add("a+b", "aaab a+b", uint8(1))
	f.Add("ABC", "abc ABC", uint8(2))
	f.Add("(a+)+$", strings.Repeat("a", 128)+"!", uint8(0))
	f.Add("é", strings.Repeat("é", 20)+"needle", uint8(0))
	f.Add("[", "text [", uint8(0))
	f.Add("", "text", uint8(0))
	f.Fuzz(func(t *testing.T, pattern, text string, mode uint8) {
		if len(pattern) > 256 || len(text) > 4096 {
			return
		}
		mode &= 3
		effective := grepPattern(pattern, mode)
		compiledA, errA := regexp.Compile(effective)
		if errA == nil {
			matches, err := filesystemA.Match(effective, text)
			if err != nil {
				t.Fatalf("A Match rejected compiled pattern: %v", err)
			}
			want := expectedGrepMatches(compiledA, text)
			if len(matches) != len(want) {
				t.Fatalf("A match count %d want %d", len(matches), len(want))
			}
			for index := range want {
				if matches[index] != want[index] {
					t.Fatalf("A match %#v want %#v", matches[index], want[index])
				}
			}
		}
		compiledB, validB := expectedBPattern(pattern, mode)
		actualB, errB := filesystemB.CompilePattern(pattern, mode&1 != 0, mode&2 != 0)
		if validB != (errB == nil) || validB && actualB == nil {
			t.Fatalf("B pattern acceptance valid=%v err=%v", validB, errB)
		}
		if compiledB != nil {
			for _, line := range strings.Split(text, "\n") {
				_ = compiledB.FindAllStringIndex(line, -1)
			}
		}
	})
}

func TestGrepSearchTable(t *testing.T) {
	cases := []struct {
		pattern string
		text    string
		mode    uint8
		want    int
	}{
		{"needle", "before needle after\nneedle", 0, 2},
		{"a+b", "aaab a+b", 0, 1},
		{"a+b", "aaab a+b", 1, 1},
		{"ABC", "abc ABC", 2, 2},
		{"(?=a)", "literal (?=a)", 1, 1},
		{`\1`, `literal \1`, 1, 1},
		{"é", "é and é", 0, 2},
		{"missing", "text", 0, 0},
	}
	for index, test := range cases {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			effective := grepPattern(test.pattern, test.mode)
			matches, err := filesystemA.Match(effective, test.text)
			if err != nil || len(matches) != test.want {
				t.Fatalf("A matches=%v err=%v want=%d", matches, err, test.want)
			}
			compiled, valid := expectedBPattern(test.pattern, test.mode)
			actual, err := filesystemB.CompilePattern(test.pattern, test.mode&1 != 0, test.mode&2 != 0)
			if !valid || err != nil || actual == nil || compiled == nil {
				t.Fatalf("B rejected valid pattern: %v", err)
			}
			count := 0
			for _, line := range strings.Split(test.text, "\n") {
				count += len(actual.FindAllStringIndex(line, -1))
			}
			if count != test.want {
				t.Fatalf("B matches=%d want=%d", count, test.want)
			}
		})
	}
	for _, pattern := range []string{"[", "(", `\1`, "(?=a)", "(?<=a)"} {
		t.Run("invalid_"+pattern, func(t *testing.T) {
			if _, err := filesystemB.CompilePattern(pattern, false, false); err == nil {
				t.Fatalf("B accepted invalid RE2 %q", pattern)
			}
			if _, err := filesystemA.Match(pattern, "text"); err == nil {
				t.Fatalf("A accepted invalid RE2 %q", pattern)
			}
		})
	}
}

func TestGrepPathologicalRE2(t *testing.T) {
	text := strings.Repeat("a", 2<<20) + "!"
	start := time.Now()
	matches, err := filesystemA.Match("(a+)+$", text)
	if err != nil || len(matches) != 0 {
		t.Fatalf("A pathological match=%v err=%v", len(matches), err)
	}
	compiled, err := filesystemB.CompilePattern("(a+)+$", false, false)
	if err != nil || compiled.MatchString(text) {
		t.Fatalf("B pathological match err=%v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("pathological RE2 took %s", elapsed)
	}
}

func TestGrepExcerptUTF8(t *testing.T) {
	text := strings.Repeat("€", 30) + " needle " + strings.Repeat("🙂", 30)
	matches, err := filesystemA.Match("needle", text)
	if err != nil || len(matches) != 1 {
		t.Fatalf("matches=%v err=%v", matches, err)
	}
	if !utf8.ValidString(matches[0].Excerpt) {
		t.Fatalf("A returned a non-UTF-8 excerpt: %q", matches[0].Excerpt)
	}
}
