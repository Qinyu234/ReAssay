package bash

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"reassay/world"
)

func exec(w *world.World, s *step, cwd string, mount Mount) (string, []world.Pair, error) {
	shownRedirect := s.redirect
	shownPath := s.path
	shownDst := s.dst

	if s.redirect != "" {
		target, err := mount.Relative(cwd, s.redirect, shownRedirect)
		if err != nil {
			return "", nil, err
		}
		inner := *s
		inner.redirect = ""
		inner.appendTo = false
		text, pairs, err := exec(w, &inner, cwd, mount)
		if err != nil {
			return "", nil, err
		}
		if len(pairs) != 0 {
			return "", nil, errors.New("redirect needs a stdout command")
		}
		if err := checkRedirectParent(w, target, shownRedirect); err != nil {
			return "", nil, err
		}
		pair, err := writePair(w, target, []byte(text), s.appendTo)
		if err != nil {
			return "", nil, err
		}
		return "", []world.Pair{pair}, nil
	}

	if s.kind == stepLs {
		return lsStepMounted(w, s, cwd, mount, shownPath)
	}
	converted, err := mountStep(mount, s, cwd, shownPath, shownDst)
	if err != nil {
		return "", nil, err
	}
	s = converted

	switch s.kind {
	case stepEcho:
		return string(s.text), nil, nil
	case stepCat:
		return catStep(w, s.paths)
	case stepLs:
		return lsStep(w, s.path)
	case stepGrep:
		return grepStep(w, s.needle, s.glob, s.grep)
	case stepHead:
		return headTailStep(w, s.path, s.lines, s.tail)
	case stepWc:
		return wcStep(w, s.path, s.wc)
	case stepFind:
		return findStep(w, s.path, s.glob)
	case stepDiff:
		return diffStep(w, s.src, s.dst)
	case stepPwd:
		return cwd + "\n", nil, nil
	case stepPipe:
		return pipeStep(w, s, cwd, mount)
	case stepTouch:
		exists, err := w.ExistsFile(s.path)
		if err != nil {
			return "", nil, err
		}
		if exists {
			return "", nil, nil
		}
		if err := checkRedirectParent(w, s.path, shownPath); err != nil {
			return "", nil, err
		}
		pair, err := writePair(w, s.path, nil, false)
		return "", onePair(pair), err
	case stepRm:
		pair, err := applyPair(w, world.Op{Kind: world.KindRm, Path: s.path})
		return "", onePair(pair), err
	case stepCp:
		if err := checkRedirectParent(w, s.dst, shownDst); err != nil {
			return "", nil, err
		}
		pair, err := applyPair(w, world.Op{Kind: world.KindCp, Src: s.src, Dst: s.dst})
		return "", onePair(pair), err
	case stepMv:
		pair, err := applyPair(w, world.Op{Kind: world.KindMv, Src: s.src, Dst: s.dst})
		return "", onePair(pair), err
	case stepRmdir:
		pair, err := applyPair(w, world.Op{Kind: world.KindRmdir, Path: s.path})
		return "", onePair(pair), err
	case stepMkdir:
		if !s.parents {
			pair, err := applyPair(w, world.Op{Kind: world.KindMkdir, Path: s.path})
			return "", onePair(pair), err
		}
		pairs, err := mkdirPairs(w, s.path)
		return "", pairs, err
	case stepSed:
		pairs, err := sedPairs(w, s.path, s.scripts)
		return "", pairs, err
	}
	return "", nil, fmt.Errorf("unregistered step kind %d", s.kind)
}

