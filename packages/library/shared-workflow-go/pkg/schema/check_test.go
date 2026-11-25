package schema_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

// shared are schema files that the tested schemas reference: a sibling of
// the tested file and a file found by its schema name.
var shared = []schema.Source{
	{File: "skill/schemas/defs.schema.json", Text: `{"$defs": {"one": {"$ref": "#/$defs/next"}, "next": {"const": 1}}}`},
	{File: "other/common.schema.json", Text: `{"$id": "workflow/common", "$defs": {"id": {"type": "string", "pattern": "^[a-z]+$"}, "loop": {"$ref": "#/$defs/loop"}}}`},
}

type obj = map[string]any
type list = []any

func issue(message string, path ...any) schema.Issue {
	return schema.Issue{Path: path, Message: message}
}

func TestValidateAppliesEachKeyword(t *testing.T) {
	concepts := map[string]bool{"decisions/a-abcd": true, "work/b-abcd": true}
	tests := []struct {
		name   string
		schema string
		value  any
		want   []schema.Issue
	}{
		{"type string", `{"type": "string"}`, "a", nil},
		{"type integer", `{"type": "integer"}`, 2.0, nil},
		{"type integer with a fraction", `{"type": "integer"}`, 2.5, []schema.Issue{issue("expected integer, got number")}},
		{"type integer with text", `{"type": "integer"}`, "2", []schema.Issue{issue("expected integer, got string")}},
		{"type number", `{"type": "number"}`, 2.5, nil},
		{"type number with text", `{"type": "number"}`, "2", []schema.Issue{issue("expected number, got string")}},
		{"type boolean", `{"type": "boolean"}`, false, nil},
		{"type array", `{"type": "array"}`, list{}, nil},
		{"type object", `{"type": "object"}`, obj{}, nil},
		{"type null", `{"type": "null"}`, nil, nil},
		{"type mismatch integer", `{"type": "string"}`, 5.0, []schema.Issue{issue("expected string, got integer")}},
		{"type mismatch boolean", `{"type": "string"}`, true, []schema.Issue{issue("expected string, got boolean")}},
		{"type mismatch array", `{"type": "string"}`, list{}, []schema.Issue{issue("expected string, got array")}},
		{"type mismatch object", `{"type": "string"}`, obj{}, []schema.Issue{issue("expected string, got object")}},
		{"type mismatch null", `{"type": "string"}`, nil, []schema.Issue{issue("expected string, got null")}},
		{"type list", `{"type": ["string", "null"]}`, 1.5, []schema.Issue{issue("expected string or null, got number")}},
		{"type mismatch stops the node", `{"type": "string", "const": "x", "minLength": 3}`, 1.0, []schema.Issue{issue("expected string, got integer")}},
		{"reference issues come before the type", `{"$ref": "#/$defs/a", "type": "string", "$defs": {"a": {"const": 1}}}`, true, []schema.Issue{issue("must be 1"), issue("expected string, got boolean")}},
		{"const", `{"const": "x"}`, "y", []schema.Issue{issue(`must be "x"`)}},
		{"const object", `{"const": {"a": [1, true, null]}}`, obj{"a": list{1.0, true, nil}}, nil},
		{"const object that differs", `{"const": {"a": [1, true, null]}}`, obj{"a": list{1.0, false, nil}}, []schema.Issue{issue(`must be {"a":[1,true,null]}`)}},
		{"enum", `{"enum": ["a", 1]}`, 1.0, nil},
		{"enum without a match", `{"enum": ["a", 1, null]}`, "b", []schema.Issue{issue(`must be one of "a", 1, null`)}},
		{"pattern", `{"pattern": "^[a-z]+$"}`, "ab", nil},
		{"pattern without a match", `{"pattern": "^[a-z]+$"}`, "A1", []schema.Issue{issue(`"A1" does not match the pattern ^[a-z]+$`)}},
		{"pattern of a number", `{"pattern": "^[a-z]+$"}`, 5.0, nil},
		{"minLength 1", `{"minLength": 1}`, "", []schema.Issue{issue("must not be empty")}},
		{"minLength 3", `{"minLength": 3}`, "ab", []schema.Issue{issue("must be at least 3 characters long")}},
		{"minLength counts code points", `{"minLength": 3}`, "\u00e4\u00f6\u00fc", nil},
		{"format", `{"format": "datetime-offset"}`, "2026-01-01T00:00:00+02:00", nil},
		{"format without an offset", `{"format": "datetime-offset"}`, "2026-01-01T00:00:00", []schema.Issue{issue(`"2026-01-01T00:00:00" is not an ISO 8601 datetime with an explicit UTC offset`)}},
		{"x-concept", `{"x-concept": "decisions/"}`, "decisions/a-abcd", nil},
		{"x-concept anywhere", `{"x-concept": ""}`, "work/b-abcd", nil},
		{"x-concept file name", `{"x-concept": "decisions/"}`, "decisions/a-abcd.md", []schema.Issue{issue("is a file name, a concept ID has no .md: decisions/a-abcd.md")}},
		{"x-concept leading slash", `{"x-concept": ""}`, "/decisions/a-abcd", []schema.Issue{issue("is not a concept ID, a bundle path without a leading / or .md: /decisions/a-abcd")}},
		{"x-concept empty segment", `{"x-concept": ""}`, "decisions//a", []schema.Issue{issue("is not a concept ID, a bundle path without a leading / or .md: decisions//a")}},
		{"x-concept dot segment", `{"x-concept": ""}`, "decisions/./a", []schema.Issue{issue("is not a concept ID, a bundle path without a leading / or .md: decisions/./a")}},
		{"x-concept dot dot segment", `{"x-concept": ""}`, "../a", []schema.Issue{issue("is not a concept ID, a bundle path without a leading / or .md: ../a")}},
		{"x-concept other directory", `{"x-concept": "decisions/"}`, "work/b-abcd", []schema.Issue{issue("must be a concept in decisions/: work/b-abcd")}},
		{"x-concept unknown", `{"x-concept": "decisions/"}`, "decisions/b-abcd", []schema.Issue{issue("does not resolve to a file in the bundle: decisions/b-abcd")}},
		{"x-concept number", `{"x-concept": "decisions/"}`, 5.0, []schema.Issue{issue("must be a concept ID, got integer")}},
		{"required", `{"required": ["a", "b"]}`, obj{"a": nil}, []schema.Issue{issue("missing required key b")}},
		{"required of a list", `{"required": ["a"]}`, list{}, nil},
		{"properties", `{"properties": {"a": {"properties": {"b": {"type": "string"}}}, "c": {"type": "string"}}}`, obj{"a": obj{"b": 1.0}}, []schema.Issue{issue("expected string, got integer", "a", "b")}},
		{"additionalProperties false", `{"properties": {"a": {}}, "additionalProperties": false}`, obj{"a": 1.0, "z": 2.0, "b": 3.0}, []schema.Issue{issue("is not an allowed key", "b"), issue("is not an allowed key", "z")}},
		{"additionalProperties false without properties", `{"additionalProperties": false}`, obj{"a": 1.0}, []schema.Issue{issue("is not an allowed key", "a")}},
		{"additionalProperties true", `{"additionalProperties": true}`, obj{"a": 1.0}, nil},
		{"items", `{"items": {"type": "string"}}`, list{"a", 1.0}, []schema.Issue{issue("expected string, got integer", 1)}},
		{"items of an object", `{"items": {"type": "string"}, "minItems": 1}`, obj{}, nil},
		{"minItems 1", `{"minItems": 1}`, list{}, []schema.Issue{issue("must not be empty")}},
		{"minItems 2", `{"minItems": 2}`, list{"a"}, []schema.Issue{issue("must have at least 2 items")}},
		{"uniqueItems", `{"uniqueItems": true}`, list{
			1.0, 1.0, true, true, nil, nil, "s", "s", list{1.0}, list{1.0}, list{1.0, 2.0}, list{2.0},
			obj{"a": 1.0}, obj{"a": 1.0}, obj{"a": 1.0, "b": 2.0}, obj{"b": 1.0}, obj{"a": 2.0}, 3.0, false,
		}, []schema.Issue{
			issue("repeats item [0]", 1), issue("repeats item [2]", 3), issue("repeats item [4]", 5),
			issue("repeats item [6]", 7), issue("repeats item [8]", 9), issue("repeats item [12]", 13),
		}},
		{"uniqueItems false", `{"uniqueItems": false}`, list{1.0, 1.0}, nil},
		{"allOf", `{"allOf": [{"required": ["a"]}, {"required": ["b"]}]}`, obj{}, []schema.Issue{issue("missing required key a"), issue("missing required key b")}},
		{"oneOf", `{"oneOf": [{"type": "string"}, {"type": "array"}]}`, list{}, nil},
		{
			"oneOf without a match", `{"properties": {"list": {"oneOf": [{"type": "string"}, {"items": {"type": "string"}}, {"minItems": 3}]}}}`,
			obj{"list": list{1.0}},
			[]schema.Issue{issue("matches none of the allowed shapes (shape 1: expected string, got array; shape 2: [0]: expected string, got integer; shape 3: must have at least 3 items)", "list")},
		},
		{"oneOf with two matches", `{"oneOf": [{"type": "string"}, {"minLength": 1}]}`, "a", []schema.Issue{issue("matches more than one allowed shape")}},
		{"oneOf with a nested key", `{"oneOf": [{"properties": {"a": {"properties": {"b": {"const": 1}}}}}]}`, obj{"a": obj{"b": 2.0}}, []schema.Issue{issue("matches none of the allowed shapes (shape 1: a.b: must be 1)")}},
		{"$ref by fragment", `{"properties": {"a/b": {"$ref": "#/$defs/x"}}, "$defs": {"x": {"type": "string"}}}`, obj{"a/b": 1.0}, []schema.Issue{issue("expected string, got integer", "a/b")}},
		{"$ref by sibling file, then by fragment of that file", `{"$ref": "defs.schema.json#/$defs/one"}`, 2.0, []schema.Issue{issue("must be 1")}},
		{"$ref by schema name", `{"items": {"$ref": "workflow/common#/$defs/id"}}`, list{"ok", "No"}, []schema.Issue{issue(`"No" does not match the pattern ^[a-z]+$`, 1)}},
		{"$ref loop", `{"$ref": "workflow/common#/$defs/loop"}`, 1.0, []schema.Issue{issue("schema references #/$defs/loop in a loop")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := `{"$id": "workflow/t/1", ` + tt.schema[1:]
			r := schema.Build(append([]schema.Source{{File: "skill/schemas/t.schema.json", Text: text}}, shared...))
			if found := r.Findings(); found != nil {
				t.Fatalf("Findings = %v", found)
			}
			status, got := r.Validate("workflow/t/1", tt.value, concepts)
			if status != schema.Applied {
				t.Fatalf("status = %v, want Applied", status)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("issues =\n%#v\nwant\n%#v", got, tt.want)
			}
		})
	}
}

