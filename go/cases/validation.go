package cases

import (
	"fmt"
	"strings"
)

func (p Plan) Validate() error {
	if err := p.validateIdentity(); err != nil {
		return err
	}
	if err := p.validateVariants(); err != nil {
		return err
	}
	return p.validateEvidence()
}

func (p Plan) validateIdentity() error {
	if !slugRE.MatchString(p.ID) {
		return fmt.Errorf("invalid id %q", p.ID)
	}
	if _, ok := allowedPrograms[p.Lang]; !ok {
		return fmt.Errorf("%s: unsupported language %q", p.ID, p.Lang)
	}
	if !strings.HasPrefix(p.ID, p.Lang+"-") {
		return fmt.Errorf("%s: id must start with %s-", p.ID, p.Lang)
	}
	if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Description) == "" {
		return fmt.Errorf("%s: title and description are required", p.ID)
	}
	if p.TimeoutSeconds < 10 || p.TimeoutSeconds > 900 {
		return fmt.Errorf("%s: timeout_seconds must be between 10 and 900", p.ID)
	}
	if len(p.Commands) > 0 && len(p.Variants) > 0 {
		return fmt.Errorf("%s: use commands or variants, not both", p.ID)
	}
	if len(p.variants()) == 0 {
		return fmt.Errorf("%s: no commands", p.ID)
	}
	return nil
}

func (p Plan) validateEvidence() error {
	if len(p.Acceptance) == 0 || len(p.SourceFiles) < 3 {
		return fmt.Errorf("%s: acceptance evidence and three source files are required", p.ID)
	}
	for _, item := range p.Acceptance {
		if strings.TrimSpace(item) == "" {
			return fmt.Errorf("%s: acceptance entries cannot be empty", p.ID)
		}
	}
	for _, item := range p.SourceFiles {
		if !safeRelative(item) {
			return fmt.Errorf("%s: unsafe source path %q", p.ID, item)
		}
	}
	for _, item := range p.ExcludedPaths {
		if !safeRelative(item) {
			return fmt.Errorf("%s: unsafe excluded path %q", p.ID, item)
		}
	}
	if strings.TrimSpace(p.DeterminismNote) == "" {
		return fmt.Errorf("%s: determinism_note is required", p.ID)
	}
	return nil
}
