package world

import "strings"

func looksLikeShortName(part string) bool {
	tilde := strings.LastIndexByte(part, '~')
	if tilde < 0 {
		return false
	}
	rest := part[tilde+1:]
	digits := 0
	for digits < len(rest) && rest[digits] >= '0' && rest[digits] <= '9' {
		digits++
	}
	if digits == 0 {
		return false
	}
	return digits == len(rest) || rest[digits] == '.'
}

func reservedName(name string) bool {
	upper := strings.ToUpper(name)
	stem, _, _ := strings.Cut(upper, ".")
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(stem) == 4 {
		prefix := stem[:3]
		if (prefix == "COM" || prefix == "LPT") && stem[3] >= '1' && stem[3] <= '9' {
			return true
		}
	}
	return false
}

func hasVolume(path string) bool {
	return len(path) >= 2 && path[1] == ':'
}
