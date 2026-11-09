package main

import (
	"fmt"
)

// exec used to run bash -c in the world root. That is not a product capability:
// Registration is the privileged surface; every other caller is an external user
// and may only invoke closed, registered instructions. Free shell has no reliable
// inverse and bypasses the finite-instruction rule (docs/00-product.md).
//
// The capability remains registered so old text still parses, but Exec refuses.

func init() {
	registerCapability("exec", &Capability{
		Prefix: "exec", Tool: "Exec", Permission: PermExecute, Name: "exec",
		External: true, Meta: []string{"timeout"},
		Summary: `exec "<command>": refused — free shell is not a product capability; register a closed capability instead`,
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) != 1 {
				return Request{}, fmt.Errorf(`usage: exec "<command>" (refused at execution)`)
			}
			_ = meta
			return Request{Args: []Arg{{Name: "command", Value: args[0]}}}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			_ = j
			return CapResult{}, fmt.Errorf("%w: free exec/bash is not a product capability; only registered closed instructions run", ErrNoImpl)
		},
	})
}
