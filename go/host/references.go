package host

import (
	"bytes"
	"net/http"
	"os"
	pathpkg "path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	refMaxFiles      = 1000
	refMaxBytes      = 8 * 1024 * 1024
	refMaxPerSection = 200
	refMaxTextRunes  = 160
)

type referenceLimits struct {
	files     int
	bytes     int
	fileBytes int
	refs      int
}

var standardReferenceLimits = referenceLimits{
	files: refMaxFiles, bytes: refMaxBytes, fileBytes: maxFileBytes, refs: refMaxPerSection,
}

type refItem struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
	Kind string `json:"kind"`
}

type referencesResponse struct {
	Path      string    `json:"path"`
	Line      int       `json:"line"`
	Outgoing  []refItem `json:"outgoing"`
	Incoming  []refItem `json:"incoming"`
	Truncated bool      `json:"truncated"`
}

type rawReference struct {
	target string
	line   int
	kind   string
}

type referenceEdge struct {
	source string
	target string
	line   int
	text   string
	kind   string
}

type referenceLookup struct {
	files map[string][]byte
	paths map[string]string
}

var (
	markdownLinkRe  = regexp.MustCompile(`\]\(\s*<?([^)\s>]+)>?(?:\s+["'][^"']*["'])?\s*\)`)
	markdownDefRe   = regexp.MustCompile(`^\s{0,3}\[[^\]]+\]:\s*(\S+)`)
	importStringRe  = regexp.MustCompile("\"([^\"]+)\"|`([^`]+)`")
	jsFromRe        = regexp.MustCompile(`\bfrom\s+["']([^"']+)["']`)
	jsRequireRe     = regexp.MustCompile(`\brequire\s*\(\s*["']([^"']+)["']`)
	jsImportRe      = regexp.MustCompile(`\bimport\s*\(\s*["']([^"']+)["']`)
	pyFromRe        = regexp.MustCompile(`^\s*from\s+([.\w]+)\s+import\b`)
	pyImportRe      = regexp.MustCompile(`^\s*import\s+([\w.]+(?:\s*,\s*[\w.]+)*)`)
	cIncludeRe      = regexp.MustCompile(`^\s*#\s*include\s*"([^"]+)"`)
	htmlRefRe       = regexp.MustCompile(`(?i)\b(?:src|href)\s*=\s*["']([^"']+)["']`)
	shellSourceRe   = regexp.MustCompile(`^\s*(?:source|\.)\s+(\S+)`)
	referenceExts   = []string{".go", ".md", ".js", ".ts", ".tsx", ".jsx", ".py", ".rs", ".c", ".h", ".css", ".html", ".json"}
	referenceBadURL = []string{"http:", "https:", "mailto:", "data:", "javascript:", "tel:"}
)

func defaultReferenceLimits() referenceLimits {
	return standardReferenceLimits
}

func normalizeReferenceLimits(limits referenceLimits) referenceLimits {
	if limits.files <= 0 {
		limits.files = refMaxFiles
	}
	if limits.bytes <= 0 {
		limits.bytes = refMaxBytes
	}
	if limits.fileBytes <= 0 {
		limits.fileBytes = maxFileBytes
	}
	if limits.refs <= 0 {
		limits.refs = refMaxPerSection
	}
	return limits
}

func referenceTextFile(name string) bool {
	if pathpkg.Base(name) == "go.mod" {
		return true
	}
	switch strings.ToLower(pathpkg.Ext(name)) {
	case ".go", ".js", ".mjs", ".cjs", ".ts", ".tsx", ".jsx", ".md", ".markdown",
		".py", ".rs", ".c", ".h", ".cc", ".cpp", ".hpp", ".java", ".kt", ".css",
		".html", ".htm", ".json", ".yaml", ".yml", ".toml", ".sh", ".bash", ".ps1", ".txt":
		return true
	}
	return false
}

func newReferenceLookup(files map[string][]byte) *referenceLookup {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	lookup := &referenceLookup{files: files, paths: make(map[string]string, len(files))}
	for _, name := range names {
		key := strings.ToLower(name)
		if _, ok := lookup.paths[key]; !ok {
			lookup.paths[key] = name
		}
	}
	return lookup
}

func (l *referenceLookup) match(name string) (string, bool) {
	actual, ok := l.paths[strings.ToLower(name)]
	return actual, ok
}

func (l *referenceLookup) matchFile(name string) (string, bool) {
	cleaned := pathpkg.Clean(strings.TrimPrefix(name, "/"))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", false
	}
	if actual, ok := l.match(cleaned); ok {
		return actual, true
	}
	if pathpkg.Ext(cleaned) != "" {
		return "", false
	}
	for _, ext := range referenceExts {
		if actual, ok := l.match(cleaned + ext); ok {
			return actual, true
		}
	}
	for _, ext := range referenceExts {
		if actual, ok := l.match(pathpkg.Join(cleaned, "index"+ext)); ok {
			return actual, true
		}
	}
	return "", false
}

