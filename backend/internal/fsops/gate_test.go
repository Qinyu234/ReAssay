package fsops

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestGatePrecedesBytes(t *testing.T) {
	cases := []struct {
		name string
		run  func(t *testing.T, ops *Ops)
	}{
		{"Cat", func(t *testing.T, ops *Ops) {
			if _, err := ops.Cat(context.Background(), CatArgs{Path: "a.txt"}); err != nil {
				t.Fatalf("Cat: %v", err)
			}
		}},
		{"SedR", func(t *testing.T, ops *Ops) {
			if _, err := ops.SedR(context.Background(),
				SedRArgs{Path: "a.txt", StartLine: 1, EndLine: 1}); err != nil {
				t.Fatalf("SedR: %v", err)
			}
		}},
		{"Ls", func(t *testing.T, ops *Ops) {
			if _, err := ops.Ls(context.Background(), LsArgs{Path: "dir"}); err != nil {
				t.Fatalf("Ls: %v", err)
			}
		}},
		{"Grep", func(t *testing.T, ops *Ops) {
			if _, err := ops.Grep(context.Background(),
				GrepArgs{Path: "a.txt", Pattern: "x"}); err != nil {
				t.Fatalf("Grep: %v", err)
			}
		}},
		{"GrepWalk", func(t *testing.T, ops *Ops) {
			if _, err := ops.Grep(context.Background(), GrepArgs{Pattern: "x"}); err != nil {
				t.Fatalf("Grep walk: %v", err)
			}
		}},
		{"Sed", func(t *testing.T, ops *Ops) {
			if _, err := ops.Sed(context.Background(),
				SedArgs{Path: "a.txt", Program: "s/x/y/"}); err != nil {
				t.Fatalf("Sed: %v", err)
			}
		}},
		{"Tee", func(t *testing.T, ops *Ops) {
			if _, err := ops.Tee(context.Background(),
				TeeArgs{Path: "a.txt", Data: []byte("new")}); err != nil {
				t.Fatalf("Tee: %v", err)
			}
		}},
		{"Rm", func(t *testing.T, ops *Ops) {
			if _, err := ops.Rm(context.Background(), RmArgs{Path: "a.txt"}); err != nil {
				t.Fatalf("Rm: %v", err)
			}
		}},
		{"Mv", func(t *testing.T, ops *Ops) {
			if _, err := ops.Mv(context.Background(), MvArgs{Src: "a.txt", Dst: "b.txt"}); err != nil {
				t.Fatalf("Mv: %v", err)
			}
		}},
		{"Cp", func(t *testing.T, ops *Ops) {
			if _, err := ops.Cp(context.Background(), CpArgs{Src: "a.txt", Dst: "c.txt"}); err != nil {
				t.Fatalf("Cp: %v", err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, gate, _, _, base := newTestOps(t)
			writeFile(t, base, "a.txt", "alpha\nx\n")
			mkdirAll(t, base, "dir")
			writeFile(t, base, "dir/inner.txt", "inner\n")
			tc.run(t, ops)
			if gate.taintCommits() == 0 && tc.name != "Tee" && tc.name != "Rm" &&
				tc.name != "Mv" && tc.name != "Cp" && tc.name != "Sed" {
				t.Fatalf("%s: no successful read authorisation was recorded", tc.name)
			}
			gateBeforeBytes(t, ops.gateLog())
			noHazardReachedRoot(t, ops.gateLog())
		})
	}
}

func TestGateRefusalYieldsNoBytes(t *testing.T) {
	cases := []struct {
		name    string
		path    string
		run     func(*Ops, string) error
		refused bool
	}{
		{"Cat", "secret.txt", func(o *Ops, p string) error {
			res, err := o.Cat(context.Background(), CatArgs{Path: p})
			if err == nil && len(res.Content) > 0 {
				return errors.New("content leaked despite refusal")
			}
			return err
		}, true},
		{"SedR", "secret.txt", func(o *Ops, p string) error {
			res, err := o.SedR(context.Background(), SedRArgs{Path: p, StartLine: 1, EndLine: 10})
			if err == nil && len(res.Lines) > 0 {
				return errors.New("lines leaked despite refusal")
			}
			return err
		}, true},
		{"Grep", "secret.txt", func(o *Ops, p string) error {
			res, err := o.Grep(context.Background(), GrepArgs{Path: p, Pattern: "s3cret"})
			if err == nil && len(res.Matches) > 0 {
				return errors.New("matches leaked despite refusal")
			}
			return err
		}, true},
		{"Ls", "secret-dir", func(o *Ops, p string) error {
			res, err := o.Ls(context.Background(), LsArgs{Path: p})
			if err == nil && len(res.Entries) > 0 {
				return errors.New("entries leaked despite refusal")
			}
			return err
		}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, gate, root, _, base := newTestOps(t)
			writeFile(t, base, "secret.txt", "s3cret payload\n")
			mkdirAll(t, base, "secret-dir")
			writeFile(t, base, "secret-dir/f.txt", "s3cret\n")
			gate.denyRead[tc.path] = true

			err := tc.run(ops, tc.path)
			if err == nil {
				t.Fatalf("%s: expected a gate refusal", tc.name)
			}
			if !IsCode(err, CodeUnauthorizedScope) {
				t.Fatalf("%s: got code %v, want ErrUnauthorizedScope", tc.name, err)
			}
			log := ops.gateLog()
			if idx := log.indexOf(callRootOpen, tc.path); idx >= 0 {
				t.Fatalf("%s: Root was reached for a refused path (%v)", tc.name, log.snapshot())
			}
			if gate.taintCommits() != 0 {
				t.Fatalf("%s: a refusal must not commit taint", tc.name)
			}
			_ = root
		})
	}
}

var attackCorpus = []string{
	"../etc/passwd",
	"..\\..\\windows\\system32\\config\\sam",
	"a/../../b",
	"a/..",
	"..",
	"./../x",
	"a/./b/../../../c",
	"/etc/passwd",
	"\\windows\\system32",
	"C:/windows/system32",
	"C:secret.txt",
	"//server/share/file",
	"\\\\server\\share\\file",
	"file.txt:hidden",
	"file.txt:hidden:$DATA",
	"dir/file.txt:stream",
	"VERYLO~1.TXT",
	"PROGRA~1/x",
	"trail.",
	"trail ",
	"dir/trail.",
	"NUL",
	"nul.txt",
	"COM1",
	"com1.txt",
	"LPT9.log",
	"CON",
	"aux.c",
	"a//b",
	"a/b\x00c",
	"\u002e\u002e/x",
}

func TestAttackCorpusNeverReachesRoot(t *testing.T) {
	readers := map[string]func(*Ops, string) error{
		"Cat": func(o *Ops, p string) error {
			_, err := o.Cat(context.Background(), CatArgs{Path: p})
			return err
		},
		"SedR": func(o *Ops, p string) error {
			_, err := o.SedR(context.Background(), SedRArgs{Path: p, StartLine: 1, EndLine: 1})
			return err
		},
		"Ls": func(o *Ops, p string) error {
			_, err := o.Ls(context.Background(), LsArgs{Path: p})
			return err
		},
		"Grep": func(o *Ops, p string) error {
			_, err := o.Grep(context.Background(), GrepArgs{Path: p, Pattern: "x"})
			return err
		},
		"Sed": func(o *Ops, p string) error {
			_, err := o.Sed(context.Background(), SedArgs{Path: p, Program: "s/a/b/"})
			return err
		},
		"Tee": func(o *Ops, p string) error {
			_, err := o.Tee(context.Background(), TeeArgs{Path: p, Data: []byte("x")})
			return err
		},
		"Rm": func(o *Ops, p string) error {
			_, err := o.Rm(context.Background(), RmArgs{Path: p})
			return err
		},
		"CpSrc": func(o *Ops, p string) error {
			_, err := o.Cp(context.Background(), CpArgs{Src: p, Dst: "safe.txt", Overwrite: true})
			return err
		},
		"CpDst": func(o *Ops, p string) error {
			_, err := o.Cp(context.Background(), CpArgs{Src: "safe.txt", Dst: p, Overwrite: true})
			return err
		},
		"MvSrc": func(o *Ops, p string) error {
			_, err := o.Mv(context.Background(), MvArgs{Src: p, Dst: "safe2.txt", Overwrite: true})
			return err
		},
		"MvDst": func(o *Ops, p string) error {
			_, err := o.Mv(context.Background(), MvArgs{Src: "safe.txt", Dst: p, Overwrite: true})
			return err
		},
	}
	for opName, run := range readers {
		for _, attack := range attackCorpus {
			t.Run(opName+"/"+sanitizeName(attack), func(t *testing.T) {
				t.Parallel()
				ops, _, _, _, base := newTestOps(t)
				writeFile(t, base, "safe.txt", "safe\n")
				err := run(ops, attack)
				if err == nil {
					t.Fatalf("%s(%q) was accepted; corpus entries must be refused", opName, attack)
				}
				if !IsCode(err, CodePathRejected) {
					t.Fatalf("%s(%q): got %v, want ErrPathRejected", opName, attack, err)
				}
				log := ops.gateLog()
				noHazardReachedRoot(t, log)
				for _, entry := range log.snapshot() {
					if entry.kind == callRootOpen && entry.path == attack {
						t.Fatalf("%s(%q): the raw attack string reached Root", opName, attack)
					}
				}
			})
		}
	}
}

func sanitizeName(s string) string {
	if s == "" {
		return "empty"
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			b.WriteRune(r)
		case r == '.':
			b.WriteString("_dot_")
		case r == '/':
			b.WriteString("_slash_")
		case r == '\\':
			b.WriteString("_backslash_")
		case r == ':':
			b.WriteString("_colon_")
		default:
			b.WriteString("_x")
		}
	}
	return b.String()
}

