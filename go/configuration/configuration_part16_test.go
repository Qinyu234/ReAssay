package configuration_test

import (
	"errors"
	"math"
	"path/filepath"
	"reassay/configuration"
	"strings"
	"testing"
)

type _ra348818c8Ctx struct {
	v0 *testing.T
	v1 *configuration.Store
	v2 []struct {
		name    string
		config  string
		content configuration.Revision
		field   string
	}
	v3 struct {
		name    string
		config  string
		content configuration.Revision
		field   string
	}
	v4     []configuration.Configuration
	v5     error
	v6     string
	v7     configuration.Configuration
	v8     string
	v9     error
	defers []func()
	t11    []struct {
		name    string
		config  string
		content configuration.Revision
		field   string
	}
	t12 []string
}

func (__ractx *_ra348818c8Ctx) _ra348818c8Step1() {
	__ractx.v1 = openStore(__ractx.v0, filepath.Join(__ractx.v0.TempDir(), "configurations.json"))
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Step2() {
	__ractx.v2 = []struct {
		name    string
		config  string
		content configuration.Revision
		field   string
	}{{"empty name", "", configuration.Revision{}, "name"},
		{"whitespace name", "   ", configuration.Revision{}, "name"},
		{"long name", strings.Repeat("é", 81), configuration.Revision{},
			"name"}, {"control name", "bad\nname", configuration.Revision{},
			"name"}, {"long provider", "Name",
			configuration.Revision{Provider: strings.Repeat("x", 201)},
			"provider"}, {"control model", "Name",
			configuration.Revision{Model: "bad\tmodel"}, "model"},
		{"long persona", "Name", configuration.Revision{Persona: strings.Repeat("x",
			201)}, "persona"}, {"too many instructions", "Name",
			revisionWithInstructions(101), "instructions"}, {"empty instruction",
			"Name", revisionWithInstructions(1), "instructions[0]"},
		{"long instruction", "Name",
			configuration.Revision{Instructions: []string{strings.Repeat("x",
				201)}}, "instructions[0]"}, {"bad component kind", "Name",
			configuration.Revision{Components: []configuration.Component{{Kind: "plugin",
				ID: "x"}}}, "components[0].kind"}, {"empty component id",
			"Name", configuration.Revision{Components: []configuration.Component{{Kind: "mcp",
				ID: ""}}}, "components[0].id"}, {"long component id", "Name",
			configuration.Revision{Components: []configuration.Component{{Kind: "tool",
				ID: strings.Repeat("x", 201)}}}, "components[0].id"},
		{"negative context", "Name",
			configuration.Revision{Budget: configuration.Budget{ContextTokens: -1}},
			"budget.contextTokens"}, {"negative steps", "Name",
			configuration.Revision{Budget: configuration.Budget{MaxSteps: -1}},
			"budget.maxSteps"}, {"too many steps", "Name",
			configuration.Revision{Budget: configuration.Budget{MaxSteps: 10001}},
			"budget.maxSteps"}, {"negative concurrency", "Name",
			configuration.Revision{Budget: configuration.Budget{Concurrency: -1}},
			"budget.concurrency"}, {"too much concurrency", "Name",
			configuration.Revision{Budget: configuration.Budget{Concurrency: 10001}},
			"budget.concurrency"}, {"low temperature", "Name",
			configuration.Revision{Params: configuration.Params{Temperature: -0.01}},
			"params.temperature"}, {"high temperature", "Name",
			configuration.Revision{Params: configuration.Params{Temperature: 2.01}},
			"params.temperature"}, {"nan temperature", "Name",
			configuration.Revision{Params: configuration.Params{Temperature: math.NaN()}},
			"params.temperature"}, {"infinite temperature", "Name",
			configuration.Revision{Params: configuration.Params{Temperature: math.Inf(1)}},
			"params.temperature"}, {"negative max output", "Name",
			configuration.Revision{Params: configuration.Params{MaxOutput: -1}},
			"params.maxOutput"}, {"bad thinking", "Name",
			configuration.Revision{Params: configuration.Params{Thinking: "max"}}, "params.thinking"}}
}
func (__ractx *_ra348818c8Ctx) _ra348818c8RangeValue4() {
	__ractx.t11 = __ractx.v2
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Step6() {
	__ractx.v0.Run(__ractx.v3.name, func(t *testing.T) {
		_, _, err := __ractx.v1.Create(__ractx.v3.config, __ractx.v3.content)
		if !errors.Is(err, configuration.ErrInvalid) {
			t.Fatalf("error = %v, want ErrInvalid", err)
		}
		var validation *configuration.ValidationError
		if !errors.As(err, &validation) {
			t.Fatalf("error %v is not a ValidationError", err)
		}
		if validation.Field != __ractx.v3.field {
			t.Fatalf("field = %q, want %q", validation.Field, __ractx.v3.field)
		}
	})
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Loop5() {
	__ractx._ra348818c8Step6()
}
