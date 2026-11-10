package main

import (
	"strings"
	"testing"
)

// TestExecIsRefusedAsProductPolicy: free bash is not a product capability.
// Registration is the privilege surface; callers are external users.
func TestExecIsRefusedAsProductPolicy(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{"a.md": "x\n"})
	grantManifest(t, server, "exec@v1")

	out := runText(t, server, `exec "echo hello"`)
	if out.Effect != EffectFail {
		t.Fatalf("exec must refuse, got %+v", out)
	}
	blob := strings.ToLower(out.Detail + string(out.Out) + out.Code)
	if !strings.Contains(blob, "bash") && !strings.Contains(blob, "compiler") && !strings.Contains(blob, "forbidden") {
		t.Fatalf("refusal must name the bash/Compiler rule, got %+v", out)
	}
}

func TestExecStillAdmitsThenFails(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	out := runText(t, server, `exec "echo hi"`)
	if out.Effect == EffectOK {
		t.Fatalf("exec must not succeed, got %+v", out)
	}
}
