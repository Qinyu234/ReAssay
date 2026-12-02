package cas

import (
	"strings"
)

// entries_json canonical form constants.
const (
	// jsonEntryCapacityBytes is the per-entry capacity heuristic for the
	// encoder's output buffer: quoted name + fixed fields + 64-hex digest.
	jsonEntryCapacityBytes = 160
	// jsonObjectOverheadBytes accounts for the braces and separators.
	jsonObjectOverheadBytes = 2
)

// EntriesJSON emits the canonical file_trees.entries_json document.
//
// Canonical form (pinned here because schema_and_contracts.md §1.2 requires it
// but does not spell it out):
//
//   - one JSON object, no whitespace, keys in Git tree-entry order (directory
//     sort keys carry the injected '/'),
//   - each value is exactly
//     {"type":"file","sha256":"<64 lowercase hex>","exec":<true|false>} or
//     {"type":"dir","tree_sha256":"<64 lowercase hex>"},
//   - field order inside each value is fixed as written above,
//   - strings are escaped minimally: no HTML escaping and no \u form for
//     printable ASCII, so a name round-trips byte-for-byte.
//
// encoding/json cannot produce this document (it sorts map keys and escapes
// <, >, & by default), which is why the encoder is hand-written. Because the
// encoder is the only writer, its output is by definition the canonical form.
func (t Tree) EntriesJSON() ([]byte, error) {
	buf := make([]byte, 0, jsonObjectOverheadBytes+len(t.Entries)*jsonEntryCapacityBytes)
	buf = append(buf, '{')
	for i, e := range t.Entries {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = appendJSONString(buf, e.Name)
		buf = append(buf, ':')
		buf = appendEntryValue(buf, e)
	}
	buf = append(buf, '}')
	return buf, nil
}

// appendEntryValue writes one entry's JSON value.
func appendEntryValue(buf []byte, e Entry) []byte {
	if e.Kind == KindDir {
		buf = append(buf, `{"type":"dir","tree_sha256":"`...)
		buf = append(buf, e.Hash.String()...)
		return append(buf, `"}`...)
	}
	buf = append(buf, `{"type":"file","sha256":"`...)
	buf = append(buf, e.Hash.String()...)
	if e.Exec {
		return append(buf, `","exec":true}`...)
	}
	return append(buf, `","exec":false}`...)
}

// appendJSONString writes a minimally-escaped JSON string literal.
func appendJSONString(buf []byte, s string) []byte {
	buf = append(buf, '"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			buf = append(buf, '\\', '"')
		case '\\':
			buf = append(buf, '\\', '\\')
		case '\b':
			buf = append(buf, '\\', 'b')
		case '\f':
			buf = append(buf, '\\', 'f')
		case '\n':
			buf = append(buf, '\\', 'n')
		case '\r':
			buf = append(buf, '\\', 'r')
		case '\t':
			buf = append(buf, '\\', 't')
		default:
			if c < utf8RuneSelf {
				const hexDigits = "0123456789abcdef"
				buf = append(buf, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xF])
				continue
			}
			buf = append(buf, c)
		}
	}
	return append(buf, '"')
}

// ParseEntriesJSON decodes file_trees.entries_json and REQUIRES canonical
// bytes.
//
// The check is "re-encode and compare byte-for-byte". That is deliberately the
// whole validation: it cannot forget a rule, and it cannot drift from the
// encoder. It rejects unsorted keys, whitespace, wrong field order, wrong mode
// spelling, duplicate keys, non-minimal escapes and any other second encoding
// of the same tree.
func ParseEntriesJSON(b []byte) (Tree, error) {
	entries, err := scanEntriesJSON(b)
	if err != nil {
		return Tree{}, err
	}
	tree := Tree{Entries: entries}
	canonical, err := tree.EntriesJSON()
	if err != nil {
		return Tree{}, err
	}
	if string(canonical) != string(b) {
		return Tree{}, canonicalErr("entries_json is not in canonical form")
	}
	return tree, nil
}

// jsonCursor is a minimal strict JSON walker for the fixed entries_json
// schema.
type jsonCursor struct {
	b   []byte
	pos int
}

