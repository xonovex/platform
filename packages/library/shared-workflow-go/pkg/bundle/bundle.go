// Package bundle reads one Workflow bundle from values: it loads the files
// through the frontmatter port, runs the Open Knowledge Format, schema and
// relation checks, and decodes the typed model. It returns a model only for a
// bundle that no finding fails, so a caller never reads a value the validator
// would reject.
package bundle

import (
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/check"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Result is the outcome of reading a bundle. Model is nil when a finding
// fails; Findings are sorted.
type Result struct {
	Model    *workflow.Model
	Findings []findings.Finding
}

// Read checks a bundle and decodes its model. The findings include those of
// the schema files, because a schema that cannot be applied leaves the
// documents that name it unchecked.
func Read(source okf.Source, registry schema.Registry, decoder frontmatter.Decoder) Result {
	loaded := okf.Load(source, decoder)
	found := append([]findings.Finding(nil), registry.Findings()...)
	found = append(found, okf.Conformance(loaded)...)
	found = append(found, check.Schemas(loaded, registry)...)
	found = append(found, check.Relations(loaded)...)
	if report.Fails(found) {
		return Result{Findings: report.Sort(found)}
	}
	model, problems := workflow.Decode(loaded)
	found = append(found, problems...)
	if report.Fails(found) {
		return Result{Findings: report.Sort(found)}
	}
	return Result{Model: &model, Findings: report.Sort(found)}
}
