package schema

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/timestamp"
)

// Status tells whether a schema could be applied to a document.
type Status int

const (
	// Applied is a schema that was found and checked the document.
	Applied Status = iota
	// Missing is a schema name that no loaded file declares.
	Missing
	// Unusable is a schema that has, or references, a file with a finding.
	Unusable
)

// maxDepth bounds the references followed without descending into the value,
// so a reference loop ends with an issue.
const maxDepth = 32

// Issue is one way a value breaks a schema. Path holds object keys as strings
// and array indexes as ints.
type Issue struct {
	Path    []any
	Message string
}

// Text renders an issue as path: message, with the path in the form
// criteria[0].id.
func (i Issue) Text() string {
	if len(i.Path) == 0 {
		return i.Message
	}
	return pathText(i.Path) + ": " + i.Message
}

// Pointer returns the JSON Pointer of the offending value.
func (i Issue) Pointer() string {
	var b strings.Builder
	for _, segment := range i.Path {
		if index, ok := segment.(int); ok {
			b.WriteString(pointer.Index("", index))
		} else {
			b.WriteString(pointer.Key("", segment.(string)))
		}
	}
	return b.String()
}

func pathText(path []any) string {
	var b strings.Builder
	for i, segment := range path {
		switch s := segment.(type) {
		case int:
			b.WriteString("[" + strconv.Itoa(s) + "]")
		case string:
			if i > 0 {
				b.WriteByte('.')
			}
			b.WriteString(s)
		}
	}
	return b.String()
}

// context is what a check needs beyond the schema: the registry for references
// and the concept IDs of the bundle for x-concept.
type context struct {
	registry Registry
	concepts map[string]bool
}

// Validate checks a value against the schema with the given name. concepts
// holds the concept IDs of the bundle the value belongs to.
func (r Registry) Validate(name string, value any, concepts map[string]bool) (Status, []Issue) {
	f := r.byName[name]
	if f == nil {
		return Missing, nil
	}
	if !r.usable(f, map[string]bool{}) {
		return Unusable, nil
	}
	return Applied, check(value, f.document, f, context{r, concepts}, nil, 0)
}

func extend(path []any, segment any) []any {
	out := make([]any, len(path), len(path)+1)
	copy(out, path)
	return append(out, segment)
}

func typeName(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case []any:
		return "array"
	case float64:
		if ecma.IsInteger(v) {
			return "integer"
		}
		return "number"
	case map[string]any, *ecma.Object:
		return "object"
	}
	return "string"
}

func hasType(value any, kind string) bool {
	switch kind {
	case "integer":
		return ecma.IsInteger(value)
	case "number":
		_, ok := value.(float64)
		return ok
	}
	return typeName(value) == kind
}

// members returns the keys and values of either object form.
func members(value any) ([]string, map[string]any, bool) {
	switch v := value.(type) {
	case map[string]any:
		return ecma.Keys(v), v, true
	case *ecma.Object:
		return v.Keys(), v.Values, true
	}
	return nil, nil, false
}

func deepEqual(a, b any) bool {
	if x, ok := a.([]any); ok {
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !deepEqual(x[i], y[i]) {
				return false
			}
		}
		return true
	}
	if xKeys, x, ok := members(a); ok {
		_, y, ok := members(b)
		if !ok || len(x) != len(y) {
			return false
		}
		for _, key := range xKeys {
			other, present := y[key]
			if !present || !deepEqual(x[key], other) {
				return false
			}
		}
		return true
	}
	switch x := a.(type) {
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case float64:
		y, ok := b.(float64)
		return ok && x == y
	case string:
		y, ok := b.(string)
		return ok && x == y
	case nil:
		return b == nil
	}
	return false
}

func conceptProblem(concept, prefix string, ctx context) string {
	switch {
	case strings.HasSuffix(concept, ".md"):
		return "is a file name, a concept ID has no .md: " + concept
	case strings.HasPrefix(concept, "/") || hasEmptySegment(concept):
		return "is not a concept ID, a bundle path without a leading / or .md: " + concept
	case !strings.HasPrefix(concept, prefix):
		return "must be a concept in " + prefix + ": " + concept
	case !ctx.concepts[concept]:
		return "does not resolve to a file in the bundle: " + concept
	}
	return ""
}

func hasEmptySegment(concept string) bool {
	for _, segment := range strings.Split(concept, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return true
		}
	}
	return false
}