// scanEntriesJSON parses the object shape, leaving order and byte-exactness to
// the caller's re-encode comparison except where an early rejection yields a
// better message.
func scanEntriesJSON(b []byte) ([]Entry, error) {
	p := &jsonCursor{b: b}
	p.skipSpace()
	if !p.consume('{') {
		return nil, canonicalErr("entries_json must be an object")
	}
	p.skipSpace()
	if p.consume('}') {
		return p.finishEmpty()
	}

	var (
		entries []Entry
		seen    = make(map[string]struct{})
		prevKey string
	)
	for {
		p.skipSpace()
		name, err := p.string()
		if err != nil {
			return nil, err
		}
		if err := validateName(name); err != nil {
			return nil, err
		}
		if _, dup := seen[name]; dup {
			return nil, canonicalErr("duplicate key %q", name)
		}
		seen[name] = struct{}{}

		p.skipSpace()
		if !p.consume(':') {
			return nil, canonicalErr("missing ':' after key %q", name)
		}
		p.skipSpace()
		e, err := p.entryValue(name)
		if err != nil {
			return nil, err
		}

		key := e.SortKey()
		if prevKey != "" && key < prevKey {
			return nil, canonicalErr("entries_json keys out of canonical order: %q after %q", key, prevKey)
		}
		prevKey = key
		entries = append(entries, e)

		p.skipSpace()
		if p.consume(',') {
			continue
		}
		if p.consume('}') {
			break
		}
		return nil, canonicalErr("expected ',' or '}' at offset %d", p.pos)
	}
	p.skipSpace()
	if p.pos != len(p.b) {
		return nil, canonicalErr("trailing bytes after entries_json object")
	}
	return entries, nil
}

// finishEmpty validates that an empty object consumes the whole buffer.
func (p *jsonCursor) finishEmpty() ([]Entry, error) {
	p.skipSpace()
	if p.pos != len(p.b) {
		return nil, canonicalErr("trailing bytes after entries_json object")
	}
	return nil, nil
}

func (p *jsonCursor) consume(c byte) bool {
	if p.pos < len(p.b) && p.b[p.pos] == c {
		p.pos++
		return true
	}
	return false
}

