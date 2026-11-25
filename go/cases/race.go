package cases

import "os/exec"

func raceToolchainMissing(plan Plan) string {
	if plan.Lang != LanguageGo {
		return ""
	}
	for _, program := range []string{"gcc", "clang"} {
		if _, err := exec.LookPath(program); err == nil {
			return ""
		}
	}
	return "go -race requires gcc or clang"
}
