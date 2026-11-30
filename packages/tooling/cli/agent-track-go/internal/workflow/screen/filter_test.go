package screen

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/activity"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// valued are the values of the facet of a filter as "key word count".
func valued(t *testing.T, f *Filter, key string) []string {
	t.Helper()
	if f == nil {
		t.Fatal("the list has no filter")
	}
	for _, each := range f.Facets {
		if each.Key == key {
			var out []string
			for _, v := range each.Values {
				out = append(out, fmt.Sprintf("%s %s %d", v.Key, v.Text, v.Count))
			}
			return out
		}
	}
	t.Fatalf("the filter has no facet %s: %+v", key, f.Facets)
	return nil
}

func TestOnlyAListThatIsLongHasAFilter(t *testing.T) {
	state := facet{label: "State", order: []string{"to do", "done"}}
	size := facet{label: "Size of it"}
	same := facet{label: "Team"}
	rows := func(n int) [][]Trait {
		var out [][]Trait
		for i := range n {
			words := []string{"done", "to do", "On hold"}[i%3]
			out = append(out, []Trait{trait(state.label, words), trait(size.label, []string{"small", "large", "large", "medium", "medium"}[i%5]), trait(same.label, "web")})
		}
		return out
	}
	if got := newFilter("record", "records", []facet{state}, rows(findable)); got != nil {
		t.Errorf("a list of %d records has the filter %+v", findable, got)
	}
	got := newFilter("record", "records", []facet{state, size, same}, rows(findable+1))
	if want := (Filter{ID: "find", Label: "Find a record", Unit: "records", Total: 13, Empty: "No record matches the filter.", More: "Filter by state and size of it"}); got == nil || got.ID != want.ID || got.Label != want.Label || got.Unit != want.Unit || got.Total != want.Total || got.Empty != want.Empty || got.More != want.More {
		t.Fatalf("the filter is %+v", got)
	}
	// The values of the order come first, then the value of the most
	// records, then the word.
	if want := []string{"to-do to do 4", "done done 5", "on-hold On hold 4"}; !reflect.DeepEqual(valued(t, got, "state"), want) {
		t.Errorf("the states are %v", valued(t, got, "state"))
	}
	if want := []string{"large large 6", "medium medium 4", "small small 3"}; !reflect.DeepEqual(valued(t, got, "size-of-it"), want) {
		t.Errorf("the sizes are %v", valued(t, got, "size-of-it"))
	}
	// A facet that does not tell two records apart is left out.
	if len(got.Facets) != 2 || got.has(same.label) || !got.has(size.label) || (*Filter)(nil).has(size.label) {
		t.Errorf("the facets are %+v", got.Facets)
	}
	if got := newFilter("record", "records", []facet{same}, rows(findable+1)); got == nil || got.Facets != nil || got.More != "" {
		t.Errorf("the filter of records that no facet tells apart is %+v", got)
	}
	if got := trait("Size of it", "Not Settled"); got != (Trait{Facet: "size-of-it", Value: "not-settled", Text: "Not Settled"}) {
		t.Errorf("the trait is %+v", got)
	}
	lists := []List{{Groups: []ListGroup{{Rows: []ListRow{{Traits: rows(1)[0]}, {}}}, {Rows: []ListRow{{Traits: rows(2)[1]}}}}}, {Groups: ungrouped([]ListRow{{}})}}
	if got := traits(lists...); len(got) != 4 || !reflect.DeepEqual(got[0], rows(1)[0]) || got[1] != nil || !reflect.DeepEqual(got[2], rows(2)[1]) {
		t.Errorf("the traits of the lists are %+v", got)
	}
}

