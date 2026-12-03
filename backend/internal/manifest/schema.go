package manifest

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const maxSchemaDepth = 12

type generator struct {
	doc  string
	defs map[string]string
}

func Generate(doc []byte) (Document, error) {
	defs := extractTypeDefs(string(doc))
	for name, def := range builtinDefs {
		if _, ok := defs[name]; !ok {
			defs[name] = def
		}
	}
	return (&generator{doc: string(doc), defs: defs}).generate()
}

func (g *generator) generate() (Document, error) {
	sections := parseSections(g.doc)
	out := Document{JSONRPC: "2.0", Source: Source}
	seen := map[string]string{}
	for _, sec := range sections {
		for _, st := range sec.statements {
			if prev, dup := seen[st.method]; dup {
				return Document{}, fmt.Errorf("method %q declared twice (§%s and §%s): %w", st.method, prev, sec.num, ErrContract)
			}
			seen[st.method] = sec.num
			tool, err := g.tool(st, sec)
			if err != nil {
				return Document{}, fmt.Errorf("§%s %s: %w", sec.num, st.method, err)
			}
			out.Tools = append(out.Tools, tool)
		}
	}
	if len(out.Tools) == 0 {
		return Document{}, fmt.Errorf("no methods found in %s: %w", Source, ErrContract)
	}
	return out, nil
}

func (g *generator) tool(st statement, sec section) (Tool, error) {
	props, required, err := g.params(st.params)
	if err != nil {
		return Tool{}, err
	}
	schema := map[string]any{
		"type":                 jsonSchemaObject,
		"properties":           props,
		"additionalProperties": false,
	}
	if st.params == "" && len(props) == 0 {

		schema["additionalProperties"] = true
		schema[schemaUnresolved] = "prose-declared: parameters are not machine-readable"
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	tool := Tool{
		Name:        st.method,
		Description: fmt.Sprintf("%s — §%s %s (contract: %s).", st.method, sec.num, sec.title, Source),
		Section:     sec.num + " " + sec.title,
		Plane:       planeFor(props),
		InputSchema: schema,
		Errors:      sec.errors,
	}
	if strings.TrimSpace(st.returns) != "" {
		tool.OutputSchema = g.typeSchema(st.returns, 0)
	}
	return tool, nil
}

func (g *generator) params(literal string) (map[string]any, []string, error) {
	literal = strings.TrimSpace(literal)
	if strings.HasPrefix(literal, "{") {
		inner, ok := unwrapBraces(literal)
		if !ok {
			return nil, nil, fmt.Errorf("unbalanced parameter object %s: %w", quote(literal), ErrContract)
		}
		literal = inner
	}
	fields := splitFields(literal)
	props := make(map[string]any, len(fields))
	var required []string
	for _, f := range fields {
		name, optional, typ, err := splitField(f)
		if err != nil {
			return nil, nil, fmt.Errorf("%w: %w", ErrContract, err)
		}
		if typ == "" {

			return nil, nil, fmt.Errorf("parameter %s has no type: %w", quote(name), ErrContract)
		}
		props[name] = g.typeSchema(typ, 0)
		if !optional {
			required = append(required, name)
		}
	}
	sort.Strings(required)
	return props, required, nil
}

func (g *generator) typeSchema(expr string, depth int) map[string]any {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return map[string]any{}
	}
	if depth > maxSchemaDepth {
		return map[string]any{schemaUnresolved: "nesting too deep: " + expr}
	}
	if parts := splitTopLevel(expr, '|'); len(parts) > 1 {
		return g.union(parts, depth)
	}
	if inner, ok := genericArg(expr, "Array"); ok {
		return arraySchema(g.typeSchema(inner, depth+1))
	}
	if inner, ok := arraySuffix(expr); ok {
		return arraySchema(g.typeSchema(inner, depth+1))
	}
	if strings.HasPrefix(expr, "{") && strings.HasSuffix(expr, "}") {
		if inner, ok := unwrapBraces(expr); ok {
			return g.object(inner, depth)
		}
	}
	if s, ok := unquote(expr); ok {
		return map[string]any{"type": jsonSchemaString, "enum": []any{s}}
	}
	if n, err := strconv.ParseInt(expr, 10, 64); err == nil {
		return map[string]any{"type": jsonSchemaInteger, "enum": []any{n}}
	}
	if prim, ok := primitiveSchema(expr); ok {
		return prim
	}
	if identRe.MatchString(expr) {
		if def, ok := g.defs[expr]; ok {
			return g.typeSchema(def, depth+1)
		}
		if def, ok := builtinDefs[expr]; ok {
			return g.typeSchema(def, depth+1)
		}

		return map[string]any{schemaUnresolved: expr}
	}
	return map[string]any{schemaUnresolved: expr}
}

func (g *generator) union(parts []string, depth int) map[string]any {
	strs := make([]any, 0, len(parts))
	ints := make([]any, 0, len(parts))
	allStrings, allInts := true, true
	schemas := make([]any, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if s, ok := unquote(p); ok {
			strs = append(strs, s)
		} else {
			allStrings = false
		}
		if n, err := strconv.ParseInt(p, 10, 64); err == nil {
			ints = append(ints, n)
		} else {
			allInts = false
		}
		schemas = append(schemas, g.typeSchema(p, depth+1))
	}
	switch {
	case allStrings:
		return map[string]any{"type": jsonSchemaString, "enum": strs}
	case allInts:
		return map[string]any{"type": jsonSchemaInteger, "enum": ints}
	default:

		return map[string]any{"anyOf": schemas}
	}
}

func (g *generator) object(body string, depth int) map[string]any {
	props := map[string]any{}
	var required, shorthand []string
	for _, f := range splitFields(body) {
		name, optional, typ, err := splitField(f)
		if err != nil {
			continue
		}
		if typ == "" {

			props[name] = map[string]any{schemaDDLColumn: name}
			shorthand = append(shorthand, name)
		} else {
			props[name] = g.typeSchema(typ, depth+1)
		}
		if !optional {
			required = append(required, name)
		}
	}
	out := map[string]any{
		"type":                 jsonSchemaObject,
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		sort.Strings(required)
		out["required"] = required
	}
	if len(shorthand) > 0 {
		sort.Strings(shorthand)
		out["x-ddl-column-shorthand"] = shorthand
	}
	return out
}

func planeFor(props map[string]any) string {
	if _, ok := props[ParamPrincipalToken]; ok {
		return PlaneAgent
	}
	return PlaneHuman
}

func primitiveSchema(expr string) (map[string]any, bool) {
	switch expr {
	case "string":
		return map[string]any{"type": jsonSchemaString}, true
	case "number":
		return map[string]any{"type": "number"}, true
	case "boolean":
		return map[string]any{"type": "boolean"}, true
	case "unknown", "any":
		return map[string]any{"type": []any{"object", "array", "string", "number", "boolean", "null"}}, true
	case "null":
		return map[string]any{"type": "null"}, true
	}
	return nil, false
}

func arraySchema(items map[string]any) map[string]any {
	return map[string]any{"type": "array", "items": items}
}

func Marshal(doc Document) ([]byte, error) {
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("marshal manifest: %w", err)
	}
	return []byte(buf.String()), nil
}
