package trace_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/body"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

func meta(id string) workflow.Meta { return workflow.Meta{ID: workflow.ConceptID(id)} }

func deprecated(id string) workflow.Meta {
	m := meta(id)
	m.Header.Status = workflow.Deprecated
	return m
}

func revision(id, skill string, minute int, dispositions ...workflow.Disposition) workflow.LogEntry {
	e := workflow.LogEntry{Meta: meta(id), Skill: skill, Dispositions: dispositions}
	e.Header.Generated.At = time.Date(2026, 11, 26, 10, minute, 0, 0, time.UTC)
	return e
}

func disposed(source, item string) workflow.Disposition {
	return workflow.Disposition{Source: source, Item: item, Disposition: workflow.DispositionApplied, Rationale: "r"}
}

const (
	current   = workflow.ConceptID("research/current-aaaa")
	corrected = workflow.ConceptID("research/corrected-aaaa")
	critique  = workflow.ConceptID("critiques/round-aaaa")
)

// bundle holds answered and unanswered questions, dispositioned and open
// page corrections, findings, research corrections and notes.
func bundle() workflow.Model {
	return workflow.Model{
		Research: []workflow.Research{
			{Meta: meta(string(corrected)), Questions: []workflow.Question{{ID: "old", Text: "Old?"}}},
			{Meta: meta(string(current)), Corrects: []workflow.ConceptID{corrected},
				Questions:       []workflow.Question{{ID: "answered", Text: "A?"}, {ID: "superseded-answer", Text: "B?"}, {ID: "unanswered", Text: "C?"}},
				PageCorrections: []workflow.PageCorrection{{ID: "p1", Page: "plan"}, {ID: "p2", Page: "other skill"}, {ID: "p3", Page: "other source"}}},
			{Meta: deprecated("research/retired-aaaa"), Questions: []workflow.Question{{ID: "gone", Text: "Gone?"}},
				Corrects: []workflow.ConceptID{corrected}},
		},
		Decisions: []workflow.Decision{
			{Meta: meta("decisions/a-aaaa"), Answers: []workflow.Answer{{Research: current, Question: "answered"}, {Research: corrected, Question: "old"}}},
			{Meta: meta("decisions/b-aaaa"), Answers: []workflow.Answer{{Research: current, Question: "answered"}}, DependsOn: []workflow.ConceptID{"decisions/a-aaaa"}},
			{Meta: deprecated("decisions/c-aaaa"), Answers: []workflow.Answer{{Research: current, Question: "superseded-answer"}}},
		},
		Critiques: []workflow.Critique{{Meta: meta(string(critique)), Findings: []workflow.Finding{{ID: "f1"}, {ID: "f2"}}}},
		LogEntries: []workflow.LogEntry{
			revision("log/2026-11-26-revising-plan-late", "revising-plan", 30,
				disposed(string(current), "p1"),
				disposed(string(critique), "f1"),
				disposed("plan.md:4", "FIXME: one two"),
			),
			revision("log/2026-11-26-revising-plan-early", "revising-plan", 10,
				disposed(string(current), "the restated cap"),
				disposed(string(current), "p1"),
				disposed("decisions/a-aaaa.md:9", "FIXME: in a decision"),
			),
			revision("log/2026-11-26-settling-questions-aaaa", "settling-questions", 20, disposed(string(current), "p2")),
			revision("log/2026-11-26-revising-plan-other", "revising-plan", 40, disposed(string(corrected), "p3"), disposed(string(critique)+"x", "f2")),
		},
	}
}

