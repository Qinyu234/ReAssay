package fsops

import "time"

const (
	CatMaxBytes int64 = 2 << 20

	SedRMaxLines = 2000

	SedRMaxLineBytes = 8 << 20

	SedMaxFileBytes = 8 << 20

	TeeMaxFileBytes = SedMaxFileBytes

	LsMaxEntries = 10000

	GrepDefaultMaxResults = 500

	GrepMaxResults = 5000

	GrepMaxLineBytes = 4 << 10

	GrepMaxFileBytes int64 = 8 << 20

	GrepMaxFiles = 20000

	GrepBinarySniffBytes = 8 << 10

	GrepMaxReportedSkips = 32

	CpMaxDepth = 64

	ioChunkBytes = 32 << 10

	ioInitialCapBytes = 64 << 10

	DefaultFileMode = 0o644

	DefaultDirMode = 0o755

	tempNonceBytes = 8
)

type Clock interface {
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }
