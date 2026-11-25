package cases

func matchesTest(lang string, argv []string) bool {
	if len(argv) < 2 {
		return false
	}
	switch lang {
	case LanguageRust:
		return argv[0] == "cargo" && argv[1] == "test" && hasArg(argv, "--offline")
	case LanguageGo:
		return argv[0] == "go" && argv[1] == "test" && hasArg(argv, "-race") && hasArg(argv, "./...")
	case LanguagePy:
		return len(argv) > 2 && argv[0] == "python3" && argv[1] == "-m" && argv[2] == "unittest"
	case LanguageTS:
		return argv[0] == "node" && hasArg(argv, "--test")
	default:
		return false
	}
}

func hasArg(argv []string, want string) bool {
	for _, arg := range argv {
		if arg == want {
			return true
		}
	}
	return false
}

func safeRelative(path string) bool {
	if path == "" || isAbsPath(path) {
		return false
	}
	clean := cleanPath(path)
	return clean != "." && clean != ".." && !hasParentPrefix(clean)
}