func cleanReferenceTarget(raw string) string {
	target := strings.TrimSpace(raw)
	target = strings.Trim(target, "<>")
	target = strings.Trim(target, "\"'")
	if i := strings.IndexAny(target, "?#"); i >= 0 {
		target = target[:i]
	}
	target = strings.TrimSpace(target)
	target = strings.TrimRight(target, ".,;:!?")
	target = strings.Trim(target, "\"'")
	return target
}

func isExternalReference(target string) bool {
	if strings.HasPrefix(target, "//") || strings.HasPrefix(target, "#") {
		return true
	}
	lower := strings.ToLower(target)
	for _, prefix := range referenceBadURL {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return strings.Contains(target, "://")
}

func resolveReference(source, target string, lookup *referenceLookup) (string, bool) {
	target = cleanReferenceTarget(target)
	if target == "" || isExternalReference(target) {
		return "", false
	}
	var candidates []string
	if strings.HasPrefix(target, "/") {
		candidates = append(candidates, strings.TrimLeft(target, "/"))
	} else if strings.HasPrefix(target, "./") || strings.HasPrefix(target, "../") || target == "." || target == ".." {
		candidates = append(candidates, pathpkg.Join(pathpkg.Dir(source), target))
	} else {
		candidates = append(candidates, pathpkg.Join(pathpkg.Dir(source), target))
		if pathpkg.Dir(source) != "." {
			candidates = append(candidates, target)
		}
	}
	for _, candidate := range candidates {
		if actual, ok := lookup.matchFile(candidate); ok {
			return actual, true
		}
	}
	return "", false
}

func pythonReferenceTarget(module, source string) string {
	dots := 0
	for dots < len(module) && module[dots] == '.' {
		dots++
	}
	rest := strings.ReplaceAll(module[dots:], ".", "/")
	if dots == 0 {
		return rest
	}
	base := pathpkg.Dir(source)
	for i := 1; i < dots; i++ {
		base = pathpkg.Join(base, "..")
	}
	if rest == "" {
		return base
	}
	return pathpkg.Join(base, rest)
}

func nearestGoModule(source string, lookup *referenceLookup) (string, string, bool) {
	dir := pathpkg.Dir(source)
	for {
		if actual, ok := lookup.match(pathpkg.Join(dir, "go.mod")); ok {
			content := lookup.files[actual]
			for _, line := range strings.Split(string(content), "\n") {
				fields := strings.Fields(strings.TrimSpace(line))
				if len(fields) >= 2 && fields[0] == "module" {
					return strings.Trim(fields[1], "\"'"), dir, true
				}
			}
			return "", "", false
		}
		if dir == "." || dir == "" {
			return "", "", false
		}
		dir = pathpkg.Dir(dir)
	}
}

func uniqueReferenceInDir(dir string, files map[string][]byte) (string, bool) {
	dir = pathpkg.Clean(dir)
	if dir == ".." || strings.HasPrefix(dir, "../") {
		return "", false
	}
	names := make([]string, 0)
	for name := range files {
		if pathpkg.Dir(name) == dir && referenceTextFile(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if len(names) == 1 {
		return names[0], true
	}
	return "", false
}

func resolveGoReference(source, target string, lookup *referenceLookup) (string, bool) {
	if actual, ok := resolveReference(source, target, lookup); ok {
		return actual, true
	}
	module, modDir, ok := nearestGoModule(source, lookup)
	if !ok {
		return "", false
	}
	cleaned := cleanReferenceTarget(target)
	if cleaned != module && !strings.HasPrefix(cleaned, module+"/") {
		return "", false
	}
	rest := strings.TrimPrefix(cleaned, module)
	rest = strings.TrimPrefix(rest, "/")
	return uniqueReferenceInDir(pathpkg.Join(modDir, rest), lookup.files)
}

func quotedImportStrings(line string) []string {
	var out []string
	for _, match := range importStringRe.FindAllStringSubmatch(line, -1) {
		if match[1] != "" {
			out = append(out, match[1])
		} else if match[2] != "" {
			out = append(out, match[2])
		}
	}
	return out
}

func addRawReference(out *[]rawReference, target string, line int, kind string) {
	target = strings.TrimSpace(target)
	if target == "" {
		return
	}
	*out = append(*out, rawReference{target: target, line: line, kind: kind})
}

func markdownRawReferences(lines []string) []rawReference {
	var out []rawReference
	for i, line := range lines {
		for _, match := range markdownLinkRe.FindAllStringSubmatch(line, -1) {
			addRawReference(&out, match[1], i+1, "link")
		}
		if match := markdownDefRe.FindStringSubmatch(line); match != nil {
			addRawReference(&out, match[1], i+1, "link")
		}
		for _, token := range strings.Fields(line) {
			token = strings.Trim(token, " \t`\"'*_~,;:!?")
			token = strings.TrimSuffix(token, ".")
			if token == "" || strings.ContainsAny(token, "[](){}<>") {
				continue
			}
			addRawReference(&out, token, i+1, "path")
		}
	}
	return out
}

func goRawReferences(lines []string) []rawReference {
	var out []rawReference
	inGroup := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") {
			continue
		}
		if inGroup {
			if strings.HasPrefix(trimmed, ")") {
				inGroup = false
				continue
			}
			for _, target := range quotedImportStrings(trimmed) {
				addRawReference(&out, target, i+1, "import")
			}
			continue
		}
		if !strings.HasPrefix(trimmed, "import") {
			continue
		}
		rest := strings.TrimPrefix(trimmed, "import")
		if rest != "" {
			first := rest[0]
			if first != ' ' && first != '\t' && first != '(' {
				continue
			}
		}
		rest = strings.TrimSpace(rest)
		if rest == "" {
			continue
		}
		if strings.HasPrefix(rest, "(") {
			if !strings.Contains(rest, ")") {
				inGroup = true
			}
			for _, target := range quotedImportStrings(rest) {
				addRawReference(&out, target, i+1, "import")
			}
			continue
		}
		for _, target := range quotedImportStrings(rest) {
			addRawReference(&out, target, i+1, "import")
		}
	}
	return out
}

func jsRawReferences(lines []string) []rawReference {
	var out []rawReference
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}
		for _, re := range []*regexp.Regexp{jsFromRe, jsRequireRe, jsImportRe} {
			for _, match := range re.FindAllStringSubmatch(line, -1) {
				addRawReference(&out, match[1], i+1, "import")
			}
		}
	}
	return out
}

