package check_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/check"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

// A oneOf message quotes the first issue of each shape, so the keys of a
// document are read in source order, as the reference validator reads them.
func TestSchemasReadKeysInSourceOrder(t *testing.T) {
	registry := schema.Build([]schema.Source{{File: "t.schema.json", Text: `{"$id": "workflow/t/1", "properties": {"meta": {"oneOf": [{"additionalProperties": false}, {"type": "string"}]}}}`}})
	bundle := load(map[string]string{
		"plan.md": "---\ntype: Workflow Plan\nschema: workflow/t/1\nmeta:\n  zeta: 1\n  alpha: 2\n---\n",
	})
	want := []findings.Finding{report.Error(report.Schema, "plan.md", 4, "meta: matches none of the allowed shapes (shape 1: zeta: is not an allowed key; shape 2: expected string, got object)")}
	compare(t, check.Schemas(bundle, registry), want)
}
