package main

import (
	"fmt"
	"sort"
	"strings"
)

// The four observers. None of them mutates, so none declares an inverse: an
// observation is not a commit, and the executor writes no frame for it.

func init() {
	registerCapability("read", &Capability{
		Prefix: "read", Tool: "Read", Permission: PermRead, Name: "read",
		Observes: true,
		Summary:  "read a file from the committed world; offset/limit are 1-based line numbers",
		Translate: func(args []string, _ map[string]string) (Request, error) {
			return readTranslate(args)
		},
		Exec: func(j Job) (CapResult, error) {
			// offset/limit are accepted and not yet applied: the kernel returns
			// the whole file, and pretending to paginate would be a lie.
			return readTransform(j, nil)
		},
	})

	registerCapability("list_dir", &Capability{
		Prefix: "list_dir", Tool: "ListDir", Permission: PermRead, Name: "list_dir",
		Observes: true,
		Summary:  "list the direct children of a prefix; directories are projected, and the root is written .",
		Translate: func(args []string, _ map[string]string) (Request, error) {
			if len(args) == 0 {
				return Request{Target: "."}, nil
			}
			if len(args) != 1 {
				return Request{}, fmt.Errorf("usage: list_dir [path]")
			}
			return Request{Target: args[0]}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			prefix := j.Request.Target
			if prefix == "." || prefix == "" {
				prefix = ""
			}
			seen := map[string]bool{}
			for path := range j.World {
				if prefix != "" && !strings.HasPrefix(path, prefix+"/") {
					continue
				}
				rest := path
				if prefix != "" {
					rest = strings.TrimPrefix(path, prefix+"/")
				}
				name := rest
				if i := strings.IndexByte(rest, '/'); i >= 0 {
					name = rest[:i] + "/"
				}
				seen[name] = true
			}
			names := make([]string, 0, len(seen))
			for name := range seen {
				names = append(names, name)
			}
			sort.Strings(names)
			return CapResult{
				Mutation: Mutation{Path: prefix, Args: j.Request.Args},
				Out:      []byte(strings.Join(names, "\n")),
			}, nil
		},
	})

	registerCapability("stat_path", &Capability{
		Prefix: "stat_path", Tool: "StatPath", Permission: PermRead, Name: "stat_path",
		Observes: true,
		Summary:  "one path's metadata: a file gives blob and size, a prefix gives its children; absent is the answer, not an error",
		Translate: func(args []string, _ map[string]string) (Request, error) {
			if len(args) == 0 {
				return Request{Target: "."}, nil
			}
			if len(args) != 1 {
				return Request{}, fmt.Errorf("usage: stat_path [path]")
			}
			return Request{Target: args[0]}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			target := j.Request.Target
			mutation := Mutation{Path: target, Args: j.Request.Args}
			if blob, ok := j.World[target]; ok {
				body, err := j.Store.Get(blob)
				if err != nil {
					return CapResult{}, err
				}
				return CapResult{
					Mutation: mutation,
					Out:      fmt.Appendf(nil, "file %s blob %s size %d", target, ShortID(blob), len(body)),
				}, nil
			}
			prefix := target
			if prefix == "." {
				prefix = ""
			}
			children := 0
			for path := range j.World {
				if prefix == "" || strings.HasPrefix(path, prefix+"/") {
					children++
				}
			}
			if children == 0 {
				return CapResult{Mutation: mutation,
					Out: fmt.Appendf(nil, "absent %s", target)}, nil
			}
			return CapResult{Mutation: mutation,
				Out: fmt.Appendf(nil, "prefix %s children %d", target, children)}, nil
		},
	})

	registerCapability("stat_blob", &Capability{
		Prefix: "stat_blob", Tool: "StatBlob", Permission: PermRead, Name: "stat_blob",
		Observes: true,
		Summary:  "look a content address up in the object store: present and how big. The store only grows, so present means immutable",
		Translate: func(args []string, _ map[string]string) (Request, error) {
			if len(args) != 1 {
				return Request{}, fmt.Errorf("usage: stat_blob <blob>")
			}
			return Request{Target: args[0]}, nil
		},
		Exec: func(j Job) (CapResult, error) {
			blob := j.Request.Target
			mutation := Mutation{Path: blob, Args: j.Request.Args}
			if !j.Store.Has(blob) {
				return CapResult{Mutation: mutation, Out: fmt.Appendf(nil, "absent %s", ShortID(blob))}, nil
			}
			body, err := j.Store.Get(blob)
			if err != nil {
				return CapResult{}, err
			}
			return CapResult{Mutation: mutation, Out: fmt.Appendf(nil, "blob %s size %d", ShortID(blob), len(body))}, nil
		},
	})
}

// readTranslate is the base read grammar, shared by every read arm: one path with
// an optional offset and limit. Keeping one copy is the point — a swap may change
// what is returned, never how the command is spelled.
func readTranslate(args []string) (Request, error) {
	if len(args) == 0 {
		return Request{}, fmt.Errorf("usage: read <path> [offset] [limit]")
	}
	if len(args) > 3 {
		return Request{}, fmt.Errorf("read takes at most three arguments: <path> [offset] [limit]")
	}
	request := Request{Target: args[0]}
	for i, name := range []string{"offset", "limit"} {
		if len(args) > i+1 {
			request.Args = append(request.Args, Arg{Name: name, Value: args[i+1]})
		}
	}
	return request, nil
}

// readTransform is the base read body. A nil transform is the plain read; an arm
// passes its own, so all four read the same way and differ only in the transform.
func readTransform(j Job, transform func([]byte) []byte) (CapResult, error) {
	text, ok, err := j.Text(j.Request.Target)
	if err != nil {
		return CapResult{}, err
	}
	if !ok {
		return CapResult{}, fmt.Errorf("%w: %s", ErrNoBlob, j.Request.Target)
	}
	out := []byte(text)
	if transform != nil {
		out = transform(out)
	}
	return CapResult{
		Mutation: Mutation{Path: j.Request.Target, Args: j.Request.Args},
		Out:      out,
	}, nil
}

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
