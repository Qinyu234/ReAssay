
package filesystem

import "os"

func hasReparsePoint(os.FileInfo) bool { return false }

func effectiveWorkspaceMode(requested uint32, isDir bool) uint32 { return requested }

func secureEvidencePath(string, bool) error { return nil }

func syncEvidenceDir(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}
