package cases

import "fmt"

func (p Plan) validateVariants() error {
	for _, variant := range p.variants() {
		if !slugRE.MatchString(variant.Name) {
			return fmt.Errorf("%s: invalid variant name %q", p.ID, variant.Name)
		}
		if len(variant.Commands) == 0 {
			return fmt.Errorf("%s: variant %s has no commands", p.ID, variant.Name)
		}
		if len(variant.Probe) > 0 {
			if p.Lang != LanguageTS {
				return fmt.Errorf("%s: only TypeScript variants may have a probe", p.ID)
			}
			if err := validateArgv(p.ID, variant.Name, variant.Probe); err != nil {
				return err
			}
		}
		seen := make(map[string]bool)
		for _, command := range variant.Commands {
			if err := p.validateCommand(command, seen); err != nil {
				return err
			}
		}
		if err := validateLanguageCommands(p, variant); err != nil {
			return err
		}
	}
	return nil
}

func (p Plan) validateCommand(command Command, seen map[string]bool) error {
	if !slugRE.MatchString(command.Name) {
		return fmt.Errorf("%s: invalid command name %q", p.ID, command.Name)
	}
	if seen[command.Name] {
		return fmt.Errorf("%s: duplicate command name %q", p.ID, command.Name)
	}
	seen[command.Name] = true
	if len(command.Argv) < 2 {
		return fmt.Errorf("%s: command %s needs a program and arguments", p.ID, command.Name)
	}
	if err := validateArgv(p.ID, command.Name, command.Argv); err != nil {
		return err
	}
	for key := range command.Env {
		if !identifierRE.MatchString(key) {
			return fmt.Errorf("%s: command %s has invalid environment key %q", p.ID, command.Name, key)
		}
	}
	if command.Optional && command.Argv[0] != "tsc" {
		return fmt.Errorf("%s: only the optional TypeScript compiler may be optional", p.ID)
	}
	return nil
}
