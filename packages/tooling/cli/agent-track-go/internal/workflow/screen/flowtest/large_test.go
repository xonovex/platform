package flowtest

import (
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

func TestTheLargeBundleHasTheMeasuredShape(t *testing.T) {
	at := time.Date(2026, time.November, 20, 12, 0, 0, 0, time.UTC)
	v := snapshot.OfBundle(snapshot.Snapshot{}, Large("plans/large", at), at).Bundles[0].View
	columns := map[snapshot.Column]int{}
	old := map[workflow.ConceptID]bool{}
	column := map[workflow.ConceptID]snapshot.Column{}
	for _, d := range v.Flow.Documents {
		columns[d.Column]++
		old[d.ID] = d.Old
		column[d.ID] = d.Column
	}
	want := map[snapshot.Column]int{
		snapshot.ResearchColumn: 1, snapshot.DecisionsColumn: Decisions + Deprecated, snapshot.PlanColumn: 1, snapshot.CritiquesColumn: Critiques,
		snapshot.WorkColumn: Items, snapshot.ImplementationColumn: Items, snapshot.VerdictsColumn: Items, snapshot.CloseOutColumn: 1,
	}
	for c, n := range want {
		if columns[c] != n {
			t.Errorf("the %s column holds %d documents, want %d", c, columns[c], n)
		}
	}
	if len(v.Flow.Seeds) != Seeds {
		t.Errorf("%d seeds", len(v.Flow.Seeds))
	}
	between, inside, kinds := 0, map[snapshot.Column]int{}, map[trace.LinkKind]int{}
	for _, l := range v.Trace.Links {
		if l.Kind == trace.Supersedes {
			continue
		}
		kinds[l.Kind]++
		switch {
		case l.Kind == trace.Seeds || column[l.From] != column[l.To]:
			between++
		default:
			inside[column[l.From]]++
		}
		if old[l.From] || old[l.To] {
			t.Errorf("the link %+v leads from or to an old document", l)
		}
	}
	if between != Between || inside[snapshot.DecisionsColumn] != DecisionOrder || inside[snapshot.WorkColumn] != ItemOrder || inside[snapshot.CritiquesColumn] != 1 {
		t.Errorf("%d links between columns and %v inside them", between, inside)
	}
	if kinds[trace.Applies] != Applies || kinds[trace.UsedInCode] != UsedInCode || kinds[trace.Answers] != Answers {
		t.Errorf("links by kind %v", kinds)
	}
}
