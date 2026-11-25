package codemode

import (
	"strings"
	"testing"

	"reassay/world"
)

func TestCompileBindsPrincipalAndProvenance(t *testing.T) {
	program, err := Compile("user-42", "echo hi > a.txt && cat a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if program.UserID() != "user-42" {
		t.Fatalf("user_id = %q", program.UserID())
	}
	stages := program.Stages()
	if len(stages) != 2 {
		t.Fatalf("stages = %d", len(stages))
	}
	if stages[1].Operator != "&&" || !stages[0].Writes {
		t.Fatalf("compiled stages = %+v", stages)
	}
	if len(stages[0].Effects) != 1 || stages[0].Effects[0].Kind != world.KindRedirect || stages[0].Effects[0].Path != "a.txt" {
		t.Fatalf("first stage effects = %+v", stages[0].Effects)
	}
	if stages[1].Writes || len(stages[1].Effects) != 0 {
		t.Fatalf("second stage = %+v", stages[1])
	}
	for _, stage := range stages {
		if stage.UserID != "user-42" {
			t.Fatalf("stage %d lost user_id", stage.Index)
		}
	}
	if len(program.Digest()) != 64 {
		t.Fatalf("digest = %q", program.Digest())
	}
}

func TestCompileDigestChangesWithPrincipalAndSource(t *testing.T) {
	first, err := Compile("user-1", "echo hi > a.txt")
	if err != nil {
		t.Fatal(err)
	}
	second, err := Compile("user-2", "echo hi > a.txt")
	if err != nil {
		t.Fatal(err)
	}
	third, err := Compile("user-1", "echo bye > a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if first.Digest() == second.Digest() || first.Digest() == third.Digest() {
		t.Fatal("digest must bind both user_id and source")
	}
}

func TestCompileRejectsMissingPrincipalAndInvalidSource(t *testing.T) {
	if _, err := Compile(" ", "echo hi"); err == nil || !strings.Contains(err.Error(), "user_id") {
		t.Fatalf("missing principal error = %v", err)
	}
	if _, err := Compile("user-1", "echo hi &&"); err == nil {
		t.Fatal("invalid source compiled successfully")
	}
	if _, err := Compile("user-1", "# empty"); err == nil {
		t.Fatal("empty source compiled successfully")
	}
}

func TestStagesReturnsDefensiveCopy(t *testing.T) {
	program, err := Compile("user-1", "echo hi > a.txt")
	if err != nil {
		t.Fatal(err)
	}
	stages := program.Stages()
	stages[0].UserID = "forged"
	stages[0].Effects[0].Path = "forged.txt"
	got := program.Stages()[0]
	if got.UserID != "user-1" || got.Effects[0].Path != "a.txt" {
		t.Fatalf("program mutated through Stages: %+v", got)
	}
}
