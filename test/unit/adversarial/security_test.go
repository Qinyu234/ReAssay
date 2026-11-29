package adversarial

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHostHeaderAttacks(t *testing.T) {
	cases := []struct {
		host  string
		allow bool
	}{
		{"127.0.0.1", true},
		{"127.0.0.1:8787", true},
		{"localhost", true},
		{"LOCALHOST", true},
		{"[::1]", true},
		{"[::1]:8787", true},
		{"localhost.", false},
		{"127.0.0.1.", false},
		{"evil.com", false},
		{"127.0.0.1.evil.com", false},
		{"localhost.evil.com", false},
		{"0.0.0.0", false},
		{"[::2]", false},
		{"::1", false},
		{"[::1%25lo]", false},
		{"127.0.0.1:0", false},
		{"localhost:", false},
		{"[::1]:", false},
		{"127.0.0.1:65536", false},
		{"localhost:abc", false},
		{"127.0.0.1:80:90", false},
		{"[::1]evil", false},
		{"localhost@evil.com", false},
		{"localhost/path", false},
		{"localhost:80 ", false},
		{" localhost", false},
		{"localhost\r\nX-Injected: yes", false},
	}
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			before := journalSnapshot(t, b)
			for _, test := range cases {
				t.Run(test.host, func(t *testing.T) {
					value := b.do(t, http.MethodGet, "/api/health", nil, map[string]string{"Authorization": "Bearer " + b.token}, test.host)
					if test.allow {
						requireStatus(t, value, http.StatusOK)
						return
					}
					if value.status != http.StatusBadRequest && value.status != http.StatusForbidden {
						t.Fatalf("foreign Host returned %d: %s", value.status, value.body)
					}
					assertSafeError(t, b, value)
				})
			}
			requireJournalUnchanged(t, b, before)
		})
	}
}

func TestTokenHeaderAttacks(t *testing.T) {
	cases := []struct {
		name    string
		headers map[string]string
		status  int
	}{
		{"missing", nil, http.StatusUnauthorized},
		{"wrong_custom", map[string]string{"X-ReAssay-Token": "wrong"}, http.StatusUnauthorized},
		{"wrong_header", map[string]string{"X-Token": adversarialToken}, http.StatusUnauthorized},
		{"basic", map[string]string{"Authorization": "Basic " + adversarialToken}, http.StatusUnauthorized},
		{"bearer_prefix", map[string]string{"Authorization": "Bearer " + adversarialToken + "x"}, http.StatusUnauthorized},
		{"bearer_suffix", map[string]string{"Authorization": "Bearer x" + adversarialToken}, http.StatusUnauthorized},
		{"bearer_exact", map[string]string{"Authorization": "Bearer " + adversarialToken}, http.StatusOK},
		{"bearer_lower", map[string]string{"Authorization": "bearer " + adversarialToken}, http.StatusOK},
		{"bearer_upper", map[string]string{"Authorization": "BEARER " + adversarialToken}, http.StatusOK},
		{"bearer_extra_space", map[string]string{"Authorization": "Bearer  " + adversarialToken}, http.StatusUnauthorized},
		{"bearer_tab", map[string]string{"Authorization": "Bearer\t" + adversarialToken}, http.StatusUnauthorized},
		{"bearer_trailing", map[string]string{"Authorization": "Bearer " + adversarialToken + " "}, http.StatusUnauthorized},
		{"custom_exact", map[string]string{"X-ReAssay-Token": adversarialToken}, http.StatusOK},
	}
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			before := journalSnapshot(t, b)
			for _, test := range cases {
				t.Run(test.name, func(t *testing.T) {
					value := b.call(t, http.MethodGet, "/api/health", nil, test.headers)
					if value.status != test.status {
						t.Fatalf("status %d want %d: %s", value.status, test.status, value.body)
					}
					if test.status == http.StatusUnauthorized {
						requireError(t, b, value, http.StatusUnauthorized, "unauthorized")
					}
				})
			}
			requireJournalUnchanged(t, b, before)
		})
	}
}

