package bash

import (
	"path/filepath"
	"strings"

	"reassay/world"
)

var effectReadOnlyVerbs = map[string]map[string]bool{
	"git": {
		"status": true, "log": true, "diff": true, "rev-parse": true,
		"show": true, "ls-files": true, "ls-tree": true,
	},
	"docker": {
		"ps": true, "images": true, "inspect": true, "logs": true,
		"version": true, "info": true, "top": true, "port": true,
		"ls": true, "list": true, "status": true,
		"get": true, "describe": true, "explain": true,
		"api-resources": true, "template": true,
	},
	"net": {},
}

var effectFlagsWithValue = map[string]bool{
	"-C": true, "-c": true, "--git-dir": true, "--work-tree": true,
	"--context": true, "-H": true, "--host": true, "--config": true,
	"--namespace": true, "-n": true, "--kubeconfig": true,
}

func (a Atom) Effects() []world.Op {
	if a.External != nil {
		return externalEffects(a.Text, a.External)
	}
	if a.Step == nil {
		return nil
	}
	switch a.Step.kind {
	case stepTouch:
		return []world.Op{{Kind: world.KindRedirect, Path: a.Step.path}}
	case stepCp:
		return []world.Op{{Kind: world.KindCp, Src: a.Step.src, Dst: a.Step.dst}}
	case stepMv:
		return []world.Op{{Kind: world.KindMv, Src: a.Step.src, Dst: a.Step.dst}}
	case stepRm:
		return []world.Op{{Kind: world.KindRm, Path: a.Step.path}}
	case stepMkdir:
		return []world.Op{{Kind: world.KindMkdir, Path: a.Step.path}}
	case stepRmdir:
		return []world.Op{{Kind: world.KindRmdir, Path: a.Step.path}}
	case stepSed:
		return []world.Op{{Kind: world.KindSedSubst, Path: a.Step.path}}
	}
	if a.Step.redirect == "" {
		return nil
	}
	kind := world.KindRedirect
	if a.Step.appendTo {
		kind = world.KindRedirectAppend
	}
	return []world.Op{{Kind: kind, Path: a.Step.redirect}}
}

func externalReadOnly(program string, argv []string) bool {
	if Toolchain(program) {
		return false
	}
	if _, ok := effectKind(program); !ok {
		return false
	}
	return effectReadOnly(program, argv)
}

func externalEffects(text string, argv []string) []world.Op {
	if len(argv) == 0 {
		return nil
	}
	program := argv[0]
	if Toolchain(program) {
		return nil
	}
	if _, ok := effectKind(program); !ok {
		return nil
	}
	if effectReadOnly(program, argv) {
		return nil
	}
	shown := strings.TrimSpace(text)
	if shown == "" {
		shown = strings.Join(argv, " ")
	}
	return []world.Op{{Kind: world.KindExtEffect, Path: shown}}
}

func effectReadOnly(program string, argv []string) bool {
	resource, ok := effectKind(program)
	if !ok {
		return false
	}
	verbs := effectReadOnlyVerbs[resource]
	if len(verbs) == 0 {
		return false
	}
	word := effectSubcommand(argv)
	return word != "" && verbs[word]
}

func effectSubcommand(argv []string) string {
	for index := 1; index < len(argv); index++ {
		arg := argv[index]
		if strings.HasPrefix(arg, "-") {
			if effectFlagsWithValue[arg] {
				index++
			}
			continue
		}
		return strings.ToLower(filepath.Base(arg))
	}
	return ""
}
