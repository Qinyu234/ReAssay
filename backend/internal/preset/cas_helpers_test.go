package preset

import (
	"path"
	"reflect"
	"regexp"
	"testing"

	"github.com/reassay/reassay/internal/cas"
	"github.com/reassay/reassay/internal/store"
)

func snapshotWithFiles(t *testing.T, contents map[string]string) snapshotState {
	t.Helper()
	blobs, err := cas.OpenBlobStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	state := snapshotState{
		files:  map[string]cas.Entry{},
		dirs:   map[string]bool{"": true},
		loader: &store.CASLoader{Blobs: blobs},
	}
	for name, content := range contents {
		hash, err := blobs.Put([]byte(content))
		if err != nil {
			t.Fatal(err)
		}
		state.files[name] = cas.Entry{Name: path.Base(name), Kind: cas.KindFile, Hash: hash}
		for dir := path.Dir(name); ; dir = path.Dir(dir) {
			if dir == "." {
				dir = ""
			}
			state.dirs[dir] = true
			if dir == "" {
				break
			}
		}
	}
	return state
}

func globNames(items []map[string]any) []string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item["name"].(string))
	}
	return names
}

func TestGlobSnapshotHonorsMaxDepthAndNestedPatterns(t *testing.T) {
	state := snapshotWithFiles(t, map[string]string{
		"top.md":      "x",
		"a/e.md":      "x",
		"a/b/d.md":    "x",
		"a/b/c.txt":   "x",
		"a/b/deep.md": "x",
	})

	if got, want := globNames(globSnapshot(state, "", "*.md", 2)), []string{"a/e.md", "top.md"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("depth 2 = %v, want %v", got, want)
	}
	if got, want := globNames(globSnapshot(state, "", "*.md", 0)), []string{"a/b/d.md", "a/b/deep.md", "a/e.md", "top.md"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("unbounded = %v, want %v", got, want)
	}
	if got, want := globNames(globSnapshot(state, "a", "b/*.md", 0)), []string{"b/d.md", "b/deep.md"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("nested pattern = %v, want %v", got, want)
	}
	if got, want := globNames(globSnapshot(state, "a", "b/*.md", 1)), []string{}; !reflect.DeepEqual(got, want) {
		t.Fatalf("depth 1 = %v, want %v", got, want)
	}
}

func TestGrepSnapshotLoadsAncestorGitignore(t *testing.T) {
	state := snapshotWithFiles(t, map[string]string{
		"root.txt":     "needle\n",
		"ignored.txt":  "needle\n",
		".gitignore":   "ignored.txt\n",
		"a/.gitignore": "b/\n",
		"a/keep.txt":   "needle\n",
		"a/b/c.txt":    "needle\n",
	})
	re := regexp.MustCompile("needle")
	var paths []string
	for _, match := range grepSnapshot(state, re, "") {
		paths = append(paths, match["path"].(string))
	}
	if want := []string{"a/keep.txt", "root.txt"}; !reflect.DeepEqual(paths, want) {
		t.Fatalf("matches = %v, want %v", paths, want)
	}
}
