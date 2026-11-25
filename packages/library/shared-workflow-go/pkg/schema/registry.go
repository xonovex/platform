// Package schema is the schema dialect of the Workflow contract: a small
// subset of JSON Schema with its own reference forms, the x-concept keyword
// that checks a concept ID against the files of a bundle, and the
// datetime-offset format. Schema files arrive as values in tiers; the package
// does no I/O.
package schema

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

// Source is one *.schema.json file as a value. Tier 0 holds the schema
// directories a caller adds and tier 1 the defaults; tier 0 wins on a shared
// schema name, so a schema can be tried out before it ships.
type Source struct {
	File string
	Text string
	Tier int
}

// Registry holds the loaded schema files by path and by declared name, and the
// findings of loading them. A file with a finding, or one that references such
// a file, is not applied.
type Registry struct {
	files    map[string]*file
	byName   map[string]*file
	broken   map[string]bool
	findings []findings.Finding
}

type file struct {
	path     string
	document any
	lines    map[string]int
	name     string
	named    bool
	refs     []string
	tier     int
}

var (
	keywords = map[string]bool{
		"type": true, "required": true, "properties": true, "items": true, "enum": true, "pattern": true,
		"minLength": true, "minItems": true, "uniqueItems": true, "oneOf": true, "allOf": true, "$ref": true,
		"const": true, "format": true, "x-concept": true, "additionalProperties": true,
	}
	annotations = map[string]bool{
		"$schema": true, "$id": true, "$comment": true, "$defs": true, "title": true, "description": true,
		"examples": true, "default": true,
	}
	typeNames     = []string{"string", "integer", "number", "boolean", "array", "object", "null"}
	refPattern    = regexp.MustCompile(`^(?P<target>[A-Za-z0-9][A-Za-z0-9._/-]*)?#/\$defs/(?P<name>[^/~]+)$`)
	conceptPrefix = regexp.MustCompile(`^(?:[a-z0-9][a-z0-9-]*/)+$`)
)

// Findings returns the problems of the schema files.
func (r Registry) Findings() []findings.Finding { return r.findings }

// declaredName returns the schema name a type schema validates: its $id, or
// the const of its schema property.
func declaredName(document any) (string, bool) {
	object, ok := document.(*ecma.Object)
	if !ok {
		return "", false
	}
	if id, ok := object.Values["$id"].(string); ok {
		return id, true
	}
	properties, _ := object.Values["properties"].(*ecma.Object)
	if properties == nil {
		return "", false
	}
	property, _ := properties.Values["schema"].(*ecma.Object)
	if property == nil {
		return "", false
	}
	name, ok := property.Values["const"].(string)
	return name, ok
}

// Build loads the schema files and checks that each uses only the supported
// vocabulary and that every reference resolves.
func Build(sources []Source) Registry {
	ordered := append([]Source(nil), sources...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Tier < ordered[j].Tier })
	r := Registry{files: map[string]*file{}, byName: map[string]*file{}, broken: map[string]bool{}}
	var order []*file
	nodeFindings := map[string][]findings.Finding{}
	for _, source := range ordered {
		if r.files[source.File] != nil || r.broken[source.File] {
			continue
		}
		document, line, err := parseJSON(source.Text)
		if err != nil {
			r.findings = append(r.findings, report.Error(report.SchemaFile, source.File, line, "invalid JSON: "+err.Error()))
			r.broken[source.File] = true
			continue
		}
		f := &file{path: source.File, document: document, lines: jsonLines(source.Text), tier: source.Tier}
		f.name, f.named = declaredName(document)
		var found []findings.Finding
		checkNode(f, document, "", &found)
		r.files[f.path] = f
		order = append(order, f)
		nodeFindings[f.path] = found
	}
	type tierName struct {
		tier int
		name string
	}
	declared := map[tierName]*file{}
	for _, f := range order {
		if !f.named {
			continue
		}
		key := tierName{f.tier, f.name}
		if twin := declared[key]; twin != nil {
			at := "/properties/schema/const"
			if _, ok := f.lines["/$id"]; ok {
				at = "/$id"
			}
			r.findings = append(r.findings, report.Error(report.SchemaFile, f.path, lineOf(f, at), "schema "+f.name+" is also declared by "+twin.path))
			continue
		}
		declared[key] = f
		if r.byName[f.name] == nil {
			r.byName[f.name] = f
		}
	}
	for _, f := range order {
		found := nodeFindings[f.path]
		for _, at := range f.refs {
			ref := ecma.String(valueAt(f.document, at))
			if _, _, ok := r.resolve(f, ref); !ok {
				found = append(found, report.Error(report.SchemaFile, f.path, lineOf(f, at), "$ref target "+ref+" does not exist"))
			}
		}
		if len(found) > 0 {
			r.broken[f.path] = true
		}
		r.findings = append(r.findings, found...)
	}
	return r
}

func lineOf(f *file, at string) int {
	if line, ok := f.lines[at]; ok {
		return line
	}
	return 1
}

func valueAt(document any, at string) any {
	node := document
	for _, segment := range strings.Split(at, "/")[1:] {
		key := strings.ReplaceAll(strings.ReplaceAll(segment, "~1", "/"), "~0", "~")
		switch v := node.(type) {
		case *ecma.Object:
			node = v.Values[key]
		case []any:
			index, err := strconv.Atoi(key)
			if err != nil || index < 0 || index >= len(v) {
				return nil
			}
			node = v[index]
		default:
			return nil
		}
	}
	return node
}