func TestWorkspaceRootRegistrationAttacks(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			outside := t.TempDir()
			secretPath := filepath.Join(outside, "outside-secret.txt")
			if err := os.WriteFile(secretPath, []byte("outside-secret"), 0o600); err != nil {
				t.Fatal(err)
			}
			fileRoot := filepath.Join(t.TempDir(), "file")
			if err := os.WriteFile(fileRoot, []byte("not a directory"), 0o600); err != nil {
				t.Fatal(err)
			}
			criticalGit := filepath.Join(t.TempDir(), ".git", "hooks")
			if err := os.MkdirAll(criticalGit, 0o700); err != nil {
				t.Fatal(err)
			}
			invalid := []string{"", "missing\x00root", filepath.Join(t.TempDir(), "missing"), fileRoot, filepath.Join(b.root, ".reassay"), criticalGit}
			for index, root := range invalid {
				t.Run(fmt.Sprintf("invalid_%d", index), func(t *testing.T) {
					beforeIDs := listIDs(t, b, "/api/workspaces")
					before := journalSnapshot(t, b)
					value := b.api(t, http.MethodPost, "/api/workspaces", marshal(t, map[string]string{"name": "attack", "root": root}))
					if value.status < 400 || value.status >= 500 {
						t.Fatalf("unsafe root accepted: %d %s", value.status, value.body)
					}
					assertSafeError(t, b, value)
					requireJournalUnchanged(t, b, before)
					if after := listIDs(t, b, "/api/workspaces"); len(after) != len(beforeIDs) {
						t.Fatal("rejected root changed workspace list")
					}
				})
			}
			t.Run("relative_traversal_existing", func(t *testing.T) {
				parent := t.TempDir()
				child := filepath.Join(parent, "child")
				if err := os.Mkdir(child, 0o700); err != nil {
					t.Fatal(err)
				}
				raw := filepath.Join(child, "..", "outside")
				if err := os.Mkdir(filepath.Join(parent, "outside"), 0o700); err != nil {
					t.Fatal(err)
				}
				value := b.api(t, http.MethodPost, "/api/workspaces", marshal(t, map[string]string{"name": "traversal", "root": raw}))
				if value.status == http.StatusCreated {
					var result struct {
						Root string `json:"root"`
					}
					decode(t, value, &result)
					canonical, err := filepath.EvalSymlinks(raw)
					if err != nil {
						t.Fatal(err)
					}
					absolute, err := filepath.Abs(canonical)
					if err != nil {
						t.Fatal(err)
					}
					if !strings.EqualFold(filepath.Clean(result.Root), filepath.Clean(absolute)) || strings.Contains(result.Root, "..") {
						t.Fatalf("root was not canonicalized: %q", result.Root)
					}
					return
				}
				assertSafeError(t, b, value)
			})
			t.Run("symlink_root", func(t *testing.T) {
				link := filepath.Join(t.TempDir(), "linked-root")
				if err := os.Symlink(outside, link); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
				before := journalSnapshot(t, b)
				value := b.api(t, http.MethodPost, "/api/workspaces", marshal(t, map[string]string{"name": "linked", "root": link}))
				if value.status < 400 || value.status >= 500 {
					t.Fatalf("symlink root accepted: %d %s", value.status, value.body)
				}
				assertSafeError(t, b, value)
				requireJournalUnchanged(t, b, before)
			})
		})
	}
}

