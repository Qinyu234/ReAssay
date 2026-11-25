package auth_test

import (
	"reflect"
	"strings"
	"testing"

	"reassay/auth"
)

func grant(t *testing.T, opts auth.Options) auth.Rights {
	t.Helper()
	rights, err := auth.Grant(opts)
	if err != nil {
		t.Fatalf("Grant(%+v) failed unexpectedly: %v", opts, err)
	}
	return rights
}

func TestExternalOnlyGrantAndAttenuate(t *testing.T) {
	user := grant(t, auth.Options{
		Read:     []string{"src/**"},
		Write:    []string{"out/**"},
		Exec:     []string{"git"},
		Net:      true,
		MaxBytes: -1,
		MaxAtoms: -1,
	})
	if user.MaxBytes() != -1 || user.MaxAtoms() != -1 {
		t.Fatalf("unlimited should read back as -1 through the getter, got %d/%d", user.MaxBytes(), user.MaxAtoms())
	}

	session := grant(t, auth.Options{
		Read:     []string{"src/a/**"},
		MaxBytes: 100,
		MaxAtoms: 5,
	})
	narrowed, err := auth.Attenuate(user, session)
	if err != nil {
		t.Fatalf("session should be within user: %v", err)
	}
	if narrowed.MaxBytes() != 100 || narrowed.MaxAtoms() != 5 {
		t.Fatalf("budget should be preserved after derivation, got %d/%d", narrowed.MaxBytes(), narrowed.MaxAtoms())
	}
	if err := narrowed.AllowsRead("src/a/b.go"); err != nil {
		t.Fatalf("should allow reading src/a/b.go: %v", err)
	}
	if err := narrowed.AllowsRead("src/b.go"); err == nil {
		t.Fatal("paths outside the session must not be allowed")
	}
	if err := narrowed.AllowsWrite("out/a.txt"); err == nil {
		t.Fatal("narrowed has no write permission and must not allow writes")
	}

	if _, err := auth.Attenuate(narrowed, user); err == nil {
		t.Fatal("Attenuate must not allow widening rights")
	}
	if err := user.Within(narrowed); err == nil {
		t.Fatal("user must not be contained in narrowed")
	}
}

func TestExternalZeroValueAndBudgetSemantics(t *testing.T) {
	var zero auth.Rights
	if err := zero.AllowsRead("a.txt"); err == nil {
		t.Fatal("zero value must not allow reads")
	}
	if err := zero.AllowsWrite("a.txt"); err == nil {
		t.Fatal("zero value must not allow writes")
	}
	if err := zero.AllowsExec("git"); err == nil {
		t.Fatal("zero value must not allow exec")
	}
	if zero.MaxBytes() != 0 || zero.MaxAtoms() != 0 {
		t.Fatalf("zero-value budget should be 0, got %d/%d", zero.MaxBytes(), zero.MaxAtoms())
	}

	noWrite := grant(t, auth.Options{Write: []string{"**"}, MaxBytes: 0})
	if err := noWrite.AllowsWrite("a.txt"); err == nil {
		t.Fatal("writes must not be allowed when MaxBytes=0")
	}
	unlimited := grant(t, auth.Options{Write: []string{"**"}, Exec: []string{"git"}, MaxBytes: -1, MaxAtoms: -1})
	if err := unlimited.AllowsWrite("a.txt"); err != nil {
		t.Fatalf("MaxBytes=-1 should allow writes: %v", err)
	}
	if err := unlimited.AllowsExec("git"); err != nil {
		t.Fatalf("MaxAtoms=-1 should allow exec: %v", err)
	}
}

func TestExternalGrantValidation(t *testing.T) {
	invalid := []auth.Options{
		{MaxBytes: -2},
		{MaxAtoms: -2},
		{Read: []string{"../etc"}},
		{Write: []string{"a/../../b"}},
		{Exec: []string{"/usr/bin/git"}},
	}
	for _, opts := range invalid {
		if _, err := auth.Grant(opts); err == nil {
			t.Fatalf("Grant(%+v) should fail", opts)
		}
	}
}

func TestExternalRightsHasNoExportedFields(t *testing.T) {
	typ := reflect.TypeOf(auth.Rights{})
	if typ.NumField() == 0 {
		t.Fatal("Rights must not become an empty struct")
	}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath == "" {
			t.Errorf("Rights.%s is visible outside the package; it must be unexported", field.Name)
		}
	}

	options := reflect.TypeOf(auth.Options{})
	if options.NumField() == 0 {
		t.Fatal("Options must not be empty")
	}
	for i := 0; i < options.NumField(); i++ {
		if options.Field(i).PkgPath != "" {
			t.Errorf("Options.%s should be exported so users can construct grants", options.Field(i).Name)
		}
	}
}

func TestExternalUnlimitedWithinFinite(t *testing.T) {
	finite := grant(t, auth.Options{Read: []string{"**"}, MaxBytes: 100})
	unlimited := grant(t, auth.Options{Read: []string{"**"}, MaxBytes: -1})
	err := unlimited.Within(finite)
	if err == nil {
		t.Fatal("a finite parent must not contain unlimited child rights")
	}
	if !strings.Contains(err.Error(), "unlimited") {
		t.Fatalf("error should mention the unlimited difference, got: %v", err)
	}
}
