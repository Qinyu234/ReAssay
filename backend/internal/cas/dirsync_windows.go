//go:build windows

package cas

// syncDir is a no-op on Windows.
//
// SAFETY: durability of a published blob rests on the data fsync performed
// before the rename (BlobStore.PutReader). NTFS journals metadata, so a
// completed rename survives a crash without an explicit directory flush, and
// os.Open on a directory yields a handle without GENERIC_WRITE, so
// FlushFileBuffers is not available for it in the first place.
func syncDir(string) error { return nil }
