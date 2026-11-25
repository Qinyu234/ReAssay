package executor

import (
	"encoding/json"
	"time"

	"reassay/agent"
	"reassay/filesystem"
	"reassay/hlc"
	"reassay/perm"
	"reassay/world"
)

type Result = agent.Result

type Config struct {
	Root              string
	Owner             string
	Project           string
	AllowIrreversible bool
	Now               func() time.Time
	Capability        *perm.Capability
}

type Executor struct {
	world             *world.World
	chain             *world.Chain
	fs                *filesystem.Manager
	clock             *hlc.Clock
	now               func() time.Time
	allowIrreversible bool
	capability        *perm.Capability
}

type Tool struct {
	Name        string
	Description string
	Parameters  json.RawMessage
}
