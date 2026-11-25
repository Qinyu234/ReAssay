package mcpserver

import "time"

const (
	defaultExecMax  = 8
	hardExecMax     = 32
	maxChildren     = 4
	maxChildSteps   = 12
	defaultMaxDepth = 2

	scheduledParallel    = 2
	scheduledTimeout     = 5 * time.Minute
	scheduledOutputBytes = 1 << 20
)
