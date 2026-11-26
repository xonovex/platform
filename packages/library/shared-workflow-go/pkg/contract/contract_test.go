package contract_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/contract"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// widget keeps its keys in a property, a oneOf alternative and a reference to
// the shared header.
const widgetSchema = `{
  "$id": "workflow/widget/1",
  "type": "object",
  "properties": {"schema": {"const": "workflow/widget/1"}, "name": {}, "items": {"type": "array", "items": {"properties": {"id": {}}}}},
  "allOf": [
    {"$ref": "workflow/common#/$defs/header"},
    {"oneOf": [{"properties": {"left": {}}}, {"properties": {"right": {}}}]}
  ]
}`

const commonSchema = `{"$id": "workflow/common", "$defs": {"header": {"type": "object", "properties": {"title": {}}}}}`

func registry(files map[string]string) schema.Registry {
	var sources []schema.Source
	for file, text := range files {
		sources = append(sources, schema.Source{File: file, Text: text})
	}
	return schema.Build(sources)
}

func TestCheck(t *testing.T) {
	read := []workflow.DocumentKeys{{Type: "Workflow Widget", Schema: "workflow/widget/1", Keys: []string{"title", "name", "items[].id", "left", "right", "gone", "items[].gone"}}}
	tests := []struct {
		name  string
		files map[string]string
		read  []workflow.DocumentKeys
		want  []contract.Gap
		text  []string
	}{
		{
			name:  "a key that the schema lacks is a gap; keys of oneOf alternatives and of the header are defined",
			files: map[string]string{"s/widget.schema.json": widgetSchema, "s/common.schema.json": commonSchema},
			read:  read,
			want: []contract.Gap{
				{Type: "Workflow Widget", Schema: "workflow/widget/1", Key: "gone", Problem: contract.KeyUndefined},
				{Type: "Workflow Widget", Schema: "workflow/widget/1", Key: "items[].gone", Problem: contract.KeyUndefined},
			},
			text: []string{
				"Workflow Widget (workflow/widget/1): the schema does not define the key gone",
				"Workflow Widget (workflow/widget/1): the schema does not define the key items[].gone",
			},
		},
		{
			name:  "a schema that declares every key leaves no gap",
			files: map[string]string{"s/widget.schema.json": widgetSchema, "s/common.schema.json": commonSchema},
			read:  []workflow.DocumentKeys{{Type: "Workflow Widget", Schema: "workflow/widget/1", Keys: []string{"title", "left"}}},
		},
		{
			name: "a schema that no file declares is one gap for the type",
			read: read,
			want: []contract.Gap{{Type: "Workflow Widget", Schema: "workflow/widget/1", Problem: contract.SchemaMissing}},
			text: []string{"Workflow Widget (workflow/widget/1): no loaded schema file declares workflow/widget/1"},
		},
		{
			name:  "a schema with errors is one gap for the type",
			files: map[string]string{"s/widget.schema.json": `{"$id": "workflow/widget/1", "type": "str"}`},
			read:  read,
			want:  []contract.Gap{{Type: "Workflow Widget", Schema: "workflow/widget/1", Problem: contract.SchemaUnusable}},
			text:  []string{"Workflow Widget (workflow/widget/1): the schema workflow/widget/1 or a schema it references has errors"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := contract.Check(registry(tt.files), tt.read)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("gaps %+v, want %+v", got, tt.want)
			}
			for i, gap := range got {
				if gap.String() != tt.text[i] {
					t.Errorf("text %q, want %q", gap.String(), tt.text[i])
				}
			}
		})
	}
}