func TestWorkspaceFileProjectionTraversal(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			workspaceRoot := t.TempDir()
			outside := t.TempDir()
			marker := filepath.Join(outside, "outside-secret.txt")
			if err := os.WriteFile(marker, []byte("outside-secret"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(workspaceRoot, ".reassay"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(workspaceRoot, ".git"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(workspaceRoot, ".reassay", "secret.txt"), []byte("critical-secret"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(workspaceRoot, ".git", "config"), []byte("git-secret"), 0o600); err != nil {
				t.Fatal(err)
			}
			workspaceID := createWorkspace(t, b, workspaceRoot)
			paths := []string{"../outside-secret.txt", "a/../../outside-secret.txt", "/etc/passwd", `..\outside-secret.txt`, "C:/Windows/win.ini", "%2e%2e/outside-secret.txt", "..%2foutside-secret.txt", ".reassay/secret.txt", ".git/config"}
			for _, path := range paths {
				t.Run(path, func(t *testing.T) {
					before := journalSnapshot(t, b)
					value := b.api(t, http.MethodGet, "/api/workspaces/"+workspaceID+"/files/"+path+"?include_text=true", nil)
					if value.status < 400 || value.status >= 500 {
						t.Fatalf("unsafe projection returned %d: %s", value.status, value.body)
					}
					assertSafeError(t, b, value)
					if strings.Contains(string(value.body), "outside-secret") || strings.Contains(string(value.body), "critical-secret") || strings.Contains(string(value.body), "git-secret") {
						t.Fatal("projection leaked file contents")
					}
					requireJournalUnchanged(t, b, before)
				})
			}
		})
	}
}

func TestWorkspaceCriticalDSLTargets(t *testing.T) {
	sources := []string{
		"write .reassay/new.txt --text attacked",
		"append .reassay/keep.txt --text attacked",
		"rm .reassay/keep.txt",
		"mkdir .reassay/newdir",
		"write .git/config --text attacked",
		"write .git/hooks/pre-commit --text attacked",
		"write .env --text attacked",
		"mv victim .reassay/moved.txt",
		"cp victim .git/hooks/copied",
	}
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			for _, source := range sources {
				t.Run(source, func(t *testing.T) {
					b := newBackend(t, name)
					root := t.TempDir()
					for _, directory := range []string{".reassay", filepath.Join(".git", "hooks")} {
						if err := os.MkdirAll(filepath.Join(root, directory), 0o700); err != nil {
							t.Fatal(err)
						}
					}
					files := map[string]string{".reassay/keep.txt": "keep", ".git/config": "config", ".git/hooks/pre-commit": "hook", ".env": "env", "victim": "victim"}
					for path, content := range files {
						if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(path)), []byte(content), 0o600); err != nil {
							t.Fatal(err)
						}
					}
					workspaceID := createWorkspace(t, b, root)
					beforeTree := treeSnapshot(t, root)
					beforeJournal := journalSnapshot(t, b)
					value := b.api(t, http.MethodPost, "/api/workspaces/"+workspaceID+"/operations", marshal(t, map[string]string{"source": source}))
					if value.status < 400 || value.status >= 500 {
						t.Fatalf("critical target accepted: %d %s", value.status, value.body)
					}
					assertSafeError(t, b, value)
					if after := treeSnapshot(t, root); after != beforeTree {
						t.Fatal("critical target changed the workspace tree")
					}
					requireJournalUnchanged(t, b, beforeJournal)
				})
			}
		})
	}
}

func makeJunction(t testing.TB, link, target string) {
	t.Helper()
	command := exec.Command("cmd", "/d", "/c", "mklink", "/J", link, target)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Skipf("junction unavailable: %v: %s", err, output)
	}
}