func TestValidateReportsWhetherASchemaApplies(t *testing.T) {
	sources := []schema.Source{
		{File: "a.schema.json", Text: `{"$id": "workflow/broken/1", "maximum": 1, "$defs": {"x": {}}}`},
		{File: "b.schema.json", Text: `{"$id": "workflow/uses-broken/1", "$ref": "a.schema.json#/$defs/x"}`},
		{File: "c.schema.json", Text: `{"$id": "workflow/loop/1", "$ref": "d.schema.json#/$defs/x", "$defs": {"x": {}}}`},
		{File: "d.schema.json", Text: `{"$id": "workflow/loop/2", "$ref": "c.schema.json#/$defs/x", "$defs": {"x": {}}}`},
		{File: "e.schema.json", Text: `{"$id": "workflow/deep/1", "$ref": "b.schema.json#/$defs/x", "$defs": {"x": {}}}`},
	}
	r := schema.Build(sources)
	tests := []struct {
		name string
		want schema.Status
	}{
		{"workflow/none/1", schema.Missing},
		{"workflow/broken/1", schema.Unusable},
		{"workflow/uses-broken/1", schema.Unusable},
		{"workflow/deep/1", schema.Unusable},
		{"workflow/loop/1", schema.Applied},
	}
	for _, tt := range tests {
		if status, issues := r.Validate(tt.name, obj{}, nil); status != tt.want || issues != nil {
			t.Errorf("Validate(%q) = %v %v, want %v", tt.name, status, issues, tt.want)
		}
	}
}

func TestIssueTextAndPointer(t *testing.T) {
	tests := []struct {
		issue   schema.Issue
		text    string
		pointer string
	}{
		{issue("m"), "m", ""},
		{issue("m", "criteria", 0, "id"), "criteria[0].id: m", "/criteria/0/id"},
		{issue("m", 2, "a/b", "c~d"), "[2].a/b.c~d: m", "/2/a~1b/c~0d"},
	}
	for _, tt := range tests {
		if got := tt.issue.Text(); got != tt.text {
			t.Errorf("Text() = %q, want %q", got, tt.text)
		}
		if got := tt.issue.Pointer(); got != tt.pointer {
			t.Errorf("Pointer() = %q, want %q", got, tt.pointer)
		}
	}
}