func TestQuestionsWithoutAnAnsweringDecisionAreOpen(t *testing.T) {
	got := trace.Questions(bundle())
	want := []trace.Question{
		{Research: current, Question: workflow.Question{ID: "answered", Text: "A?"}, AnsweredBy: []workflow.ConceptID{"decisions/a-aaaa", "decisions/b-aaaa"}},
		{Research: current, Question: workflow.Question{ID: "superseded-answer", Text: "B?"}},
		{Research: current, Question: workflow.Question{ID: "unanswered", Text: "C?"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("questions\n got %+v\nwant %+v", got, want)
	}
	var open []string
	for _, q := range trace.Waiting(got) {
		open = append(open, q.Question.ID)
	}
	if !reflect.DeepEqual(open, []string{"superseded-answer", "unanswered"}) {
		t.Errorf("open questions %v", open)
	}
}

func TestPageCorrectionsWithoutADispositionAreOpen(t *testing.T) {
	got := trace.PageCorrections(bundle())
	if len(got) != 3 {
		t.Fatalf("corrections %+v", got)
	}
	var logs []workflow.ConceptID
	for _, r := range got[0].Records {
		logs = append(logs, r.Log)
	}
	if want := []workflow.ConceptID{"log/2026-11-26-revising-plan-early", "log/2026-11-26-revising-plan-late"}; !reflect.DeepEqual(logs, want) {
		t.Errorf("records of p1 %v, want %v, oldest first", logs, want)
	}
	var open []string
	for _, c := range trace.Waiting(got) {
		open = append(open, c.Correction.ID)
	}
	// p2 has a disposition from another skill and p3 one with another source.
	if !reflect.DeepEqual(open, []string{"p2", "p3"}) {
		t.Errorf("open corrections %v", open)
	}
}

func TestFindingsWithoutADispositionAreOpen(t *testing.T) {
	got := trace.Findings(bundle())
	if len(got) != 2 || got[0].Open() || !got[1].Open() || got[0].Critique != critique || got[0].Finding.ID != "f1" {
		t.Errorf("findings %+v", got)
	}
}

func TestResearchCorrections(t *testing.T) {
	got := trace.ResearchCorrections(bundle())
	if len(got) != 2 {
		t.Fatalf("corrections %+v", got)
	}
	if got[0].Research != current || len(got[0].Records) != 1 || got[0].Records[0].Disposition.Item != "the restated cap" {
		t.Errorf("the correction of the current research %+v, want only the disposition that is not a page correction", got[0])
	}
	if got[1].Research != "research/retired-aaaa" || !got[1].Open() {
		t.Errorf("the correction of the retired research %+v, want open", got[1])
	}
}

func TestNotesAreDispositionedByTheirQuotedText(t *testing.T) {
	notes := []body.Note{
		{Path: "plan.md", Line: 4, Text: "FIXME: one\n  two"},
		{Path: "plan.md", Line: 9, Text: "FIXME: still open"},
		{Path: "decisions/a-aaaa.md", Line: 12, Text: "FIXME: in a decision"},
		{Path: "research/current-aaaa.md", Line: 3, Text: "FIXME: open in research"},
		{Path: "critiques/round-aaaa.md", Line: 3, Text: "FIXME: open in a critique"},
	}
	got := trace.Notes(bundle(), notes)
	type summary struct {
		line  int
		open  bool
		stays bool
	}
	var have []summary
	for _, n := range got {
		have = append(have, summary{n.Note.Line, n.Open(), n.Stays})
	}
	want := []summary{{4, false, false}, {9, true, false}, {12, false, true}, {3, true, true}, {3, true, true}}
	if !reflect.DeepEqual(have, want) {
		t.Errorf("notes %+v, want %+v", have, want)
	}
	if got := trace.Notes(bundle(), nil); got != nil {
		t.Errorf("notes %+v, want none", got)
	}
}

func TestCriteria(t *testing.T) {
	m := workflow.Model{Plan: &workflow.Plan{SuccessCriteria: []workflow.SuccessCriterion{{ID: "s1"}, {ID: "s2"}}}}
	if got := trace.Criteria(m); len(got) != 2 || got[0].CloseOut != nil || got[1].CloseOut != nil {
		t.Errorf("criteria before close-out %+v", got)
	}
	m.CloseOut = &workflow.CloseOut{Criteria: []workflow.CloseOutCriterion{
		{Criterion: "c1", SuccessCriterion: "s2", Status: workflow.CriterionMet},
		{Criterion: "c2", SuccessCriterion: "s2", Status: workflow.CriterionGated},
	}}
	got := trace.Criteria(m)
	if len(got[0].CloseOut) != 0 || len(got[1].CloseOut) != 2 || got[1].CloseOut[1].Criterion != "c2" {
		t.Errorf("criteria %+v", got)
	}
	if got := trace.Criteria(workflow.Model{}); got != nil {
		t.Errorf("criteria without a plan %+v", got)
	}
}

func TestDecisions(t *testing.T) {
	m := bundle()
	m.WorkItems = []workflow.WorkItem{
		{Meta: meta("work/x-aaaa"), Decisions: []workflow.ConceptID{"decisions/a-aaaa"}},
		{Meta: meta("work/y-aaaa"), WaitsOn: []workflow.ConceptID{"decisions/a-aaaa"}, Decisions: []workflow.ConceptID{"decisions/b-aaaa"}},
	}
	m.ImplementationNotes = []workflow.ImplementationNotes{{Meta: meta("implementation/x-aaaa/notes"), DecisionNotes: []workflow.DecisionNote{
		{Decision: "decisions/a-aaaa", Location: "a.go"}, {Decision: "decisions/a-aaaa", Location: "b.go"},
	}}}
	m.InlineComments = []workflow.InlineComment{{Meta: meta("deliveries/x-aaaa/comments/k"), Decision: "decisions/a-aaaa"}, {Meta: meta("deliveries/x-aaaa/comments/n")}}
	got := trace.Decisions(m)
	want := []trace.Decision{
		{Decision: "decisions/a-aaaa", Applied: []workflow.ConceptID{"work/x-aaaa"}, Awaited: []workflow.ConceptID{"work/y-aaaa"},
			Dependents: []workflow.ConceptID{"decisions/b-aaaa"}, Notes: []workflow.ConceptID{"implementation/x-aaaa/notes"}, Comments: []workflow.ConceptID{"deliveries/x-aaaa/comments/k"}},
		{Decision: "decisions/b-aaaa", Applied: []workflow.ConceptID{"work/y-aaaa"}},
		{Decision: "decisions/c-aaaa"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("decisions\n got %+v\nwant %+v", got, want)
	}
}