func (p *jsonCursor) skipSpace() {
	for p.pos < len(p.b) {
		switch p.b[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

// string parses a JSON string literal. Escapes beyond the minimal set are
// rejected, which also means a name encoded as "\u0061" cannot smuggle in a
// second valid encoding.
func (p *jsonCursor) string() (string, error) {
	if !p.consume('"') {
		return "", canonicalErr("expected string at offset %d", p.pos)
	}
	var sb strings.Builder
	for p.pos < len(p.b) {
		c := p.b[p.pos]
		switch {
		case c == '"':
			p.pos++
			return sb.String(), nil
		case c == '\\':
			if err := p.escape(&sb); err != nil {
				return "", err
			}
		case c < utf8RuneSelf:
			// Raw control bytes are not canonical: the encoder writes \u00XX.
			return "", canonicalErr("raw control byte 0x%02x in string", c)
		default:
			sb.WriteByte(c)
			p.pos++
		}
	}
	return "", canonicalErr("unterminated string")
}

// escape decodes one backslash escape into sb.
func (p *jsonCursor) escape(sb *strings.Builder) error {
	p.pos++ // backslash
	if p.pos >= len(p.b) {
		return canonicalErr("truncated escape")
	}
	switch p.b[p.pos] {
	case '"', '\\':
		sb.WriteByte(p.b[p.pos])
	case 'b':
		sb.WriteByte('\b')
	case 'f':
		sb.WriteByte('\f')
	case 'n':
		sb.WriteByte('\n')
	case 'r':
		sb.WriteByte('\r')
	case 't':
		sb.WriteByte('\t')
	case 'u':
		return p.unicodeEscape(sb)
	default:
		return canonicalErr("invalid escape \\%c", p.b[p.pos])
	}
	p.pos++
	return nil
}

// unicodeEscape accepts only the minimal \u00XX form the encoder emits, and
// only for control characters.
func (p *jsonCursor) unicodeEscape(sb *strings.Builder) error {
	if p.pos+4 >= len(p.b) {
		return canonicalErr("truncated \\u escape")
	}
	hexStr := string(p.b[p.pos+1 : p.pos+5])
	cp, err := parseHex4(hexStr)
	if err != nil {
		return err
	}
	if cp >= utf8RuneSelf {
		return canonicalErr("non-minimal \\u escape %q", hexStr)
	}
	sb.WriteByte(byte(cp))
	p.pos += 5 // 'u' plus four digits
	return nil
}

// parseHex4 decodes exactly four lowercase hex digits.
func parseHex4(s string) (int, error) {
	const hexDigits = 4
	if len(s) != hexDigits {
		return 0, canonicalErr("\\u escape must have %d hex digits, got %q", hexDigits, s)
	}
	var v int
	for i := 0; i < hexDigits; i++ {
		c := s[i]
		var d int
		switch {
		case c >= '0' && c <= '9':
			d = int(c - '0')
		case c >= 'a' && c <= 'f':
			d = int(c-'a') + 10
		default:
			return 0, canonicalErr("\\u escape has non-lowercase-hex digit %q", c)
		}
		v = v<<4 | d
	}
	return v, nil
}

// entryValue parses {"type":...,...} for one entry.
func (p *jsonCursor) entryValue(name string) (Entry, error) {
	if !p.consume('{') {
		return Entry{}, canonicalErr("entry %q must be an object", name)
	}
	var f entryFields
	for {
		p.skipSpace()
		key, err := p.string()
		if err != nil {
			return Entry{}, err
		}
		p.skipSpace()
		if !p.consume(':') {
			return Entry{}, canonicalErr("missing ':' after %q in entry %q", key, name)
		}
		p.skipSpace()
		if err := f.set(key, p); err != nil {
			return Entry{}, err
		}
		p.skipSpace()
		if p.consume(',') {
			continue
		}
		if p.consume('}') {
			break
		}
		return Entry{}, canonicalErr("expected ',' or '}' in entry %q", name)
	}
	return f.resolve(name)
}

// entryFields accumulates one entry's decoded fields.
//
// The type/hash-name pairing is checked after the loop rather than inline:
// JSON field order carries no meaning, and a mid-loop check would make the
// verdict depend on whether "type" happened to come first.
type entryFields struct {
	kindStr  string
	hashStr  string
	hashKey  string
	execVal  bool
	haveType bool
	haveExec bool
}

func (f *entryFields) set(key string, p *jsonCursor) error {
	switch key {
	case "type":
		v, err := p.string()
		if err != nil {
			return err
		}
		f.kindStr, f.haveType = v, true
	case "sha256", "tree_sha256":
		v, err := p.string()
		if err != nil {
			return err
		}
		f.hashStr, f.hashKey = v, key
	case "exec":
		v, err := p.boolean()
		if err != nil {
			return err
		}
		f.execVal, f.haveExec = v, true
	default:
		return canonicalErr("unknown field %q", key)
	}
	return nil
}

func (f *entryFields) resolve(name string) (Entry, error) {
	switch {
	case !f.haveType:
		return Entry{}, canonicalErr("entry %q is missing type", name)
	case f.hashKey == "":
		return Entry{}, canonicalErr("entry %q is missing a hash field", name)
	case f.kindStr == "dir" && f.hashKey != "tree_sha256":
		return Entry{}, canonicalErr("dir entry %q must use tree_sha256", name)
	case f.kindStr == "file" && f.hashKey != "sha256":
		return Entry{}, canonicalErr("file entry %q must use sha256", name)
	}

	hash, err := ParseHash(f.hashStr)
	if err != nil {
		return Entry{}, err
	}
	if hash.IsZero() {
		return Entry{}, invalidErr("entry %q has the null hash", name)
	}
	switch f.kindStr {
	case "dir":
		if f.haveExec {
			return Entry{}, canonicalErr("dir entry %q carries an exec bit", name)
		}
		return Entry{Name: name, Kind: KindDir, Hash: hash}, nil
	case "file":
		if !f.haveExec {
			return Entry{}, canonicalErr("file entry %q is missing exec", name)
		}
		return Entry{Name: name, Kind: KindFile, Exec: f.execVal, Hash: hash}, nil
	}
	return Entry{}, canonicalErr("unknown entry type %q for %q", f.kindStr, name)
}

func (p *jsonCursor) boolean() (bool, error) {
	switch {
	case strings.HasPrefix(string(p.b[p.pos:]), "true"):
		p.pos += len("true")
		return true, nil
	case strings.HasPrefix(string(p.b[p.pos:]), "false"):
		p.pos += len("false")
		return false, nil
	}
	return false, canonicalErr("expected boolean at offset %d", p.pos)
}