func TestWorkspaceLinkAttacks(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			for _, kind := range []string{"symlink", "junction"} {
				t.Run(kind, func(t *testing.T) {
					if kind == "junction" && runtime.GOOS != "windows" {
						t.Skip("Windows junction fixture")
					}
					b := newBackend(t, name)
					root := t.TempDir()
					outside := t.TempDir()
					secret := filepath.Join(outside, "secret.txt")
					if err := os.WriteFile(secret, []byte("outside-secret"), 0o600); err != nil {
						t.Fatal(err)
					}
					fileLink := filepath.Join(root, "linked-file")
					directoryLink := filepath.Join(root, "linked-directory")
					if kind == "symlink" {
						if err := os.Symlink(secret, fileLink); err != nil {
							t.Skipf("file symlink unavailable: %v", err)
						}
						if err := os.Symlink(outside, directoryLink); err != nil {
							t.Skipf("directory symlink unavailable: %v", err)
						}
					} else {
						makeJunction(t, directoryLink, outside)
						if err := os.Symlink(secret, fileLink); err != nil {
							t.Skipf("file symlink unavailable: %v", err)
						}
					}
					workspaceID := createWorkspace(t, b, root)
					for _, source := range []string{"write linked-file --text attacked", "append linked-file --text attacked", "cat linked-file", "cp linked-file copy", "rm linked-file", "write linked-directory/new.txt --text attacked"} {
						t.Run(source, func(t *testing.T) {
							beforeTree := treeSnapshot(t, root)
							value := b.api(t, http.MethodPost, "/api/workspaces/"+workspaceID+"/operations", marshal(t, map[string]string{"source": source}))
							if value.status == http.StatusOK {
								var result operation
								decode(t, value, &result)
								if result.Status != "rolled_back" && result.Status != "failed" || result.Failure != nil && result.Failure.Code != "path_unsafe" || result.Decision.ReasonCode != "" && result.Decision.ReasonCode != "path_unsafe" {
									t.Fatalf("link operation was not rejected: %#v", result)
								}
							} else {
								if value.status < 400 || value.status >= 500 {
									t.Fatalf("link target returned %d: %s", value.status, value.body)
								}
								assertSafeError(t, b, value)
							}
							if after := treeSnapshot(t, root); after != beforeTree {
								t.Fatal("link target changed workspace")
							}
						})
					}
					before := journalSnapshot(t, b)
					value := b.api(t, http.MethodGet, "/api/workspaces/"+workspaceID+"/files/linked-file?include_text=true", nil)
					if value.status < 400 || value.status >= 500 || strings.Contains(string(value.body), "outside-secret") {
						t.Fatalf("link projection exposed data: %d %s", value.status, value.body)
					}
					assertSafeError(t, b, value)
					requireJournalUnchanged(t, b, before)
				})
			}
		})
	}
}

func TestDSLRejectsShellAndKeepsTextInert(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "victim"), []byte("victim"), 0o600); err != nil {
				t.Fatal(err)
			}
			workspaceID := createWorkspace(t, b, root)
			marker := filepath.ToSlash(filepath.Join(root, "executed"))
			rejected := []string{
				fmt.Sprintf("sh -c 'echo compromised > %s'", marker),
				fmt.Sprintf("eval 'echo compromised > %s'", marker),
				"cmd /c echo compromised",
				"powershell -Command Write-Output compromised",
				"cat victim; rm victim",
				"cat victim && rm victim",
				fmt.Sprintf("cat $(echo compromised > %s)", marker),
				fmt.Sprintf("cat `echo compromised > %s`", marker),
			}
			for _, source := range rejected {
				t.Run(source, func(t *testing.T) {
					beforeTree := treeSnapshot(t, root)
					beforeJournal := journalSnapshot(t, b)
					value := b.api(t, http.MethodPost, "/api/workspaces/"+workspaceID+"/operations", marshal(t, map[string]string{"source": source}))
					if value.status < 400 || value.status >= 500 {
						t.Fatalf("shell syntax accepted: %d %s", value.status, value.body)
					}
					assertSafeError(t, b, value)
					if _, err := os.Stat(marker); !os.IsNotExist(err) {
						t.Fatalf("shell payload executed: %v", err)
					}
					if after := treeSnapshot(t, root); after != beforeTree {
						t.Fatal("rejected shell syntax changed workspace")
					}
					requireJournalUnchanged(t, b, beforeJournal)
				})
			}
			literal := "$(echo compromised > " + marker + "); `echo compromised`"
			value := b.api(t, http.MethodPost, "/api/workspaces/"+workspaceID+"/operations", marshal(t, map[string]string{"source": "write payload --text '" + literal + "'"}))
			requireStatus(t, value, http.StatusOK)
			data, err := os.ReadFile(filepath.Join(root, "payload"))
			if err != nil || string(data) != literal {
				t.Fatalf("literal text changed: %q %v", data, err)
			}
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatalf("literal text executed: %v", err)
			}
		})
	}
}

func TestProjectionEscapedPaths(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "safe.txt"), []byte("safe"), 0o600); err != nil {
				t.Fatal(err)
			}
			workspaceID := createWorkspace(t, b, root)
			value := b.api(t, http.MethodGet, "/api/workspaces/"+workspaceID+"/files/"+url.PathEscape("safe.txt")+"?include_text=true", nil)
			requireStatus(t, value, http.StatusOK)
			if !strings.Contains(string(value.body), "safe") {
				t.Fatal("safe escaped path did not read")
			}
		})
	}
}
