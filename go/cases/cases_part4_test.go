package cases

import "testing"

func TestManifestValidation(t *testing.T) {
	valid := validPlan()
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*Plan)
	}{{"unknown language", func(plan *Plan) {
		plan.Lang = "c"
	}}, {"id prefix", func(plan *Plan) {
		plan.ID = "other-case"
	}}, {"missing title", func(plan *Plan) {
		plan.Title = ""
	}}, {"timeout", func(plan *Plan) {
		plan.TimeoutSeconds = 1
	}}, {"program path", func(plan *Plan) {
		plan.Commands[0].Argv[0] = "C:\\cargo.exe"
	}}, {"shell argument", func(plan *Plan) {
		plan.Commands[0].Argv = append(plan.Commands[0].Argv, "&calc")
	}}, {"no offline cargo", func(plan *Plan) {
		plan.Commands[0].Argv = []string{"cargo", "test"}
	}}, {"unsafe source", func(plan *Plan) {
		plan.SourceFiles[0] = "../outside"
	}}, {"absolute source", func(plan *Plan) {
		plan.SourceFiles[0] = "/outside"
	}}, {"missing acceptance", func(plan *Plan) {
		plan.Acceptance = nil
	}}, {"commands and variants", func(plan *Plan) {
		plan.Variants = []Variant{{Name: "other", Commands: plan.Commands}}
	}}, {"duplicate command", func(plan *Plan) {
		plan.Commands = append(plan.Commands, plan.Commands[0])
	}}, {"optional program", func(plan *Plan) {
		plan.Commands[0].Optional = true
	}}, {"bad environment", func(plan *Plan) {
		plan.Commands[0].Env = map[string]string{"BAD-KEY": "x"}
	}}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			plan := validPlan()
			test.mutate(&plan)
			if err := plan.Validate(); err == nil {
				t.Fatal("invalid manifest was accepted")
			}
		})
	}
}
func validPlan() Plan {
	return Plan{ID: "rust-example", Lang: LanguageRust,
		Title: "Example", Description: "Example fixture",
		TimeoutSeconds: 30, Commands: []Command{{Name: "tests",
			Argv: []string{"cargo", "test", "--offline"}}},
		Acceptance: []string{"tests pass"}, SourceFiles: []string{"Cargo.toml",
			"src/lib.rs", "tests/lib.rs"}, DeterminismNote: "offline and serial"}
}
func TestSourcePolicy(t *testing.T) {
	t.Run("comments", func(t *testing.T) { (&reassayLite66c083bCapture{v0: t}).reassayLite66c083b(t) })
	t.Run("go comments", func(t *testing.T) { (&reassayLit1da87771Capture{v0: t}).reassayLit1da87771(t) })
	t.Run("non ASCII Han", func(t *testing.T) { (&reassayLitc82cfecbCapture{v0: t}).reassayLitc82cfecb(t) })
}
func TestCommandEnvironmentIsOffline(t *testing.T) {
	__ractx := &_raf4cee081Ctx{v0: t}
	defer func() {
		value := recover()
		_raf4cee081RecoverReturn(value)
	}()
	defer func() {
		_raf4cee081RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
