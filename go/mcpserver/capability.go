package mcpserver

import (
	"context"

	"reassay/executor"
)

type capabilityOps struct {
	digest    string
	delegate  bool
	execute   func(context.Context, executor.Call) (executor.Operation, executor.Result)
	attenuate func(string, bool) (*capabilityOps, error)
}

func (c *capabilityOps) Digest() string { return c.digest }

func (c *capabilityOps) Delegate() bool { return c.delegate }

func (c *capabilityOps) Execute(ctx context.Context, call executor.Call) (executor.Operation, executor.Result) {
	return c.execute(ctx, call)
}

func (c *capabilityOps) Attenuate(child string, delegate bool) (*capabilityOps, error) {
	return c.attenuate(child, delegate)
}

func newCapabilityOps[C interface {
	Digest() string
	Delegate() bool
	Narrow(string, bool) (C, error)
}](
	sessionID string, capability C,
	execute func(context.Context, C, string, executor.Call) (executor.Operation, executor.Result),
) *capabilityOps {
	ops := &capabilityOps{
		digest: capability.Digest(), delegate: capability.Delegate(),
		execute: func(ctx context.Context, call executor.Call) (executor.Operation, executor.Result) {
			return execute(ctx, capability, sessionID, call)
		},
	}
	ops.attenuate = func(child string, delegate bool) (*capabilityOps, error) {
		childCapability, err := capability.Narrow(child, delegate)
		if err != nil {
			return nil, err
		}
		return newCapabilityOps(child, childCapability, execute), nil
	}
	return ops
}