func mountStep(m Mount, s *step, cwd, shownPath, shownDst string) (*step, error) {
	clone := *s
	convert := func(path string) (string, error) {
		return m.Relative(cwd, path, path)
	}

	switch s.kind {
	case stepEcho, stepPwd:
		return &clone, nil
	case stepCat:
		clone.paths = make([]string, len(s.paths))
		for index, path := range s.paths {
			relative, err := convert(path)
			if err != nil {
				return nil, err
			}
			clone.paths[index] = relative
		}
	case stepGrep:
		layer, _, ok := m.Locate(cwd)
		if !ok {
			return nil, noSuch(cwd)
		}
		if s.glob == "" {
			if layer != LayerTree {
				return nil, noSuch(cwd)
			}
		} else {
			glob, err := m.Glob(cwd, s.glob)
			if err != nil {
				return nil, err
			}
			clone.glob = glob
		}
	case stepHead, stepWc, stepTouch, stepRm, stepRmdir, stepMkdir, stepSed:
		relative, err := m.Relative(cwd, s.path, shownPath)
		if err != nil {
			return nil, err
		}
		clone.path = relative
	case stepFind:
		relative, err := m.Relative(cwd, s.path, shownPath)
		if err != nil {
			return nil, err
		}
		clone.path = relative
	case stepDiff:
		left, err := m.Relative(cwd, s.src, s.src)
		if err != nil {
			return nil, err
		}
		right, err := m.Relative(cwd, s.dst, shownDst)
		if err != nil {
			return nil, err
		}
		clone.src, clone.dst = left, right
	case stepCp, stepMv:
		src, err := m.Relative(cwd, s.src, s.src)
		if err != nil {
			return nil, err
		}
		dst, err := m.Relative(cwd, s.dst, shownDst)
		if err != nil {
			return nil, err
		}
		clone.src, clone.dst = src, dst
	case stepPipe:
		return &clone, nil
	}
	return &clone, nil
}

func lsStepMounted(w *world.World, s *step, cwd string, mount Mount, shown string) (string, []world.Pair, error) {
	arg := s.path
	if arg == "" {
		arg = cwd
		if shown == "" {
			shown = cwd
		}
	}
	layer, relative, ok := mount.Locate(mount.Resolve(cwd, arg))
	if !ok {
		return "", nil, noSuch(shown)
	}
	switch layer {
	case LayerRoot:
		return mount.Owner + "/\n", nil, nil
	case LayerAccount:
		return mount.Project + "/\n", nil, nil
	}
	return lsStep(w, relative)
}

func onePair(pair world.Pair) []world.Pair {
	if pair.Forward.Kind == "" {
		return nil
	}
	return []world.Pair{pair}
}

func writePair(w *world.World, path string, content []byte, appendTo bool) (world.Pair, error) {
	kind := world.KindRedirect
	if appendTo {
		kind = world.KindRedirectAppend
	}
	return applyPair(w, world.Op{Kind: kind, Path: path, Content: content})
}

func checkRedirectParent(w *world.World, path, shown string) error {
	index := strings.LastIndex(path, "/")
	if index < 0 {
		return nil
	}
	isDir, err := w.IsDir(path[:index])
	if err != nil || !isDir {
		return fmt.Errorf("bash: %s: No such file or directory", shown)
	}
	return nil
}

func applyPair(w *world.World, op world.Op) (world.Pair, error) {
	inverse, err := op.Inverse(w)
	if err != nil {
		return world.Pair{}, err
	}
	if err := op.Apply(w); err != nil {
		return world.Pair{}, err
	}
	return world.Pair{Forward: op, Inverse: inverse}, nil
}

func mkdirPairs(w *world.World, path string) ([]world.Pair, error) {
	var pairs []world.Pair
	prefix := ""
	for _, part := range strings.Split(path, "/") {
		if part == "" {
			continue
		}
		if prefix == "" {
			prefix = part
		} else {
			prefix += "/" + part
		}
		isDir, err := w.IsDir(prefix)
		if err != nil {
			return nil, err
		}
		if isDir {
			continue
		}
		pair, err := applyPair(w, world.Op{Kind: world.KindMkdir, Path: prefix})
		if err != nil {
			return pairs, err
		}
		pairs = append(pairs, pair)
	}
	return pairs, nil
}

func sedPairs(w *world.World, path string, scripts []string) ([]world.Pair, error) {
	var pairs []world.Pair
	for _, script := range scripts {
		op, err := parseSed(script)
		if err != nil {
			return pairs, err
		}
		prior, err := w.ReadBytes(path)
		if err != nil {
			return pairs, err
		}
		doc, err := world.ParseDoc(prior)
		if err != nil {
			return pairs, err
		}
		for _, instruction := range sedCommands(doc, path, op) {
			pair, err := applyPair(w, instruction)
			if err != nil {
				return pairs, err
			}
			pairs = append(pairs, pair)
		}
	}
	return pairs, nil
}

