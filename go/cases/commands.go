package cases

import (
	"fmt"
	"strings"
)

var allowedPrograms = map[string]map[string]bool{
	LanguageRust: {"cargo": true},
	LanguageGo:   {"go": true},
	LanguageTS:   {"node": true, "tsc": true},
	LanguagePy:   {"python3": true},
	LanguageJava: {"javac": true, "java": true},
}

func validateArgv(id, name string, argv []string) error {
	if len(argv) == 0 {
		return fmt.Errorf("%s: %s has an empty argv", id, name)
	}
	program := argv[0]
	if !slugRE.MatchString(program) {
		return fmt.Errorf("%s: %s must use a PATH program, got %q", id, name, program)
	}
	if !allowedPrograms[idProgramLanguage(id)][program] {
		return fmt.Errorf("%s: %s uses disallowed program %q", id, name, program)
	}
	for _, arg := range argv[1:] {
		if strings.ContainsAny(arg, "\x00\r\n|&<>") {
			return fmt.Errorf("%s: %s has unsafe argument %q", id, name, arg)
		}
	}
	return nil
}

func idProgramLanguage(id string) string {
	prefix, _, _ := strings.Cut(id, "-")
	return prefix
}

func validateLanguageCommands(plan Plan, variant Variant) error {
	hasTest := false
	hasCompiler := false
	hasRunner := false
	for _, command := range variant.Commands {
		hasTest = hasTest || matchesTest(plan.Lang, command.Argv)
		hasCompiler = hasCompiler || (plan.Lang == LanguageJava && command.Argv[0] == "javac")
		hasRunner = hasRunner || (plan.Lang == LanguageJava && command.Argv[0] == "java")
	}
	if plan.Lang == LanguageJava {
		if !hasCompiler || !hasRunner {
			return fmt.Errorf("%s: Java requires javac and java commands", plan.ID)
		}
		return nil
	}
	if !hasTest {
		return fmt.Errorf("%s: variant %s has no matching offline test command", plan.ID, variant.Name)
	}
	return nil
}
