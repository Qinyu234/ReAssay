package fsops

import "context"

type Tier uint8

const (
	Tier0 Tier = 0

	Tier1 Tier = 1

	Tier2 Tier = 2

	Tier3 Tier = 3
)

type Action uint8

const (
	ActionRead Action = iota + 1

	ActionWrite
)

func (a Action) String() string {
	switch a {
	case ActionRead:
		return "read"
	case ActionWrite:
		return "write"
	default:
		return "invalid"
	}
}

type Gate interface {
	CheckRead(ctx context.Context, path string) error
	CheckWrite(ctx context.Context, path string) error
}

func (o *Ops) gateCheck(ctx context.Context, act Action, path string) error {
	if err := ctx.Err(); err != nil {
		return newError(CodeCanceled, "operation cancelled")
	}
	switch act {
	case ActionRead:
		if err := o.gate.CheckRead(ctx, path); err != nil {
			return gateError("read", path, err)
		}
	case ActionWrite:
		if err := o.gate.CheckWrite(ctx, path); err != nil {
			return gateError("write", path, err)
		}
	default:

		return newError(CodeInternal, "fsops: unknown action")
	}
	return nil
}
