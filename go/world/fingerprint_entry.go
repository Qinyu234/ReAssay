package world

import (
	"fmt"
	"io/fs"
	"os"
)

func fingerprintEntry(paths map[string]string, path, relative string, entry fs.DirEntry) error {
	info, err := entry.Info()
	if err != nil {
		return fmt.Errorf("read %s: %w", relative, err)
	}
	switch {
	case info.IsDir():
		paths[relative+"/"] = emptyDigest
	case info.Mode().IsRegular():
		links, err := linkCount(path, info)
		if err != nil {
			return fmt.Errorf("read link count of %s: %w", relative, err)
		}
		if links > 1 {
			return fmt.Errorf("state file %s has %d hard links: its bytes also live outside the world, so the fingerprint cannot guarantee it is not rewritten afterwards", relative, links)
		}
		bytes, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", relative, err)
		}
		paths[relative] = DigestOf(bytes)
	default:
		return fmt.Errorf("state directory contains a link or non-regular file %s (%s): refusing to follow", relative, info.Mode())
	}
	return nil
}