func catStep(w *world.World, paths []string) (string, []world.Pair, error) {
	var b strings.Builder
	for _, path := range paths {
		bytes, err := w.ReadBytes(path)
		if err != nil {
			return "", nil, fmt.Errorf("cat: %s: %w", path, err)
		}
		b.Write(bytes)
	}
	return b.String(), nil, nil
}

func lsStep(w *world.World, dir string) (string, []world.Pair, error) {
	entries, err := w.ListDir(dir)
	if err != nil {
		return "", nil, err
	}
	if len(entries) == 0 {
		return "", nil, nil
	}
	return strings.Join(entries, "\n") + "\n", nil, nil
}

func grepStep(w *world.World, needle, glob string, opts grepOpts) (string, []world.Pair, error) {
	files, err := w.List()
	if err != nil {
		return "", nil, err
	}
	var hits []string
	for _, path := range files {
		if glob != "" && !globMatch(glob, path) {
			continue
		}
		bytes, err := w.ReadBytes(path)
		if err != nil {
			continue
		}
		for index, line := range splitTextLines(string(bytes)) {
			if lineMatches(line, needle, opts) {
				if opts.lineNumbers {
					hits = append(hits, fmt.Sprintf("%s:%d:%s", path, index+1, line))
				} else {
					hits = append(hits, fmt.Sprintf("%s:%s", path, line))
				}
				if len(hits) >= 500 {
					hits = append(hits, "(more than 500 matches; truncated)")
					return strings.Join(hits, "\n") + "\n", nil, nil
				}
			}
		}
	}
	if len(hits) == 0 {
		return "", nil, nil
	}
	return strings.Join(hits, "\n") + "\n", nil, nil
}

func lineMatches(line, needle string, opts grepOpts) bool {
	match := strings.Contains(line, needle)
	if opts.ignoreCase {
		match = strings.Contains(strings.ToLower(line), strings.ToLower(needle))
	}
	if opts.invert {
		return !match
	}
	return match
}

func headTailStep(w *world.World, path string, count uint64, tail bool) (string, []world.Pair, error) {
	bytes, err := w.ReadBytes(path)
	if err != nil {
		return "", nil, err
	}
	lines := splitTextLines(string(bytes))
	picked := pickLines(lines, count, tail)
	if len(picked) == 0 {
		return "", nil, nil
	}
	return strings.Join(picked, "\n") + "\n", nil, nil
}

func pickLines(lines []string, count uint64, tail bool) []string {
	if uint64(len(lines)) <= count {
		return lines
	}
	if tail {
		return lines[uint64(len(lines))-count:]
	}
	return lines[:count]
}

func wcStep(w *world.World, path string, mode wcMode) (string, []world.Pair, error) {
	bytes, err := w.ReadBytes(path)
	if err != nil {
		return "", nil, err
	}
	text := string(bytes)
	lines := len(splitTextLines(text))
	words := len(strings.Fields(text))
	switch mode {
	case wcLines:
		return strconv.Itoa(lines) + "\n", nil, nil
	case wcWords:
		return strconv.Itoa(words) + "\n", nil, nil
	case wcBytes:
		return strconv.Itoa(len(bytes)) + "\n", nil, nil
	default:
		return fmt.Sprintf("%d %d %d\n", lines, words, len(bytes)), nil, nil
	}
}

func findStep(w *world.World, dir, glob string) (string, []world.Pair, error) {
	files, err := w.List()
	if err != nil {
		return "", nil, err
	}
	prefix := strings.TrimSuffix(dir, "/")
	if prefix == "." {
		prefix = ""
	}
	scope := prefix
	if scope != "" {
		scope += "/"
	}
	var found []string
	for _, path := range files {
		if scope != "" && !strings.HasPrefix(path, scope) {
			continue
		}
		name := path
		if scope != "" {
			name = strings.TrimPrefix(path, scope)
		}
		if glob != "" && !segmentMatch(glob, name) {
			continue
		}
		shown := path
		if prefix != "" {
			shown = prefix + "/" + name
		}
		found = append(found, shown)
	}
	sort.Strings(found)
	if len(found) == 0 {
		return "", nil, nil
	}
	return strings.Join(found, "\n") + "\n", nil, nil
}