// resolve finds a reference in the same file, then in a sibling file by name,
// then in any schema by its declared name. That order lets a schema in another
// skill extend the shared definitions without a copy of them.
func (r Registry) resolve(from *file, ref string) (*file, any, bool) {
	m := refPattern.FindStringSubmatch(ref)
	if m == nil {
		return nil, nil, false
	}
	target, name := m[1], m[2]
	resolved := from
	if target != "" {
		resolved = nil
		if !strings.Contains(target, "/") && strings.HasSuffix(target, ".schema.json") {
			resolved = r.files[sibling(from.path, target)]
		}
		if resolved == nil {
			resolved = r.byName[target]
		}
	}
	if resolved == nil {
		return nil, nil, false
	}
	root, _ := resolved.document.(*ecma.Object)
	if root == nil {
		return nil, nil, false
	}
	defs, _ := root.Values["$defs"].(*ecma.Object)
	if defs == nil {
		return nil, nil, false
	}
	node, ok := defs.Values[name]
	if !ok {
		return nil, nil, false
	}
	return resolved, node, true
}

// sibling joins a file name to the directory of a path as posixpath.join of
// the directory and the name does.
func sibling(path, name string) string {
	slash := strings.LastIndexByte(path, '/')
	switch {
	case slash < 0:
		return name
	case slash == 0:
		return "/" + name
	}
	return path[:slash] + "/" + name
}

// usable reports whether a schema and every file it references loaded without
// a finding.
func (r Registry) usable(f *file, seen map[string]bool) bool {
	if r.broken[f.path] {
		return false
	}
	if seen[f.path] {
		return true
	}
	seen[f.path] = true
	for _, at := range f.refs {
		target, _, ok := r.resolve(f, ecma.String(valueAt(f.document, at)))
		if !ok || !r.usable(target, seen) {
			return false
		}
	}
	return true
}

func checkNode(f *file, node any, at string, found *[]findings.Finding) {
	fail := func(where, message string) {
		*found = append(*found, report.Error(report.SchemaFile, f.path, lineOf(f, where), message))
	}
	object, ok := node.(*ecma.Object)
	if !ok {
		fail(at, "a schema must be a JSON object")
		return
	}
	subschemas := func(value any, where string) {
		items, ok := value.([]any)
		if !ok || len(items) == 0 {
			fail(where, "must be a non-empty array of schemas")
			return
		}
		for i, item := range items {
			checkNode(f, item, pointer.Index(where, i), found)
		}
	}
	schemaMap := func(value any, where string) {
		members, ok := value.(*ecma.Object)
		if !ok {
			fail(where, "must be an object of schemas")
			return
		}
		for _, key := range members.Keys() {
			checkNode(f, members.Values[key], pointer.Key(where, key), found)
		}
	}
	for _, key := range object.Keys() {
		value := object.Values[key]
		where := pointer.Key(at, key)
		if !keywords[key] && !annotations[key] {
			fail(where, `unsupported schema keyword "`+key+`"`)
			continue
		}
		switch key {
		case "type":
			if !validTypes(value) {
				fail(where, "type must name "+strings.Join(typeNames, ", "))
			}
		case "required":
			if !allStrings(value) {
				fail(where, "required must be an array of key names")
			}
		case "properties", "$defs":
			schemaMap(value, where)
		case "items":
			checkNode(f, value, where, found)
		case "oneOf", "allOf":
			subschemas(value, where)
		case "enum":
			if items, ok := value.([]any); !ok || len(items) == 0 {
				fail(where, "enum must be a non-empty array")
			}
		case "pattern":
			if _, err := ecma.Pattern(ecma.String(value)); err != nil {
				fail(where, "pattern is not a valid regular expression: "+ecma.String(value))
			} else if _, ok := value.(string); !ok {
				fail(where, "pattern must be a string")
			}
		case "minLength", "minItems":
			if n, ok := value.(float64); !ok || !ecma.IsInteger(n) || n < 0 {
				fail(where, key+" must be a non-negative integer")
			}
		case "uniqueItems", "additionalProperties":
			if _, ok := value.(bool); !ok {
				fail(where, key+" must be true or false")
			}
		case "format":
			if value != "datetime-offset" {
				fail(where, `format supports only "datetime-offset"`)
			}
		case "x-concept":
			if text, ok := value.(string); !ok || (text != "" && !conceptPrefix.MatchString(text)) {
				fail(where, `x-concept is "" or a directory prefix ending in /, such as "decisions/"`)
			}
		case "$ref":
			if text, ok := value.(string); !ok || !refPattern.MatchString(text) {
				fail(where, "$ref must be #/$defs/<name>, <file>.schema.json#/$defs/<name> or <schema-id>#/$defs/<name>")
			} else {
				f.refs = append(f.refs, where)
			}
		case "$id":
			if _, ok := value.(string); !ok {
				fail(where, "$id must be a string")
			}
		}
	}
}

func validTypes(value any) bool {
	types, isList := value.([]any)
	if !isList {
		types = []any{value}
	}
	if len(types) == 0 {
		return false
	}
	for _, t := range types {
		name, ok := t.(string)
		if !ok || !contains(typeNames, name) {
			return false
		}
	}
	return true
}

func allStrings(value any) bool {
	items, ok := value.([]any)
	if !ok {
		return false
	}
	for _, item := range items {
		if _, ok := item.(string); !ok {
			return false
		}
	}
	return true
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