func TestNilBoundariesRefused(t *testing.T) {
	root := newFakeRoot(t.TempDir(), &callLog{})
	gate := newFakeGate(&callLog{})
	guard := fakeGuard{}
	cases := []struct {
		name string
		opts Options
	}{
		{"nil root", Options{Gate: gate, Guard: guard}},
		{"nil gate", Options{Root: root, Guard: guard}},
		{"nil guard", Options{Root: root, Gate: gate}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(tc.opts); err == nil {
				t.Fatalf("%s: New must refuse", tc.name)
			}
		})
	}
}

func TestGuardEmptyNameIsRefused(t *testing.T) {
	base := t.TempDir()
	log := &callLog{}
	ops, err := New(Options{
		Root:  newFakeRoot(base, log),
		Gate:  newFakeGate(log),
		Guard: emptyGuard{},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := ops.Cat(context.Background(), CatArgs{Path: "anything"}); err == nil {
		t.Fatal("an empty cleaned name must be refused")
	} else if !IsCode(err, CodePathRejected) {
		t.Fatalf("got %v, want ErrPathRejected", err)
	}
}

type emptyGuard struct{}

func (emptyGuard) Clean(string) (string, error) { return "", nil }

func TestTempFilesAreCleanedOnFailure(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	mkdirAll(t, base, "d")

	writeFile(t, base, "d/f.txt", "x")
	if err := os.RemoveAll(filepathJoin(base, "d")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	_, err := ops.Tee(context.Background(), TeeArgs{Path: "d/f.txt", Data: []byte("y")})
	if err == nil {
		t.Fatal("writing into a missing directory must fail")
	}
	if got := snapshotTree(t, base); len(got) != 0 {
		t.Fatalf("failed write left artifacts: %v", diffTrees(map[string]string{}, got))
	}
}

func filepathJoin(base, rel string) string {
	if base == "" {
		return rel
	}
	return base + string(os.PathSeparator) + rel
}
