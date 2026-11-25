package scheduler

import (
	"context"
	"errors"
	"time"
)

var ErrMaxTasks = errors.New("scheduler: task limit exceeded")

type Limits struct {
	MaxParallel    int
	MaxTasks       int
	MaxOutputBytes int
	TaskTimeout    time.Duration
}

type Task struct {
	ID         string
	ReadPaths  []string
	WritePaths []string
	Run        func(context.Context) (any, error)
}

type Outcome struct {
	Index   int
	Value   any
	Err     error
	Started time.Time
	Ended   time.Time
}

type Engine struct {
	limits Limits
}

func New(limits Limits) *Engine {
	if limits.MaxParallel <= 0 {
		limits.MaxParallel = 1
	}
	return &Engine{limits: limits}
}

type taskResult struct {
	index   int
	value   any
	err     error
	started time.Time
	ended   time.Time
}