func TestTheDecisionsOfALongListAreFoundByWordsAndByState(t *testing.T) {
	page := build(t, large(t), "/decisions/").Body.(DecisionsSection)
	if got := page.Filter; got == nil || got.Label != "Find a decision" || got.Unit != "decisions" || got.Total != 60 || got.More != "Filter by state" {
		t.Fatalf("the filter is %+v", got)
	}
	if want := []string{"settled settled 39", "deprecated deprecated 21"}; !reflect.DeepEqual(valued(t, page.Filter, "state"), want) {
		t.Errorf("the states are %v", valued(t, page.Filter, "state"))
	}
	if got := page.Settled.List.Groups[0].Rows[0].Traits; !reflect.DeepEqual(got, []Trait{{"state", "settled", "settled"}}) {
		t.Errorf("a settled decision has the traits %+v", got)
	}
	if got := page.Deprecated.List.Groups[0].Rows[0].Traits; !reflect.DeepEqual(got, []Trait{{"state", "deprecated", "deprecated"}}) {
		t.Errorf("a deprecated decision has the traits %+v", got)
	}
	// A short list has no filter, and each of its records has its traits.
	short := build(t, refunds(t), "/decisions/").Body.(DecisionsSection)
	if short.Filter != nil || len(short.Open.Cards) == 0 {
		t.Fatalf("the short list has the filter %+v and %d cards", short.Filter, len(short.Open.Cards))
	}
	if got := short.Open.Cards[0].Traits; !reflect.DeepEqual(got, []Trait{{"state", "not-settled", "not settled"}}) {
		t.Errorf("a decision that is not settled has the traits %+v", got)
	}
}

func TestTheWorkItemsOfALongListAreFoundByStateAndByProof(t *testing.T) {
	work := build(t, large(t), "/work/").Body.(Work)
	if got := work.Filter; got == nil || got.Label != "Find a work item" || got.Unit != "work items" || got.Total != 17 {
		t.Fatalf("the filter of the work is %+v", got)
	}
	rows := 0
	for _, p := range work.Packages {
		for _, r := range p.Rows {
			rows++
			if len(r.Traits) != 1 || r.Traits[0] != trait("State", r.State.Text) {
				t.Errorf("the item %s in the state %q has the traits %+v", r.ID, r.State.Text, r.Traits)
			}
		}
	}
	if rows != work.Filter.Total {
		t.Errorf("%d rows for a filter of %d", rows, work.Filter.Total)
	}
	proof := build(t, large(t), "/verdicts/").Body.(ValidationSection)
	if got := proof.Filter; got == nil || got.Unit != "work items" || got.Total != len(proof.Rows) {
		t.Fatalf("the filter of the validation is %+v", got)
	}
	for _, r := range proof.Rows {
		if len(r.Traits) != 1 || r.Traits[0] != trait("Proof", r.Proof.Text) {
			t.Errorf("the item %s with the proof %q has the traits %+v", r.Item.Text, r.Proof.Text, r.Traits)
		}
	}
	if got := build(t, refunds(t), "/work/").Body.(Work); got.Filter != nil || got.Packages[1].Rows[0].Traits[0] != trait("State", "to validate") {
		t.Errorf("the short work list has the filter %+v and the traits %+v", got.Filter, got.Packages[1].Rows[0].Traits)
	}
	// The facets name their values in the order of the legend.
	if got := workStates().order; len(got) != len(itemStates) || got[0] != itemStates[0].word.Text {
		t.Errorf("the order of the states is %v", got)
	}
	if got := proofs().order; len(got) != len(proofWords) || got[0] != proofWords[0].word.Text {
		t.Errorf("the order of the proofs is %v", got)
	}
}

// ran are n runs of one day, the newest first, each of the skill that skill
// names for its place.
func ran(n int, skill func(i int) string) []activity.Entry {
	runs := make([]activity.Entry, n)
	for i := range runs {
		when := at(12, 23, 59-i)
		runs[i] = activity.Entry{Log: workflow.LogEntry{Meta: meta(fmt.Sprintf("log/%02d", n-i), "Run", agent, when), Skill: skill(i), Action: workflow.Creation}, By: provenance.ParseActor(agent), At: when}
	}
	return runs
}

