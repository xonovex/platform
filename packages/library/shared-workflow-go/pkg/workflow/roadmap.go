package workflow

import (
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/report"
)

const (
	roadmapType   = "Workflow Roadmap"
	roadmapSchema = "workflow/roadmap/1"
)

// RoadmapChange is one change of a family: the name of its bundle and the
// names of the bundles it depends on. Its state is not here; it follows from
// its own bundle.
type RoadmapChange struct {
	Bundle    string
	DependsOn []string
}

// Roadmap is the Workflow Roadmap of a family, at roadmap.md. Changes keep the
// order of the file.
type Roadmap struct {
	Meta
	Changes []RoadmapChange
}

// DecodeRoadmap reads the roadmap of a family. It expects a document that the
// Open Knowledge Format and schema checks passed; the findings name what the
// model itself cannot hold, a document of another type or schema version.
func DecodeRoadmap(d okf.Document) (*Roadmap, []findings.Finding) { return decodeRoadmap(d, nil) }

func decodeRoadmap(d okf.Document, trace tracer) (*Roadmap, []findings.Finding) {
	f := reading(d, trace)
	if d.Type() != roadmapType {
		return nil, []findings.Finding{report.Error(report.Model, d.Path, d.LineOf("/type"), "the roadmap of a family must be a "+roadmapType+", not "+d.Type())}
	}
	if problem, wrong := versionFinding(d, f, roadmapSchema); wrong {
		return nil, []findings.Finding{problem}
	}
	roadmap := &Roadmap{Meta: metaOf(d, f)}
	for _, c := range f.objects("changes") {
		roadmap.Changes = append(roadmap.Changes, RoadmapChange{Bundle: c.text("bundle"), DependsOn: c.texts("depends_on")})
	}
	return roadmap, nil
}
