package cases

import (
	"fmt"
	"os"
	"strings"
)

func Enabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(RunEnv))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func ValidateSuite(root string) ([]Plan, error) {
	dirs, err := Discover(root)
	if err != nil {
		return nil, err
	}
	plans := make([]Plan, 0, len(dirs))
	langs := make(map[string]int)
	ids := make(map[string]bool)
	for _, dir := range dirs {
		plan, err := Load(dir)
		if err != nil {
			return nil, err
		}
		if ids[plan.ID] {
			return nil, fmt.Errorf("duplicate case id %q", plan.ID)
		}
		ids[plan.ID] = true
		langs[plan.Lang]++
		plans = append(plans, plan)
	}
	for _, lang := range RequiredLanguages {
		if langs[lang] != 1 {
			return nil, fmt.Errorf("suite requires one %s case, found %d", lang, langs[lang])
		}
	}
	if len(plans) != len(RequiredLanguages) {
		return nil, fmt.Errorf("suite requires %d cases, found %d", len(RequiredLanguages), len(plans))
	}
	return plans, nil
}