func pythonRawReferences(lines []string) []rawReference {
	var out []rawReference
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if match := pyFromRe.FindStringSubmatch(line); match != nil {
			addRawReference(&out, match[1], i+1, "import")
		}
		if match := pyImportRe.FindStringSubmatch(line); match != nil {
			for _, item := range strings.Split(match[1], ",") {
				addRawReference(&out, strings.TrimSpace(item), i+1, "import")
			}
		}
	}
	return out
}

func cRawReferences(lines []string) []rawReference {
	var out []rawReference
	for i, line := range lines {
		if match := cIncludeRe.FindStringSubmatch(line); match != nil {
			addRawReference(&out, match[1], i+1, "import")
		}
	}
	return out
}

func htmlRawReferences(lines []string) []rawReference {
	var out []rawReference
	for i, line := range lines {
		for _, match := range htmlRefRe.FindAllStringSubmatch(line, -1) {
			addRawReference(&out, match[1], i+1, "link")
		}
	}
	return out
}

func shellRawReferences(lines []string) []rawReference {
	var out []rawReference
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if match := shellSourceRe.FindStringSubmatch(line); match != nil {
			addRawReference(&out, match[1], i+1, "path")
		}
	}
	return out
}

func extractRawReferences(name string, content []byte) []rawReference {
	lines := strings.Split(string(content), "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	switch strings.ToLower(pathpkg.Ext(name)) {
	case ".md", ".markdown":
		return markdownRawReferences(lines)
	case ".go":
		return goRawReferences(lines)
	case ".js", ".mjs", ".cjs", ".ts", ".tsx", ".jsx":
		return jsRawReferences(lines)
	case ".py":
		return pythonRawReferences(lines)
	case ".c", ".h", ".cc", ".cpp", ".hpp":
		return cRawReferences(lines)
	case ".html", ".htm":
		return htmlRawReferences(lines)
	case ".sh", ".bash", ".ps1":
		return shellRawReferences(lines)
	}
	return nil
}

func capReferenceText(text string) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) > refMaxTextRunes {
		return string(runes[:refMaxTextRunes])
	}
	return string(runes)
}

func capReferenceItems(items []refItem, limit int) ([]refItem, bool) {
	if limit <= 0 || len(items) <= limit {
		return items, false
	}
	return items[:limit], true
}

func sortReferenceItems(items []refItem) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Path != items[j].Path {
			return items[i].Path < items[j].Path
		}
		if items[i].Line != items[j].Line {
			return items[i].Line < items[j].Line
		}
		return items[i].Text < items[j].Text
	})
}

