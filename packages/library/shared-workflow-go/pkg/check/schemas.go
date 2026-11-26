// Package check holds the Workflow rules of a bundle on top of its Open
// Knowledge Format layer: every Workflow document against the schema it names,
// and the rules between files that no schema can express. It reads the bundle
// as values and does no I/O.
package check

import (
	"regexp"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

// The Workflow types the relation rules name.
const (
	Decision            = "Workflow Decision"
	WorkItem            = "Workflow Work Item"
	Research            = "Workflow Research"
	Critique            = "Workflow Critique"
	LogEntry            = "Workflow Log Entry"
	CloseOut            = "Workflow Close-out Record"
	ImplementationNotes = "Workflow Implementation Notes"
)

var schemaName = regexp.MustCompile(`^workflow/[a-z0-9]+(?:-[a-z0-9]+)*/[0-9]+$`)

// IsWorkflow reports whether a document belongs to the Workflow family.
func IsWorkflow(d okf.Document) bool { return strings.HasPrefix(d.Type(), "Workflow ") }

// Schemas checks every Workflow document of a bundle against the schema its
// schema key names. A schema that is missing or broken is a warning, because
// the document may belong to a skill that is not installed.
func Schemas(bundle okf.Bundle, registry schema.Registry) []findings.Finding {
	concepts := make(map[string]bool, len(bundle.Concepts))
	for id := range bundle.Concepts {
		concepts[id] = true
	}
	var out []findings.Finding
	for _, id := range bundle.SortedIDs() {
		d := bundle.Concepts[id]
		if d.Data == nil || !IsWorkflow(d) {
			continue
		}
		value, present := d.Data["schema"]
		name, isText := value.(string)
		if !isText || !schemaName.MatchString(name) {
			found, at := "nothing", "/type"
			if present {
				found, at = ecma.Stringify(value), "/schema"
			}
			out = append(out, report.Error(report.Schema, d.Path, d.LineOf(at), "schema must name workflow/<kebab-name>/<integer>, found "+found))
			continue
		}
		status, issues := registry.Validate(name, d.Ordered(), concepts)
		switch status {
		case schema.Missing:
			out = append(out, report.Warning(report.Schema, d.Path, d.LineOf("/schema"), "schema file for "+name+" not found"))
		case schema.Unusable:
			out = append(out, report.Warning(report.Schema, d.Path, d.LineOf("/schema"), "schema file for "+name+" has errors and was not applied"))
		default:
			for _, issue := range issues {
				out = append(out, report.Error(report.Schema, d.Path, d.LineOf(issue.Pointer()), issue.Text()))
			}
		}
	}
	return out
}
