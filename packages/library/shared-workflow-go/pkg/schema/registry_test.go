package schema_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

func schemaFile(path string, line int, message string) findings.Finding {
	return report.Error(report.SchemaFile, path, line, message)
}

const vocabularyErrors = `{
  "$id": 5,
  "type": "str",
  "required": "a",
  "properties": [],
  "items": true,
  "oneOf": [],
  "allOf": [{}, true],
  "enum": [],
  "pattern": "(",
  "minLength": -1,
  "minItems": 1.5,
  "uniqueItems": "yes",
  "additionalProperties": 0,
  "format": "date",
  "x-concept": "Decisions",
  "$ref": "nowhere",
  "maximum": 3,
  "$defs": {
    "a": 1
  }
}`

const moreVocabularyErrors = `{
  "type": [],
  "properties": {
    "a": {"type": [1]},
    "b": {"type": ["string", "null"], "required": [1]},
    "c": {"pattern": 5, "minLength": "1", "x-concept": 5},
    "d": {"$ref": 5, "minItems": 0, "uniqueItems": true, "additionalProperties": false},
    "e": {"x-concept": "", "format": "datetime-offset", "enum": [1], "oneOf": [{}], "required": []},
    "f": {"x-concept": "decisions/work-items/", "title": "t", "description": "d", "$comment": "c", "examples": [1], "default": {"a\"b": [[], {}]}, "$schema": "s"}
  }
}`

func TestBuildReportsTheVocabularyErrors(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []findings.Finding
	}{
		{"not an object", "[1]", []findings.Finding{schemaFile("a.schema.json", 1, "a schema must be a JSON object")}},
		{"every keyword wrong", vocabularyErrors, []findings.Finding{
			schemaFile("a.schema.json", 2, "$id must be a string"),
			schemaFile("a.schema.json", 3, "type must name string, integer, number, boolean, array, object, null"),
			schemaFile("a.schema.json", 4, "required must be an array of key names"),
			schemaFile("a.schema.json", 5, "must be an object of schemas"),
			schemaFile("a.schema.json", 6, "a schema must be a JSON object"),
			schemaFile("a.schema.json", 7, "must be a non-empty array of schemas"),
			schemaFile("a.schema.json", 8, "a schema must be a JSON object"),
			schemaFile("a.schema.json", 9, "enum must be a non-empty array"),
			schemaFile("a.schema.json", 10, "pattern is not a valid regular expression: ("),
			schemaFile("a.schema.json", 11, "minLength must be a non-negative integer"),
			schemaFile("a.schema.json", 12, "minItems must be a non-negative integer"),
			schemaFile("a.schema.json", 13, "uniqueItems must be true or false"),
			schemaFile("a.schema.json", 14, "additionalProperties must be true or false"),
			schemaFile("a.schema.json", 15, `format supports only "datetime-offset"`),
			schemaFile("a.schema.json", 16, `x-concept is "" or a directory prefix ending in /, such as "decisions/"`),
			schemaFile("a.schema.json", 17, "$ref must be #/$defs/<name>, <file>.schema.json#/$defs/<name> or <schema-id>#/$defs/<name>"),
			schemaFile("a.schema.json", 18, `unsupported schema keyword "maximum"`),
			schemaFile("a.schema.json", 20, "a schema must be a JSON object"),
		}},
		{"more keywords wrong", moreVocabularyErrors, []findings.Finding{
			schemaFile("a.schema.json", 2, "type must name string, integer, number, boolean, array, object, null"),
			schemaFile("a.schema.json", 4, "type must name string, integer, number, boolean, array, object, null"),
			schemaFile("a.schema.json", 5, "required must be an array of key names"),
			schemaFile("a.schema.json", 6, "pattern must be a string"),
			schemaFile("a.schema.json", 6, "minLength must be a non-negative integer"),
			schemaFile("a.schema.json", 6, `x-concept is "" or a directory prefix ending in /, such as "decisions/"`),
			schemaFile("a.schema.json", 7, "$ref must be #/$defs/<name>, <file>.schema.json#/$defs/<name> or <schema-id>#/$defs/<name>"),
		}},
		{"a lookahead that RE2 lacks", `{"pattern": "a(?=b)"}`, []findings.Finding{schemaFile("a.schema.json", 1, "pattern is not a valid regular expression: a(?=b)")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := schema.Build([]schema.Source{{File: "a.schema.json", Text: tt.text}}).Findings()
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Findings =\n%v\nwant\n%v", got, tt.want)
			}
		})
	}
}

func TestBuildReportsInvalidJSON(t *testing.T) {
	tests := []struct {
		name string
		text string
		line int
	}{
		{"empty", "", 1},
		{"extra data", `{"a": 1} x`, 1},
		{"two values", "{}\n{}", 2},
		{"bad member", "{\n  \"type\": \"object\",,\n}\n", 2},
		{"key that is not a string", "{\n1: 2}", 2},
		{"bad member value", "{\"a\":\n\n}", 3},
		{"bad array item", "[1,\n,]", 2},
		{"unclosed array", "[1,\n2", 2},
		{"unclosed string", "\"abc", 1},
		{"broken literal", "tru", 1},
		{"unclosed key", "{\"a\"", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := schema.Build([]schema.Source{{File: "a.schema.json", Text: tt.text}}).Findings()
			if len(got) != 1 || got[0].Line != tt.line || got[0].Path != "a.schema.json" || got[0].Level != findings.Fail || !strings.HasPrefix(got[0].Message, "invalid JSON: ") {
				t.Errorf("Findings = %v, want one invalid JSON finding at line %d", got, tt.line)
			}
		})
	}
}