func diffStep(w *world.World, left, right string) (string, []world.Pair, error) {
	leftBytes, err := w.ReadBytes(left)
	if err != nil {
		return "", nil, err
	}
	rightBytes, err := w.ReadBytes(right)
	if err != nil {
		return "", nil, err
	}
	leftLines := splitTextLines(string(leftBytes))
	rightLines := splitTextLines(string(rightBytes))
	var out []string
	width := max(len(leftLines), len(rightLines))
	for index := 0; index < width; index++ {
		var l, r string
		var hasL, hasR bool
		if index < len(leftLines) {
			l, hasL = leftLines[index], true
		}
		if index < len(rightLines) {
			r, hasR = rightLines[index], true
		}
		if hasL && hasR && l == r {
			continue
		}
		out = append(out, fmt.Sprintf("%d\t<%s\t>%s", index+1, l, r))
	}
	if len(out) == 0 {
		return "identical\n", nil, nil
	}
	return strings.Join(out, "\n") + "\n", nil, nil
}

func pipeStep(w *world.World, s *step, cwd string, mount Mount) (string, []world.Pair, error) {
	text, pairs, err := exec(w, s.inner, cwd, mount)
	if err != nil {
		return "", nil, err
	}
	if len(pairs) != 0 {
		return "", nil, errors.New("pipe needs a stdout command on the left")
	}
	for _, filter := range s.stages {
		text, err = applyFilter(text, filter)
		if err != nil {
			return "", nil, err
		}
	}
	return text, nil, nil
}

func applyFilter(text string, filter stage) (string, error) {
	lines := splitTextLines(text)
	switch filter.verb {
	case "cat":
		return text, nil
	case "grep":
		var kept []string
		for _, line := range lines {
			if lineMatches(line, filter.needle, filter.grep) {
				kept = append(kept, line)
			}
		}
		return joinLines(kept), nil
	case "sort":
		sorted := append([]string(nil), lines...)
		if filter.ordered {
			sort.SliceStable(sorted, func(a, b int) bool {
				left, right := numericPrefix(sorted[a]), numericPrefix(sorted[b])
				if filter.reverse {
					return left > right
				}
				return left < right
			})
		} else if filter.reverse {
			sort.Sort(sort.Reverse(sort.StringSlice(sorted)))
		} else {
			sort.Strings(sorted)
		}
		return joinLines(sorted), nil
	case "uniq":
		var out []string
		previous := ""
		count := 0
		flush := func() {
			if count == 0 {
				return
			}
			if filter.counted {
				out = append(out, fmt.Sprintf("%d %s", count, previous))
			} else {
				out = append(out, previous)
			}
		}
		for _, line := range lines {
			if count > 0 && line == previous {
				count++
				continue
			}
			flush()
			previous, count = line, 1
		}
		flush()
		return joinLines(out), nil
	case "cut":
		var out []string
		for _, line := range lines {
			parts := strings.Split(line, filter.delim)
			var picked []string
			for _, field := range filter.fields {
				if field-1 < len(parts) {
					picked = append(picked, parts[field-1])
				}
			}
			out = append(out, strings.Join(picked, filter.delim))
		}
		return joinLines(out), nil
	case "head", "tail":
		return joinLines(pickLines(lines, filter.count, filter.tail)), nil
	case "wc":
		switch filter.wc {
		case wcLines:
			return strconv.Itoa(len(lines)) + "\n", nil
		case wcWords:
			return strconv.Itoa(len(strings.Fields(text))) + "\n", nil
		case wcBytes:
			return strconv.Itoa(len(text)) + "\n", nil
		default:
			return fmt.Sprintf("%d %d %d\n", len(lines), len(strings.Fields(text)), len(text)), nil
		}
	}
	return "", fmt.Errorf("pipe stage must read stdin: cat/grep/sort/uniq/cut/head/tail/wc/tee")
}

func numericPrefix(line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return line
	}
	return fields[0]
}

func splitTextLines(text string) []string {
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	if strings.HasSuffix(text, "\n") {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func joinLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}
