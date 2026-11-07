package main

import "strings"

// The three demo read arms. They exist so one capability can be swapped for
// another version of itself while everything else stays fixed: same input, same
// path, one variable changed. They are capabilities, not a separate table.
//
// Each one is an observer: it reads a path and returns transformed bytes, so
// none of them declares an inverse and none writes a frame. The argument grammar
// is the base `read`'s, so a swap cannot change how the command is spelled.

func init() {
	registerCapability("read.echo", &Capability{
		Prefix: "read", Tool: "Read", Permission: PermRead, Name: "read",
		Observes: true,
		Summary:  "return the observed bytes verbatim. The baseline arm.",
		Translate: func(args []string, _ map[string]string) (Request, error) {
			return readTranslate(args)
		},
		Exec: func(j Job) (CapResult, error) {
			return readTransform(j, echoTransform)
		},
		Transform: echoTransform,
	})

	registerCapability("read.upper", &Capability{
		Prefix: "read", Tool: "Read", Permission: PermRead, Name: "read",
		Observes: true,
		Summary:  "return the observed bytes upper-cased. One variable: case.",
		Translate: func(args []string, _ map[string]string) (Request, error) {
			return readTranslate(args)
		},
		Exec: func(j Job) (CapResult, error) {
			return readTransform(j, upperTransform)
		},
		Transform: upperTransform,
	})

	registerCapability("read.trim", &Capability{
		Prefix: "read", Tool: "Read", Permission: PermRead, Name: "read",
		Observes: true,
		Summary:  "return the observed bytes trimmed. One variable: whitespace.",
		Translate: func(args []string, _ map[string]string) (Request, error) {
			return readTranslate(args)
		},
		Exec: func(j Job) (CapResult, error) {
			return readTransform(j, trimTransform)
		},
		Transform: trimTransform,
	})
}

func echoTransform(in []byte) []byte {
	return append([]byte("v1:"), in...)
}

func upperTransform(in []byte) []byte {
	return []byte("v2:" + strings.ToUpper(string(in)))
}

func trimTransform(in []byte) []byte {
	return []byte("v3:" + strings.TrimSpace(string(in)))
}
