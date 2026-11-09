package main

import (
	"fmt"
)

// exec used to run bash -c in the world root. Free shell is not a product
// capability (docs/00-product.md). The allowed path is: script registered on
// FS → registered instruction → Compiler → run binary via Process. Until those
// services exist, this capability still parses old text but Exec refuses.

func init() {
	registerCapability("exec", &Capability{
		Prefix: "exec", Tool: "Exec", Permission: PermExecute, Name: "exec",
		External: true, Meta: []string{"timeout"},
		Summary: `exec "<command>": refused — use registered FS script → Compiler → Process, not free bash -c`,
		Translate: func(args []string, meta map[string]string) (Request, error) {
			if len(args) != 1 {
				return Request{}, fmt.Errorf(`usage: exec "<command>" (refused: free shell)`)
			}
			_ = meta
			return Request{Args: []Arg{{Name: "command", Value: args[0]}}}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			_ = j
			return CapResult{}, fmt.Errorf("%w: free bash -c is forbidden; register a script on FS and run via Compiler→Process", ErrNoImpl)
		},
	})
}
