package bundle

import (
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/check"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

// Roadmap checks the roadmap of a family as a one-file bundle, then checks its
// changes against the names of the member bundles. The roadmap belongs to no
// bundle, so its findings carry the bare path of the file. The findings are
// sorted and include those of the schema files.
func Roadmap(file okf.File, members []string, registry schema.Registry, decoder frontmatter.Decoder) []findings.Finding {
	loaded := okf.Load(okf.Source{Files: []okf.File{file}}, decoder)
	found := append([]findings.Finding(nil), registry.Findings()...)
	found = append(found, okf.Conformance(loaded)...)
	found = append(found, check.Schemas(loaded, registry)...)
	found = append(found, check.Roadmap(loaded.Documents[0], members)...)
	return report.Sort(found)
}