func TestBuildReportsADuplicateNameInOneTier(t *testing.T) {
	const byID = "{\n  \"$id\": \"workflow/x/1\"\n}"
	const byConst = "{\n  \"properties\": {\n    \"schema\": {\"const\": \"workflow/x/1\"}\n  }\n}"
	tests := []struct {
		name    string
		sources []schema.Source
		want    []findings.Finding
	}{
		{"by id", []schema.Source{{File: "a.schema.json", Text: byConst}, {File: "b.schema.json", Text: byID}}, []findings.Finding{
			schemaFile("b.schema.json", 2, "schema workflow/x/1 is also declared by a.schema.json"),
		}},
		{"by const", []schema.Source{{File: "a.schema.json", Text: byID}, {File: "b.schema.json", Text: byConst}}, []findings.Finding{
			schemaFile("b.schema.json", 3, "schema workflow/x/1 is also declared by a.schema.json"),
		}},
		{"in tier 1 after tier 0", []schema.Source{{File: "c.schema.json", Text: byID, Tier: 1}, {File: "b.schema.json", Text: byID, Tier: 1}, {File: "a.schema.json", Text: byID}}, []findings.Finding{
			schemaFile("b.schema.json", 2, "schema workflow/x/1 is also declared by c.schema.json"),
		}},
		{"in two tiers", []schema.Source{{File: "a.schema.json", Text: byID, Tier: 1}, {File: "b.schema.json", Text: byID}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := schema.Build(tt.sources).Findings(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Findings =\n%v\nwant\n%v", got, tt.want)
			}
		})
	}
}

func TestBuildReportsAnUnresolvedReference(t *testing.T) {
	tests := []struct {
		name    string
		ref     string
		sources []schema.Source
	}{
		{"fragment without $defs", "#/$defs/a", nil},
		{"fragment with another name", "#/$defs/missing", nil},
		{"sibling file that does not exist", "b.schema.json#/$defs/a", nil},
		{"schema name that nothing declares", "workflow/none#/$defs/a", nil},
		{"sibling file without the name", "b.schema.json#/$defs/a", []schema.Source{{File: "s/b.schema.json", Text: `{"$defs": {"b": {}}}`}}},
		{"sibling file without $defs", "b.schema.json#/$defs/a", []schema.Source{{File: "s/b.schema.json", Text: `{"type": "string"}`}}},
		{"sibling file that is not an object", "b.schema.json#/$defs/a", []schema.Source{{File: "s/b.schema.json", Text: `"text"`}}},
		{"file in another directory", "b.schema.json#/$defs/a", []schema.Source{{File: "t/b.schema.json", Text: `{"$defs": {"a": {}}}`}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := "{\n  \"properties\": {\n    \"a\": {\"$ref\": \"" + tt.ref + "\"}\n  }\n}"
			sources := append([]schema.Source{{File: "s/a.schema.json", Text: text}}, tt.sources...)
			var got []findings.Finding
			for _, f := range schema.Build(sources).Findings() {
				if f.Path == "s/a.schema.json" {
					got = append(got, f)
				}
			}
			want := []findings.Finding{schemaFile("s/a.schema.json", 3, "$ref target "+tt.ref+" does not exist")}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Findings =\n%v\nwant\n%v", got, want)
			}
		})
	}
}

func TestBuildReadsEachFileOnce(t *testing.T) {
	sources := []schema.Source{
		{File: "a.schema.json", Text: `{"$id": "workflow/a/1", "const": 1}`, Tier: 1},
		{File: "a.schema.json", Text: `{"$id": "workflow/a/1", "const": 0}`},
		{File: "a.schema.json", Text: `{"maximum": 1}`},
		{File: "b.schema.json", Text: `{`},
		{File: "b.schema.json", Text: `{}`},
	}
	r := schema.Build(sources)
	if got := r.Findings(); len(got) != 1 || got[0].Path != "b.schema.json" {
		t.Errorf("Findings = %v, want only the invalid JSON of b.schema.json", got)
	}
	if status, issues := r.Validate("workflow/a/1", 0.0, nil); status != schema.Applied || len(issues) != 0 {
		t.Errorf("Validate = %v %v, want the tier 0 text applied", status, issues)
	}
}

func TestBuildResolvesASiblingOfARootFile(t *testing.T) {
	sources := []schema.Source{
		{File: "/a.schema.json", Text: `{"$id": "workflow/a/1", "allOf": [{"$ref": "b.schema.json#/$defs/x"}]}`},
		{File: "/b.schema.json", Text: `{"$defs": {"x": {}}}`},
	}
	if got := schema.Build(sources).Findings(); got != nil {
		t.Errorf("Findings = %v, want none", got)
	}
}

func TestBuildNamesOnlyATypeSchema(t *testing.T) {
	sources := []schema.Source{
		{File: "a.schema.json", Text: `{"properties": {"schema": {"const": 1}}}`},
		{File: "b.schema.json", Text: `{"properties": {"other": {}}}`},
		{File: "c.schema.json", Text: `{"properties": {"schema": true}}`},
		{File: "d.schema.json", Text: `{"properties": []}`},
		{File: "e.schema.json", Text: `{"$id": 1, "properties": {"schema": {"const": "workflow/e/1"}}}`},
	}
	r := schema.Build(sources)
	for _, name := range []string{"1", "other"} {
		if status, _ := r.Validate(name, nil, nil); status != schema.Missing {
			t.Errorf("Validate(%q) = %v, want Missing", name, status)
		}
	}
	if status, _ := r.Validate("workflow/e/1", nil, nil); status != schema.Unusable {
		t.Errorf("Validate of a schema named by const = %v, want Unusable", status)
	}
}