func buildReferences(files map[string][]byte, path string, line int, limits referenceLimits) referencesResponse {
	limits = normalizeReferenceLimits(limits)
	response := referencesResponse{
		Path: path, Line: line,
		Outgoing: make([]refItem, 0), Incoming: make([]refItem, 0),
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	included := make([]string, 0, len(names))
	includedSet := make(map[string]bool, len(names))
	total := 0
	truncated := false
	for _, name := range names {
		if len(included) >= limits.files {
			truncated = true
			break
		}
		content := files[name]
		if len(content) > limits.fileBytes {
			truncated = true
			continue
		}
		if total+len(content) > limits.bytes {
			truncated = true
			break
		}
		if bytes.IndexByte(content, 0) >= 0 {
			continue
		}
		included = append(included, name)
		includedSet[name] = true
		total += len(content)
	}
	if !includedSet[path] {
		if content, ok := files[path]; ok && len(content) <= limits.fileBytes && bytes.IndexByte(content, 0) < 0 {
			included = append(included, path)
			includedSet[path] = true
		}
	}

	lookup := newReferenceLookup(files)
	edges := make([]referenceEdge, 0)
	seen := make(map[string]bool)
	for _, name := range included {
		lines := strings.Split(string(files[name]), "\n")
		for _, raw := range extractRawReferences(name, files[name]) {
			target, ok := "", false
			sourceExt := strings.ToLower(pathpkg.Ext(name))
			if sourceExt == ".py" && raw.kind == "import" {
				target, ok = resolveReference(name, pythonReferenceTarget(raw.target, name), lookup)
			} else if sourceExt == ".go" && raw.kind == "import" {
				target, ok = resolveGoReference(name, raw.target, lookup)
			} else {
				target, ok = resolveReference(name, raw.target, lookup)
			}
			if !ok {
				continue
			}
			key := name + "\x00" + target + "\x00" + strconv.Itoa(raw.line)
			if seen[key] {
				continue
			}
			seen[key] = true
			text := ""
			if raw.line > 0 && raw.line <= len(lines) {
				text = capReferenceText(lines[raw.line-1])
			}
			edges = append(edges, referenceEdge{
				source: name, target: target, line: raw.line, text: text, kind: raw.kind,
			})
		}
	}

	for _, edge := range edges {
		if edge.source == path {
			response.Outgoing = append(response.Outgoing, refItem{
				Path: edge.target, Line: edge.line, Text: edge.text, Kind: edge.kind,
			})
		}
		if edge.target == path {
			response.Incoming = append(response.Incoming, refItem{
				Path: edge.source, Line: edge.line, Text: edge.text, Kind: edge.kind,
			})
		}
	}
	sortReferenceItems(response.Outgoing)
	sortReferenceItems(response.Incoming)
	var outTruncated, inTruncated bool
	response.Outgoing, outTruncated = capReferenceItems(response.Outgoing, limits.refs)
	response.Incoming, inTruncated = capReferenceItems(response.Incoming, limits.refs)
	response.Truncated = truncated || outTruncated || inTruncated
	return response
}

func (s *Server) loadReferenceFiles(limits referenceLimits) (map[string][]byte, bool, error) {
	limits = normalizeReferenceLimits(limits)
	names, err := s.k.World().List()
	if err != nil {
		return nil, false, err
	}
	root := s.k.World().Root()
	files := make(map[string][]byte)
	truncated := false
	total := 0
	for _, name := range names {
		if !referenceTextFile(name) {
			continue
		}
		if len(files) >= limits.files {
			truncated = true
			break
		}
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			continue
		}
		if info.Size() > int64(limits.fileBytes) {
			truncated = true
			continue
		}
		if total+int(info.Size()) > limits.bytes {
			truncated = true
			break
		}
		content, err := s.k.World().ReadBytes(name)
		if err != nil {
			continue
		}
		if len(content) > limits.fileBytes {
			truncated = true
			continue
		}
		if bytes.IndexByte(content, 0) >= 0 {
			continue
		}
		if total+len(content) > limits.bytes {
			truncated = true
			break
		}
		files[name] = content
		total += len(content)
	}
	return files, truncated, nil
}

func (s *Server) handleReferences(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	path := strings.TrimSpace(query.Get("path"))
	if path == "" {
		writeError(w, http.StatusBadRequest, "bad path")
		return
	}
	line := 0
	if raw := query.Get("line"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "bad line")
			return
		}
		line = parsed
	}
	if _, err := s.k.World().ReadBytes(path); err != nil {
		writeWorldError(w, err)
		return
	}
	limits := defaultReferenceLimits()
	files, truncated, err := s.loadReferenceFiles(limits)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "references unavailable")
		return
	}
	response := buildReferences(files, path, line, limits)
	response.Truncated = response.Truncated || truncated
	writeJSON(w, http.StatusOK, response)
}
