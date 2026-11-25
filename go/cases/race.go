package cases

import "os/exec"

func raceToolchainMissing(variant Variant) string {
	if !usesRace(variant) {
		return ""
	}
	for _, program := range []string{"gcc", "clang"} {
		if _, err := exec.LookPath(program); err == nil {
			return ""
		}
	}
	return "go -race requires gcc or clang"
}

func usesRace(variant Variant) bool {
	for _, command := range variant.Commands {
		for _, argument := range command.Argv {
			if argument == "-race" {
				return true
			}
		}
	}
	return false
}
