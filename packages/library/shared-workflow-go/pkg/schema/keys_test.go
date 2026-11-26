package schema_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

// common is the shared schema of the tests: a header with a nested key and an
// absent definition, as the common schema of the workflow skills has.
const common = `{
  "$id": "workflow/common",
  "$defs": {
    "absent": {"oneOf": [{}, {}]},
    "event": {"type": "object", "properties": {"by": {"type": "string"}}},
    "header": {
      "type": "object",
      "properties": {
        "title": {"type": "string"},
        "generated": {"$ref": "#/$defs/event"},
        "verified": {"oneOf": [{"$ref": "#/$defs/event"}, {"type": "array", "items": {"$ref": "#/$defs/event"}}]}
      }
    }
  }
}`

// thing exercises every way a key can be defined: a property, a reference to
// the common header and to a sibling file, an allOf part, a oneOf alternative,
// the entries of an array and a key that an alternative only forbids.
const thing = `{
  "$id": "workflow/thing/1",
  "type": "object",
  "properties": {
    "schema": {"const": "workflow/thing/1"},
    "name": {"type": "string"},
    "list": {"type": "array", "items": {"$ref": "#/$defs/entry"}},
    "plain": {"type": "array", "items": {"type": "string"}},
    "forbidden": {"$ref": "workflow/common#/$defs/absent"}
  },
  "allOf": [
    {"$ref": "common.schema.json#/$defs/header"},
    {"properties": {"inAllOf": {"type": "string"}}},
    {
      "oneOf": [
        {"properties": {"first": {"type": "string"}, "alternate": {"$ref": "workflow/common#/$defs/absent"}}},
        {"properties": {"second": {"type": "string"}, "alternate": {"type": "string"}}}
      ]
    }
  ],
  "$defs": {
    "entry": {"type": "object", "properties": {"id": {"type": "string"}, "sub": {"type": "array", "items": {"properties": {"deep": {}}}}}},
    "loop": {"$ref": "#/$defs/loop"}
  }
}`

func registry(sources ...schema.Source) schema.Registry { return schema.Build(sources) }

func standard() schema.Registry {
	return registry(schema.Source{File: "s/common.schema.json", Text: common}, schema.Source{File: "s/thing.schema.json", Text: thing})
}

func TestUndefinedFindsEveryWayAKeyIsDefined(t *testing.T) {
	paths := []string{
		"name", "list", "list[].id", "list[].sub[].deep", "plain[]", "inAllOf", "first", "second", "alternate",
		"title", "generated", "generated.by", "verified.by", "verified[].by",
		"missing", "list[].missing", "name.deeper", "plain[].deeper", "generated.at", "forbidden", "verified[].at", "list.id",
	}
	status, got := standard().Undefined("workflow/thing/1", paths)
	want := []string{"missing", "list[].missing", "name.deeper", "plain[].deeper", "generated.at", "forbidden", "verified[].at", "list.id"}
	if status != schema.Applied || !reflect.DeepEqual(got, want) {
		t.Errorf("status %v undefined %q, want %q", status, got, want)
	}
}

func TestUndefinedKeepsTheOrderGiven(t *testing.T) {
	_, got := standard().Undefined("workflow/thing/1", []string{"zzz", "name", "aaa"})
	if !reflect.DeepEqual(got, []string{"zzz", "aaa"}) {
		t.Errorf("undefined %q", got)
	}
}

func TestUndefinedStopsAReferenceLoop(t *testing.T) {
	loop := `{"$id": "workflow/loop/1", "$ref": "#/$defs/again", "$defs": {"again": {"$ref": "#/$defs/again"}}}`
	status, got := registry(schema.Source{File: "s/loop.schema.json", Text: loop}).Undefined("workflow/loop/1", []string{"key"})
	if status != schema.Applied || !reflect.DeepEqual(got, []string{"key"}) {
		t.Errorf("status %v undefined %q", status, got)
	}
}

func TestUndefinedNamesTheStatusOfASchemaItCannotRead(t *testing.T) {
	tests := []struct {
		name    string
		sources []schema.Source
		want    schema.Status
	}{
		{"missing", nil, schema.Missing},
		{"broken", []schema.Source{{File: "s/thing.schema.json", Text: `{"$id": "workflow/thing/1", "type": "str"}`}}, schema.Unusable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, got := registry(tt.sources...).Undefined("workflow/thing/1", []string{"name"})
			if status != tt.want || got != nil {
				t.Errorf("status %v undefined %q", status, got)
			}
		})
	}
}
