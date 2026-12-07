package preset

import (
	"context"
	"errors"
)

var ErrExecutorRequired = errors.New("preset: executor required")

var ErrEditAnchorMismatch = errors.New("ErrEditAnchorMismatch")
var ErrUnauthorizedScope = errors.New("ErrUnauthorizedScope")
var ErrSessionNotReady = errors.New("ErrSessionNotReady")
var ErrTurnRevoked = errors.New("ErrTurnRevoked")
var ErrCASFirst = errors.New("ErrCASFirst")

type Result struct {
	Output any `json:"output"`
}

type Executor interface {
	Execute(ctx context.Context, lowered Lowering) (Result, error)
}

func Invoke(ctx context.Context, executor Executor, call Call) (Result, error) {
	if executor == nil {
		return Result{}, ErrExecutorRequired
	}
	lowered, err := Lower(call)
	if err != nil {
		return Result{}, err
	}
	return executor.Execute(ctx, lowered)
}
