package securepath

import (
	"fmt"
	"strings"
)

func ValidateRelative(rel string) error { return ValidateRelativeOpts(rel, Options{}) }

func ValidateRelativeOpts(rel string, opts Options) error {
	if err := checkRelShape(rel, opts); err != nil {
		return err
	}
	// SAFETY: checkRelShape rejected absolutes; each split part is component-only.
	normalised := strings.ReplaceAll(rel, `\`, normalizedSeparator)
	for _, part := range strings.Split(normalised, normalizedSeparator) {

		if part == "" {
			return newError(KindEmpty, rel, "empty path element from a repeated or trailing separator")
		}
		if err := ValidateComponentOpts(part, opts); err != nil {
			return err
		}
	}
	return nil
}

func checkRelShape(rel string, opts Options) error {
	if rel == "" {
		return newError(KindEmpty, rel, "relative path is empty")
	}
	if len(rel) > opts.maxPath() {
		return newError(KindTooLong, rel,
			fmt.Sprintf("%d bytes exceeds the %d-byte path limit", len(rel), opts.maxPath()))
	}
	if err := checkAbsolute(rel); err != nil {
		return err
	}
	return nil
}

func checkAbsolute(rel string) error {
	if strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, `\`) {
		return newError(KindAbsolute, rel, "leading separator")
	}
	if len(rel) >= 2 && rel[1] == adsSeparator && isASCIILetter(rel[0]) {
		return newError(KindAbsolute, rel, "drive-letter prefix")
	}
	return nil
}