func TestTheRunsOfALongLogAreFoundBySkillAndTheSummaryLeadsToTheFilter(t *testing.T) {
	names := []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf"}
	_, b := viewed(snapshot.View{Activity: ran(14, func(i int) string { return names[i%len(names)] })})
	page := siteOf(snapshot.Snapshot{At: now}).logSection(b).body.(LogSection)
	if got := page.Filter; got == nil || got.Label != "Find a run" || got.Unit != "runs" || got.Total != 14 || got.More != "Filter by skill" {
		t.Fatalf("the filter is %+v", got)
	}
	if got := valued(t, page.Filter, "skill"); len(got) != 7 || got[0] != "alpha alpha 2" || got[6] != "golf golf 2" {
		t.Errorf("the skills are %v", got)
	}
	if got := page.Days[0].List.Groups[0].Rows[1].Traits; !reflect.DeepEqual(got, []Trait{{"skill", "bravo", "bravo"}}) {
		t.Errorf("a run has the traits %+v", got)
	}
	// The key of a skill sets the filter; the key of the other skills names
	// no skill.
	keys := page.Summary.Bars[1].Rows
	if got := keys[0]; got.Label != (Value{Text: "alpha", Code: true, URL: "#find"}) || got.Sets != (Trait{"skill", "alpha", "alpha"}) {
		t.Errorf("the key of a skill is %+v", got)
	}
	if got := keys[len(keys)-1]; got.Label != text("2 other skills") || got.Sets != (Trait{}) {
		t.Errorf("the key of the other skills is %+v", got)
	}
	// The runs of one skill have no facet, and their key is no link.
	_, b = viewed(snapshot.View{Activity: ran(14, func(int) string { return "alpha" })})
	same := siteOf(snapshot.Snapshot{At: now}).logSection(b).body.(LogSection)
	if got := same.Summary.Bars[1].Rows[0]; same.Filter == nil || same.Filter.Facets != nil || got.Label != code("alpha") || got.Sets != (Trait{}) {
		t.Errorf("the log of one skill has the filter %+v and the key %+v", same.Filter, got)
	}
	// A short log has no filter, and its keys are no links.
	_, b = viewed(snapshot.View{Activity: ran(findable, func(i int) string { return names[i%len(names)] })})
	short := siteOf(snapshot.Snapshot{At: now}).logSection(b).body.(LogSection)
	if got := short.Summary.Bars[1].Rows[0]; short.Filter != nil || got.Label != code("alpha") || got.Sets != (Trait{}) {
		t.Errorf("the short log has the filter %+v and the key %+v", short.Filter, got)
	}
}

func TestTheFindingsOfALongListAreFoundByDispositionAndBySeverity(t *testing.T) {
	v := snapshot.View{Model: workflow.Model{Critiques: []workflow.Critique{{Meta: meta("critiques/one", "Round one", agent, at(9, 10, 0))}}}}
	severities := []workflow.Severity{workflow.SeverityHigh, workflow.SeverityMedium, workflow.SeverityLow, workflow.SeverityLow}
	for i := range 14 {
		f := trace.Finding{Critique: "critiques/one", Finding: workflow.Finding{ID: fmt.Sprintf("f%02d", i), Title: "Finding", Severity: severities[i%4], Confidence: "likely", Section: "Scope"}}
		if i%2 == 0 {
			f.Records = []trace.Record{{Log: "log/r1", Disposition: workflow.Disposition{Disposition: []workflow.DispositionKind{workflow.DispositionApplied, workflow.DispositionNotApplied}[i/2%2]}}}
		}
		v.Trace.Findings = append(v.Trace.Findings, f)
	}
	s, b := viewed(v)
	page := s.critiqueSection(b).body.(CritiqueSection)
	if got := page.Findings.Filter; got == nil || got.Label != "Find a finding" || got.Unit != "findings" || got.Total != 14 || got.More != "Filter by disposition and severity" {
		t.Fatalf("the filter is %+v", got)
	}
	if want := []string{"no-disposition no disposition 7", "not-applied not applied 3", "applied applied 4"}; !reflect.DeepEqual(valued(t, page.Findings.Filter, "disposition"), want) {
		t.Errorf("the dispositions are %v", valued(t, page.Findings.Filter, "disposition"))
	}
	if want := []string{"high high 4", "medium medium 4", "low low 6"}; !reflect.DeepEqual(valued(t, page.Findings.Filter, "severity"), want) {
		t.Errorf("the severities are %v", valued(t, page.Findings.Filter, "severity"))
	}
	if got := page.Applied.List.Groups[0].Rows[0].Traits; !reflect.DeepEqual(got, []Trait{{"disposition", "applied", "applied"}, {"severity", "high", "high"}}) {
		t.Errorf("an applied finding has the traits %+v", got)
	}
	if got := page.Findings.List.Groups[0].Rows[0].Traits[0]; got != (Trait{"disposition", "no-disposition", "no disposition"}) {
		t.Errorf("a finding without a disposition has the trait %+v", got)
	}
	file := s.critiqueFile(b, b.documents["critiques/one"], v.Model.Critiques[0]).body.(CritiqueFile)
	if got := file.Findings.Filter; got == nil || got.Total != 14 || len(got.Facets) != 2 {
		t.Errorf("the filter of the critique is %+v", got)
	}
	if got := file.Findings.List.Groups[0].Rows[0].Traits; len(got) != 2 || got[1] != (Trait{"severity", "high", "high"}) {
		t.Errorf("a finding of the critique has the traits %+v", got)
	}
	short, bundle := viewed(reviewed())
	if got := short.critiqueSection(bundle).body.(CritiqueSection).Findings.Filter; got != nil {
		t.Errorf("the short list has the filter %+v", got)
	}
}

