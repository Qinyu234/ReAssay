package world

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

func caseCollision(requested, actual string) error {
	if actual == "" {
		actual = "<unknown>"
	}
	return fmt.Errorf("%w: %w: %q differs only by case from existing %q",
		fs.ErrNotExist, ErrCaseCollision, requested, actual)
}

func linkError(part string) error {
	return fmt.Errorf("%w: symlinks and junctions are outside the world: %q", ErrEscapes, part)
}

func isLinkMode(mode os.FileMode) bool {
	return mode&os.ModeSymlink != 0 || mode&os.ModeIrregular != 0
}

func isLinkInfo(info os.FileInfo) bool { return isLinkMode(info.Mode()) }

func ValidSegment(part string) bool { return validSegment(part) }

func validSegment(part string) bool {
	if part == "" || part == "." || part == ".." {
		return false
	}
	if strings.HasPrefix(part, ".") {
		return false
	}
	if strings.ContainsAny(part, `\/:`) {
		return false
	}
	if !utf8.ValidString(part) {
		return false
	}
	if strings.IndexFunc(part, unicode.IsControl) >= 0 {
		return false
	}
	if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
		return false
	}
	if looksLikeShortName(part) {
		return false
	}
	return !reservedName(part)
}