// check follows check_value of the reference validator, in the same order, so
// the first issue of each oneOf shape is the same.
func check(value, node any, f *file, ctx context, path []any, depth int) []Issue {
	object, ok := node.(*ecma.Object)
	if !ok {
		return nil
	}
	var issues []Issue
	issue := func(message string) { issues = append(issues, Issue{Path: path, Message: message}) }
	keyword := object.Values
	if ref, ok := keyword["$ref"].(string); ok {
		target, resolved, found := ctx.registry.resolve(f, ref)
		switch {
		case depth > maxDepth:
			issue("schema references " + ref + " in a loop")
		case found:
			issues = append(issues, check(value, resolved, target, ctx, path, depth+1)...)
		}
	}
	if declared, ok := keyword["type"]; ok {
		types, isList := declared.([]any)
		if !isList {
			types = []any{declared}
		}
		names := make([]string, len(types))
		matched := false
		for i, t := range types {
			names[i] = ecma.String(t)
			matched = matched || hasType(value, names[i])
		}
		if !matched {
			return append(issues, Issue{Path: path, Message: "expected " + strings.Join(names, " or ") + ", got " + typeName(value)})
		}
	}
	if constant, ok := keyword["const"]; ok && !deepEqual(value, constant) {
		issue("must be " + ecma.Stringify(constant))
	}
	if options, ok := keyword["enum"].([]any); ok && !anyEqual(value, options) {
		texts := make([]string, len(options))
		for i, option := range options {
			texts[i] = ecma.Stringify(option)
		}
		issue("must be one of " + strings.Join(texts, ", "))
	}
	if text, ok := value.(string); ok {
		if pattern, ok := keyword["pattern"].(string); ok {
			if compiled, err := ecma.Pattern(pattern); err == nil && !compiled.MatchString(text) {
				issue(ecma.Stringify(text) + " does not match the pattern " + pattern)
			}
		}
		if minimum, ok := keyword["minLength"].(float64); ok && float64(utf8.RuneCountInString(text)) < minimum {
			if minimum == 1 {
				issue("must not be empty")
			} else {
				issue("must be at least " + ecma.Number(minimum) + " characters long")
			}
		}
		if keyword["format"] == "datetime-offset" && !timestamp.Valid(text) {
			issue(ecma.Stringify(text) + " is not an ISO 8601 datetime with an explicit UTC offset")
		}
	}
	if prefix, ok := keyword["x-concept"].(string); ok {
		problem := "must be a concept ID, got " + typeName(value)
		if text, isText := value.(string); isText {
			problem = conceptProblem(text, prefix, ctx)
		}
		if problem != "" {
			issue(problem)
		}
	}
	if keys, data, isObject := members(value); isObject {
		if required, ok := keyword["required"].([]any); ok {
			for _, item := range required {
				if name := ecma.String(item); !has(data, name) {
					issue("missing required key " + name)
				}
			}
		}
		properties, _ := keyword["properties"].(*ecma.Object)
		if properties == nil {
			properties = &ecma.Object{Values: map[string]any{}}
		}
		for _, key := range properties.Keys() {
			if has(data, key) {
				issues = append(issues, check(data[key], properties.Values[key], f, ctx, extend(path, key), 0)...)
			}
		}
		if keyword["additionalProperties"] == false {
			for _, key := range keys {
				if !has(properties.Values, key) {
					issues = append(issues, Issue{Path: extend(path, key), Message: "is not an allowed key"})
				}
			}
		}
	}
	if items, isList := value.([]any); isList {
		if schema, ok := keyword["items"]; ok {
			for i, item := range items {
				issues = append(issues, check(item, schema, f, ctx, extend(path, i), 0)...)
			}
		}
		if minimum, ok := keyword["minItems"].(float64); ok && float64(len(items)) < minimum {
			if minimum == 1 {
				issue("must not be empty")
			} else {
				issue("must have at least " + ecma.Number(minimum) + " items")
			}
		}
		if keyword["uniqueItems"] == true {
			for i, item := range items {
				for first := 0; first < i; first++ {
					if deepEqual(items[first], item) {
						issues = append(issues, Issue{Path: extend(path, i), Message: "repeats item [" + strconv.Itoa(first) + "]"})
						break
					}
				}
			}
		}
	}
	if all, ok := keyword["allOf"].([]any); ok {
		for _, sub := range all {
			issues = append(issues, check(value, sub, f, ctx, path, depth)...)
		}
	}
	if one, ok := keyword["oneOf"].([]any); ok {
		issues = append(issues, oneOf(value, one, f, ctx, path, depth)...)
	}
	return issues
}

func oneOf(value any, shapes []any, f *file, ctx context, path []any, depth int) []Issue {
	matches := 0
	texts := make([]string, len(shapes))
	for i, sub := range shapes {
		result := check(value, sub, f, ctx, path, depth)
		text := ""
		if len(result) == 0 {
			matches++
		} else {
			text = Issue{Path: result[0].Path[len(path):], Message: result[0].Message}.Text()
		}
		texts[i] = "shape " + strconv.Itoa(i+1) + ": " + text
	}
	switch {
	case matches == 0:
		return []Issue{{Path: path, Message: "matches none of the allowed shapes (" + strings.Join(texts, "; ") + ")"}}
	case matches > 1:
		return []Issue{{Path: path, Message: "matches more than one allowed shape"}}
	}
	return nil
}

func has(data map[string]any, key string) bool {
	_, ok := data[key]
	return ok
}

func anyEqual(value any, options []any) bool {
	for _, option := range options {
		if deepEqual(value, option) {
			return true
		}
	}
	return false
}
