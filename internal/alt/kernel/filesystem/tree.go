package filesystem

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"sort"
	"strconv"
)

func TreeDigest(root *os.Root) (string, error) {
	if root == nil {
		return "", ErrPathUnsafe
	}
	entries := make([]string, 0)
	err := fs.WalkDir(root.FS(), ".", func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if filePath == "." {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return ErrPathUnsafe
		}
		if entry.IsDir() {
			if filePath == ".git" || filePath == ".reassay" {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if _, err := ValidatePath(filePath, false); err != nil {
			return nil
		}
		state, err := (&Engine{root: root}).State(filePath)
		if err != nil {
			return err
		}
		entries = append(entries, filePath+"\x00"+state.SHA256+"\x00"+state.Kind)
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(entries)
	hash := sha256.New()
	for _, entry := range entries {
		_, _ = hash.Write([]byte(strconv.Itoa(len(entry))))
		_, _ = hash.Write([]byte{':'})
		_, _ = hash.Write([]byte(entry))
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
