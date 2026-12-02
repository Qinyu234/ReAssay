//go:build windows

package cas

// SAFETY: blob durability is PutReader data-fsync; NTFS journals rename metadata.
func syncDir(string) error { return nil }
