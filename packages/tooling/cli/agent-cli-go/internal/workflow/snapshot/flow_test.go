package snapshot

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

func meta(id workflow.ConceptID, status workflow.Status) workflow.Meta {
	return workflow.Meta{ID: id, Header: workflow.Header{Status: status}}
}

func TestEveryDocumentHasItsColumnGroupAndOldFlag(t *testing.T) {
	m := workflow.Model{
		Research: []workflow.Research{
			{Meta: meta("research/first-aaaa", "")},
			{Meta: meta("research/second-bbbb", ""), Corrects: []workflow.ConceptID{"research/first-aaaa"}},
			{Meta: meta("research/gone-cccc", workflow.Deprecated)},
		},
		Decisions: []workflow.Decision{
			{Meta: meta("decisions/open-aaaa", ""), State: workflow.Open},
			{Meta: meta("decisions/partly-bbbb", ""), State: workflow.PartlySettled},
			{Meta: meta("decisions/paused-cccc", ""), State: workflow.Paused},
			{Meta: meta("decisions/settled-dddd", ""), State: workflow.Settled},
			{Meta: meta("decisions/replaced-eeee", ""), State: workflow.Settled, SupersededBy: "decisions/settled-dddd"},
			{Meta: meta("decisions/gone-ffff", workflow.Deprecated), State: workflow.Settled},
		},
		Plan: &workflow.Plan{Meta: meta("plan", "")},
		Critiques: []workflow.Critique{
			{Meta: meta("critiques/open-aaaa", "")},
			{Meta: meta("critiques/settled-bbbb", "")},
			{Meta: meta("critiques/gone-cccc", workflow.Deprecated)},
		},
		WorkItems: []workflow.WorkItem{
			{Meta: meta("work/api-aaaa", ""), Parent: "work/rollout-pkge"},
			{Meta: meta("work/help-bbbb", "")},
			{Meta: meta("work/old-cccc", workflow.Deprecated), Parent: "work/rollout-pkge"},
			{Meta: meta("work/orphan-dddd", ""), Parent: "work/missing-zzzz"},
			{Meta: meta("work/rollout-pkge", ""), Kind: workflow.WorkPackage},
		},
		ImplementationNotes: []workflow.ImplementationNotes{
			{Meta: meta("implementation/api-aaaa/notes", ""), Work: "work/api-aaaa"},
			{Meta: meta("implementation/old-cccc/notes", ""), Work: "work/old-cccc"},
		},
		Verdicts: []workflow.Verdict{
			{Meta: meta("verdicts/help-bbbb", ""), Work: "work/help-bbbb"},
			{Meta: meta("verdicts/lost-zzzz", ""), Work: "work/lost-zzzz"},
		},
		CommitMessages: []workflow.CommitMessage{
			{Meta: meta("deliveries/api-aaaa/commit-messages/ship-aaaa", ""), Work: "work/api-aaaa", Follows: "deliveries/api-aaaa/commit-messages/tidy-aaaa"},
			{Meta: meta("deliveries/api-aaaa/commit-messages/tidy-aaaa", ""), Work: "work/api-aaaa", Paths: []string{"a.go"}},
		},
		PullRequests:   []workflow.PullRequest{{Meta: meta("deliveries/api-aaaa/pull-request", ""), Work: "work/api-aaaa"}},
		InlineComments: []workflow.InlineComment{{Meta: meta("deliveries/api-aaaa/comments/a-aaaa", ""), Work: "work/api-aaaa"}},
		CloseOut:       &workflow.CloseOut{Meta: meta("close-out", ""), Seeds: []workflow.Seed{{Title: "Next"}}},
	}
	findings := []trace.Finding{
		{Critique: "critiques/open-aaaa"},
		{Critique: "critiques/settled-bbbb", Records: []trace.Record{{}}},
	}
	want := []FlowDocument{
		{ID: "research/first-aaaa", Column: ResearchColumn, Group: GroupCorrected, Old: true},
		{ID: "research/second-bbbb", Column: ResearchColumn, Group: GroupCurrent},
		{ID: "research/gone-cccc", Column: ResearchColumn, Group: GroupDeprecated, Old: true},
		{ID: "decisions/open-aaaa", Column: DecisionsColumn, Group: GroupNeedsYou},
		{ID: "decisions/partly-bbbb", Column: DecisionsColumn, Group: GroupNeedsYou},
		{ID: "decisions/paused-cccc", Column: DecisionsColumn, Group: GroupPaused},
		{ID: "decisions/settled-dddd", Column: DecisionsColumn, Group: GroupSettled},
		{ID: "decisions/replaced-eeee", Column: DecisionsColumn, Group: GroupDeprecated, Old: true},
		{ID: "decisions/gone-ffff", Column: DecisionsColumn, Group: GroupDeprecated, Old: true},
		{ID: "plan", Column: PlanColumn},
		{ID: "critiques/open-aaaa", Column: CritiquesColumn, Group: GroupOpen},
		{ID: "critiques/settled-bbbb", Column: CritiquesColumn, Group: GroupSettled},
		{ID: "critiques/gone-cccc", Column: CritiquesColumn, Group: GroupDeprecated, Old: true},
		{ID: "work/api-aaaa", Column: WorkColumn, Group: "work/rollout-pkge"},
		{ID: "work/help-bbbb", Column: WorkColumn, Group: GroupNone},
		{ID: "work/old-cccc", Column: WorkColumn, Group: GroupDeprecated, Old: true},
		{ID: "work/orphan-dddd", Column: WorkColumn, Group: GroupNone},
		{ID: "work/rollout-pkge", Column: WorkColumn, Group: "work/rollout-pkge"},
		{ID: "implementation/api-aaaa/notes", Column: ImplementationColumn, Group: "work/rollout-pkge", Work: "work/api-aaaa"},
		{ID: "implementation/old-cccc/notes", Column: ImplementationColumn, Group: GroupDeprecated, Work: "work/old-cccc", Old: true},
		{ID: "verdicts/help-bbbb", Column: VerdictsColumn, Group: GroupNone, Work: "work/help-bbbb"},
		{ID: "verdicts/lost-zzzz", Column: VerdictsColumn, Group: GroupNone, Work: "work/lost-zzzz"},
		{ID: "deliveries/api-aaaa/comments/a-aaaa", Column: DeliveriesColumn, Group: "work/rollout-pkge", Work: "work/api-aaaa"},
		{ID: "deliveries/api-aaaa/commit-messages/tidy-aaaa", Column: DeliveriesColumn, Group: "work/rollout-pkge", Work: "work/api-aaaa"},
		{ID: "deliveries/api-aaaa/commit-messages/ship-aaaa", Column: DeliveriesColumn, Group: "work/rollout-pkge", Work: "work/api-aaaa"},
		{ID: "deliveries/api-aaaa/pull-request", Column: DeliveriesColumn, Group: "work/rollout-pkge", Work: "work/api-aaaa"},
		{ID: "close-out", Column: CloseOutColumn},
	}
	got := flowOf(m, findings)
	if !reflect.DeepEqual(got.Documents, want) {
		for i := range max(len(got.Documents), len(want)) {
			var g, w FlowDocument
			if i < len(got.Documents) {
				g = got.Documents[i]
			}
			if i < len(want) {
				w = want[i]
			}
			if g != w {
				t.Errorf("document %d is %+v, want %+v", i, g, w)
			}
		}
	}
	if !reflect.DeepEqual(got.Seeds, m.CloseOut.Seeds) {
		t.Errorf("seeds %+v", got.Seeds)
	}
}

func TestABundleWithoutPlanOrCloseOutHasNeitherColumn(t *testing.T) {
	if got := flowOf(workflow.Model{}, nil); got.Documents != nil || got.Seeds != nil {
		t.Errorf("the flow of an empty bundle is %+v", got)
	}
}

func TestTheViewHoldsTheFlowOfItsBundle(t *testing.T) {
	v := OfBundle(Snapshot{}, refunds(t), at).Bundles[0].View
	if len(v.Flow.Documents) != len(v.Model.Documents())-len(v.Model.LogEntries) {
		t.Errorf("the flow holds %d documents of %d", len(v.Flow.Documents), len(v.Model.Documents()))
	}
	if !reflect.DeepEqual(Columns[0], ResearchColumn) || Columns[len(Columns)-1] != SeedsColumn {
		t.Errorf("columns %v", Columns)
	}
}
