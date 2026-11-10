package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompileNeedsRegisteredFSScript(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{"ok.sh": "echo hi\n"})
	grantManifest(t, server, "compile@v1")

	missing := runText(t, server, `compile "missing.sh"`)
	if missing.Effect != EffectFail {
		t.Fatalf("absent script must fail, got %+v", missing)
	}

	ok := runText(t, server, `compile "ok.sh"`)
	if ok.Effect != EffectOK {
		t.Fatalf("registered script must compile, got %+v", ok)
	}
	if !strings.Contains(string(ok.Out), "artifact=") {
		t.Fatalf("compile must report artifact id, got %q", ok.Out)
	}
}

func TestProcessRunsCompiledScriptAndRecordsChanges(t *testing.T) {
	server, worldDir := openTreeServer(t, map[string]string{
		"make.sh": "#!/usr/bin/env bash\necho made > out.txt\n",
	})
	grantManifest(t, server, "compile@v1")
	grantManifest(t, server, "process@v1")

	compiled := runText(t, server, `compile "make.sh"`)
	if compiled.Effect != EffectOK {
		t.Fatalf("compile must succeed, got %+v", compiled)
	}
	art := artifactFromOut(t, string(compiled.Out))

	ran := runText(t, server, `process "`+art+`"`)
	if ran.Effect != EffectOK {
		t.Fatalf("process must succeed, got %+v", ran)
	}
	blob := string(ran.Out)
	if !strings.Contains(blob, "exit=0") {
		t.Fatalf("process must report exit=0, got %q", blob)
	}
	body, err := os.ReadFile(filepath.Join(worldDir, "out.txt"))
	if err != nil {
		t.Fatalf("script must write out.txt: %v", err)
	}
	if strings.TrimSpace(string(body)) != "made" {
		t.Fatalf("out.txt = %q", body)
	}
	if !ran.Mutated {
		t.Fatalf("observed file change must become a frame, got %+v", ran)
	}
}

func TestProcessRefusesUnknownArtifact(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{"a.sh": "echo a\n"})
	grantManifest(t, server, "process@v1")

	out := runText(t, server, `process "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"`)
	if out.Effect != EffectFail {
		t.Fatalf("unknown artifact must fail, got %+v", out)
	}
}

func TestProcessRefusesFreeCommandShapedInput(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{"a.sh": "echo a\n"})
	grantManifest(t, server, "process@v1")
	// A shell string is not an artifact digest; Process must not treat it as one.
	out := runText(t, server, `process "echo hi"`)
	if out.Effect != EffectFail {
		t.Fatalf("shell string must not run, got %+v", out)
	}
}

func artifactFromOut(t *testing.T, out string) string {
	t.Helper()
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "artifact=") {
			fields := strings.Fields(line)
			id, ok := strings.CutPrefix(fields[0], "artifact=")
			if !ok || id == "" {
				t.Fatalf("bad artifact line %q", line)
			}
			return id
		}
	}
	t.Fatalf("no artifact= in %q", out)
	return ""
}