func TestTheQuestionsOfALongListAreFoundByState(t *testing.T) {
	research := workflow.Research{Meta: meta("research/one", "One", agent, at(9, 10, 0))}
	v := snapshot.View{Model: workflow.Model{Research: []workflow.Research{research}}}
	for i := range 13 {
		q := trace.Question{Research: "research/one", Question: workflow.Question{ID: fmt.Sprintf("q%02d", i), Text: "Who?"}}
		if i < 4 {
			q.AnsweredBy = []workflow.ConceptID{"decisions/d"}
		}
		v.Trace.Questions = append(v.Trace.Questions, q)
	}
	v.Counts.Questions = 13
	s, b := viewed(v)
	page := s.researchSection(b).body.(ResearchSection)
	if got := page.Questions.Filter; got == nil || got.Label != "Find a question" || got.Unit != "questions" || got.Total != 13 || got.More != "Filter by state" {
		t.Fatalf("the filter is %+v", got)
	}
	if want := []string{"open open 9", "answered answered 4"}; !reflect.DeepEqual(valued(t, page.Questions.Filter, "state"), want) {
		t.Errorf("the states are %v", valued(t, page.Questions.Filter, "state"))
	}
	file := s.researchFile(b, b.documents["research/one"], research).body.(ResearchFile)
	if got := file.Questions.Filter; got == nil || got.Total != 13 {
		t.Errorf("the filter of the research file is %+v", got)
	}
	if got := file.Questions.List.Groups[0].Rows; got[0].Traits[0] != (Trait{"state", "answered", "answered"}) || got[12].Traits[0] != (Trait{"state", "open", "open"}) {
		t.Errorf("the traits of the questions are %+v and %+v", got[0].Traits, got[12].Traits)
	}
}

func TestALogEntryHasNoHistoryAndADocumentThatNoRunChangedSaysSo(t *testing.T) {
	s := refunds(t)
	entry := build(t, s, "/log/2026-11-15-validating-work-item-66cz").Body.(LogEntry)
	if entry.History != nil || entry.Unchanged != "" {
		t.Errorf("the log entry has the history %+v and says %q", entry.History, entry.Unchanged)
	}
	if note := build(t, s, "/notes/idea").Body.(Extension); note.History != nil || note.Unchanged != "No run changed this document." {
		t.Errorf("a document that no run changed has the history %+v and says %q", note.History, note.Unchanged)
	}
	if plan := build(t, s, "/plan").Body.(Plan); len(plan.History) == 0 || plan.Unchanged != "" {
		t.Errorf("a document that runs changed has %d runs and says %q", len(plan.History), plan.Unchanged)
	}
}
