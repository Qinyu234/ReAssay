package fsops

import "time"

// Every cap and default in this package is named here, with its unit, so no
// call site carries a bare number (style.md §5.4). Values pinned by
// docs/api_contract.md or docs/filesystem.md say so in the comment; the rest are
// this layer's own bounds and are justified individually.

const (
	// CatMaxBytes is the fs_cat content cap: api_contract.md §1.5 pairs the
	// 2 MiB cap with the truncated flag, and §1.2 repeats it for
	// eh.reconstruct(file). Exceeding it truncates rather than refuses.
	CatMaxBytes int64 = 2 << 20 // 2 MiB

	// SedRMaxLines is the fs_sed_r window cap ("window <= 2000 lines").
	SedRMaxLines = 2000

	// SedRMaxLineBytes bounds one line while scanning, so a single 1 GiB line
	// cannot exhaust memory. Exceeding it is ErrLineTooLong.
	SedRMaxLineBytes = 8 << 20 // 8 MiB

	// SedMaxFileBytes caps an fs_sed input and output. Whole-file-in-memory is the
	// price of an atomic replace; the cap is far above any source file.
	SedMaxFileBytes = 8 << 20 // 8 MiB

	// TeeMaxFileBytes caps an fs_tee payload (after append/truncate resolution).
	TeeMaxFileBytes = SedMaxFileBytes

	// LsMaxEntries caps one directory listing. Beyond it the listing is reported
	// truncated; the caller can descend instead.
	LsMaxEntries = 10000

	// GrepDefaultMaxResults bounds one grep when the caller asks for no cap.
	GrepDefaultMaxResults = 500
	// GrepMaxResults is the hard ceiling regardless of the argument.
	GrepMaxResults = 5000
	// GrepMaxLineBytes clips one reported line, so a minified file cannot inject
	// megabytes into a transcript.
	GrepMaxLineBytes = 4 << 10 // 4 KiB
	// GrepMaxFileBytes is the default per-file search cap.
	GrepMaxFileBytes int64 = 8 << 20 // 8 MiB
	// GrepMaxFiles bounds the number of files visited in one walk.
	GrepMaxFiles = 20000
	// GrepBinarySniffBytes is how much of a file is inspected for a NUL byte,
	// adopting ripgrep's "NUL in the first buffer" rule (research item 3).
	GrepBinarySniffBytes = 8 << 10 // 8 KiB
	// GrepMaxReportedSkips bounds the skip list, which is diagnostic, not a log.
	GrepMaxReportedSkips = 32

	// CpMaxDepth bounds a recursive copy. A deeper source is refused rather than
	// partially copied.
	CpMaxDepth = 64

	// ioChunkBytes is the read chunk for every streaming scan.
	ioChunkBytes = 32 << 10 // 32 KiB
	// ioInitialCapBytes pre-sizes an accumulator without trusting the caller.
	ioInitialCapBytes = 64 << 10 // 64 KiB

	// DefaultFileMode is the mode for a created file when the caller passes 0.
	DefaultFileMode = 0o644
	// DefaultDirMode is the mode for a created directory when the caller passes 0.
	DefaultDirMode = 0o755

	// tempNonceBytes is the size of the random half of a temp-file suffix.
	tempNonceBytes = 8
)

// Clock is the injected time source (style.md §5.8). The operator layer needs it
// only for the Chtimes path, which is not an operator here yet; it exists so a
// future timestamp-touching operator cannot reach for time.Now inside logic.
type Clock interface {
	Now() time.Time
}

// systemClock is the explicit default wired by New when no Clock is supplied.
// Naming it, rather than calling time.Now inline, is what keeps the seam visible.
type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }
