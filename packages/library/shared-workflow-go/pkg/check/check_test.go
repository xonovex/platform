package check_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/check"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

func load(files map[string]string) okf.Bundle {
	var source okf.Source
	for path, text := range files {
		source.Files = append(source.Files, okf.File{Path: path, Text: text})
	}
	return okf.Load(source, goyaml.New())
}

func compare(t *testing.T, got, want []findings.Finding) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("findings =\n%v\nwant\n%v", got, want)
	}
}

func TestIsWorkflow(t *testing.T) {
	tests := []struct {
		kind any
		want bool
	}{
		{" Workflow Plan", true},
		{"Workflow", false},
		{"Note", false},
		{5.0, false},
	}
	for _, tt := range tests {
		if got := check.IsWorkflow(okf.Document{Data: map[string]any{"type": tt.kind}}); got != tt.want {
			t.Errorf("IsWorkflow(%v) = %v, want %v", tt.kind, got, tt.want)
		}
	}
}

func TestSchemas(t *testing.T) {
	registry := schema.Build([]schema.Source{
		{File: "t.schema.json", Text: `{"$id": "workflow/t/1", "properties": {"title": {"type": "string"}, "items": {"items": {"x-concept": ""}}}}`},
		{File: "b.schema.json", Text: `{"$id": "workflow/broken/1", "maximum": 1}`},
	})
	schemaError := func(path string, line int, message string) findings.Finding {
		return report.Error(report.Schema, path, line, message)
	}
	schemaWarning := func(path string, line int, message string) findings.Finding {
		return report.Warning(report.Schema, path, line, message)
	}
	tests := []struct {
		name string
		text string
		want []findings.Finding
	}{
		{"not a Workflow document", "---\ntype: Note\nschema: 5\n---\n", nil},
		{"no frontmatter", "# Plan\n", nil},
		{"valid", "---\ntype: Workflow Plan\nschema: workflow/t/1\ntitle: t\nitems: [plan]\n---\n", nil},
		{"no schema", "---\ntitle: t\ntype: Workflow Plan\n---\n", []findings.Finding{schemaError("plan.md", 3, "schema must name workflow/<kebab-name>/<integer>, found nothing")}},
		{"schema that is not text", "---\ntype: Workflow Plan\nschema: 5\n---\n", []findings.Finding{schemaError("plan.md", 3, "schema must name workflow/<kebab-name>/<integer>, found 5")}},
		{"null schema", "---\ntype: Workflow Plan\nschema:\n---\n", []findings.Finding{schemaError("plan.md", 3, "schema must name workflow/<kebab-name>/<integer>, found null")}},
		{"schema of another form", "---\ntype: Workflow Plan\nschema: workflow/Plan/1\n---\n", []findings.Finding{schemaError("plan.md", 3, `schema must name workflow/<kebab-name>/<integer>, found "workflow/Plan/1"`)}},
		{"schema without a file", "---\ntype: Workflow Plan\nschema: workflow/none/1\n---\n", []findings.Finding{schemaWarning("plan.md", 3, "schema file for workflow/none/1 not found")}},
		{"schema with errors", "---\ntype: Workflow Plan\nschema: workflow/broken/1\n---\n", []findings.Finding{schemaWarning("plan.md", 3, "schema file for workflow/broken/1 has errors and was not applied")}},
		{"issues", "---\ntype: Workflow Plan\nschema: workflow/t/1\ntitle: 5\nitems:\n  - plan\n  - other\n---\n", []findings.Finding{
			schemaError("plan.md", 4, "title: expected string, got integer"),
			schemaError("plan.md", 7, "items[1]: does not resolve to a file in the bundle: other"),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compare(t, check.Schemas(load(map[string]string{"plan.md": tt.text}), registry), tt.want)
		})
	}
}

func TestSchemasCheckAgainstTheConceptsOfTheBundle(t *testing.T) {
	registry := schema.Build([]schema.Source{{File: "t.schema.json", Text: `{"$id": "workflow/t/1", "properties": {"depends_on": {"items": {"x-concept": "work/"}}}}`}})
	bundle := load(map[string]string{
		"work/a-abcd.md": "---\ntype: Workflow Work Item\nschema: workflow/t/1\ndepends_on:\n  - work/b-abcd\n  - work/c-abcd\n---\n",
		"work/b-abcd.md": "---\ntype: Note\n---\n",
		"work/index.md":  "# Work\n",
	})
	want := []findings.Finding{report.Error(report.Schema, "work/a-abcd.md", 6, "depends_on[1]: does not resolve to a file in the bundle: work/c-abcd")}
	compare(t, check.Schemas(bundle, registry), want)
}
