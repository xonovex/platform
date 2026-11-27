package progress_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

const work = workflow.ConceptID("work/w-aaaa")

func meta(id string, minute int) workflow.Meta {
	m := workflow.Meta{ID: workflow.ConceptID(id)}
	m.Header.Generated.At = time.Date(2026, 10, 20, 10, minute, 0, 0, time.UTC)
	return m
}

func verdict(id string, minute int, results ...workflow.Result) workflow.Verdict {
	return workflow.Verdict{Meta: meta(id, minute), Work: work, Results: results}
}

func pass(criterion string) workflow.Result {
	return workflow.Result{Criterion: criterion, Outcome: workflow.Pass, Evidence: criterion + " ok"}
}

func item(criteria ...string) workflow.WorkItem {
	w := workflow.WorkItem{Meta: workflow.Meta{ID: work}}
	for _, c := range criteria {
		w.Criteria = append(w.Criteria, workflow.Criterion{ID: c, Text: "text " + c})
	}
	return w
}

func TestStage(t *testing.T) {
	notes := []workflow.ImplementationNotes{{Meta: meta("n", 0), Work: work}}
	pullRequest := []workflow.PullRequest{{Meta: meta("p", 0), Work: work}}
	tests := []struct {
		name  string
		model workflow.Model
		work  workflow.WorkItem
		want  progress.Stage
	}{
		{"nothing", workflow.Model{}, item("c1"), progress.Defined},
		{"notes", workflow.Model{ImplementationNotes: notes}, item("c1"), progress.Implemented},
		{"every criterion passes", workflow.Model{Verdicts: []workflow.Verdict{verdict("v", 0, pass("c1"), pass("c2"))}}, item("c1", "c2"), progress.Validated},
		{"a failing criterion", workflow.Model{Verdicts: []workflow.Verdict{verdict("v", 0, pass("c1"), workflow.Result{Criterion: "c2", Outcome: workflow.Fail})}}, item("c1", "c2"), progress.Failing},
		{"a blocked criterion", workflow.Model{Verdicts: []workflow.Verdict{verdict("v", 0, pass("c1"), workflow.Result{Criterion: "c2", Outcome: workflow.Blocked})}}, item("c1", "c2"), progress.Failing},
		{"a criterion the verdict does not cover", workflow.Model{Verdicts: []workflow.Verdict{verdict("v", 0, pass("c1"))}}, item("c1", "c2"), progress.Failing},
		{"a verdict for an item without criteria", workflow.Model{Verdicts: []workflow.Verdict{verdict("v", 0)}}, item(), progress.Validated},
		{"a verdict beats notes", workflow.Model{ImplementationNotes: notes, Verdicts: []workflow.Verdict{verdict("v", 0, pass("c1"))}}, item("c1"), progress.Validated},
		{"delivery beats a failing verdict", workflow.Model{PullRequests: pullRequest, Verdicts: []workflow.Verdict{verdict("v", 0)}}, item("c1"), progress.DeliveryPrepared},
		{"delivery alone", workflow.Model{PullRequests: pullRequest}, item(), progress.DeliveryPrepared},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := progress.Of(tt.model, tt.work).Stage(); got != tt.want {
				t.Errorf("stage %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOfChoosesTheLatestVerdict(t *testing.T) {
	failed := workflow.Result{Criterion: "c1", Outcome: workflow.Fail, Evidence: "broke"}
	tests := []struct {
		name     string
		verdicts []workflow.Verdict
		want     workflow.ConceptID
		outcome  workflow.Outcome
	}{
		{"by generated.at, whatever the order", []workflow.Verdict{verdict("verdicts/b", 5, pass("c1")), verdict("verdicts/a", 1, failed), verdict("verdicts/c", 3, failed)}, "verdicts/b", workflow.Pass},
		{"an earlier verdict listed last", []workflow.Verdict{verdict("verdicts/a", 9, failed), verdict("verdicts/b", 2, pass("c1"))}, "verdicts/a", workflow.Fail},
		{"equal instants go to the last ID", []workflow.Verdict{verdict("verdicts/a", 4, failed), verdict("verdicts/c", 4, pass("c1")), verdict("verdicts/b", 4, failed)}, "verdicts/c", workflow.Pass},
		{"equal instants, the last ID listed first", []workflow.Verdict{verdict("verdicts/z", 4, pass("c1")), verdict("verdicts/y", 4, failed)}, "verdicts/z", workflow.Pass},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := progress.Of(workflow.Model{Verdicts: tt.verdicts}, item("c1"))
			if got.Verdict == nil || got.Verdict.ID != tt.want {
				t.Fatalf("verdict %+v, want %s", got.Verdict, tt.want)
			}
			if got.Criteria[0].Outcome != tt.outcome {
				t.Errorf("outcome %q, want %q", got.Criteria[0].Outcome, tt.outcome)
			}
		})
	}
}

func TestOfIgnoresOtherWorkItems(t *testing.T) {
	other := verdict("verdicts/other", 9, pass("c1"))
	other.Work = "work/other"
	model := workflow.Model{
		Verdicts:            []workflow.Verdict{other},
		ImplementationNotes: []workflow.ImplementationNotes{{Meta: meta("n", 0), Work: "work/other"}},
		CommitMessages:      []workflow.CommitMessage{{Meta: meta("c", 0), Work: "work/other"}},
		PullRequests:        []workflow.PullRequest{{Meta: meta("p", 0), Work: "work/other"}},
		InlineComments:      []workflow.InlineComment{{Meta: meta("k", 0), Work: "work/other"}},
	}
	got := progress.Of(model, item("c1"))
	if got.Notes != nil || got.Verdict != nil || got.CommitMessage != nil || got.PullRequest != nil || got.Comments != nil {
		t.Errorf("progress %+v", got)
	}
	if got.Stage() != progress.Defined {
		t.Errorf("stage %q", got.Stage())
	}
}

func TestOfCollectsEveryDocument(t *testing.T) {
	model := workflow.Model{
		ImplementationNotes: []workflow.ImplementationNotes{{Meta: meta("implementation/a/notes", 1), Work: work, Branch: "old"}, {Meta: meta("implementation/b/notes", 2), Work: work, Branch: "new"}},
		CommitMessages:      []workflow.CommitMessage{{Meta: meta("deliveries/a/commit-message", 2), Work: work, Branch: "new"}, {Meta: meta("deliveries/b/commit-message", 1), Work: work, Branch: "old"}},
		PullRequests:        []workflow.PullRequest{{Meta: meta("deliveries/a/pull-request", 1), Work: work, Base: "old"}, {Meta: meta("deliveries/b/pull-request", 3), Work: work, Base: "new"}},
		InlineComments: []workflow.InlineComment{
			{Meta: meta("k1", 0), Work: work, Marker: "M1"},
			{Meta: meta("k2", 0), Work: "work/other", Marker: "M2"},
			{Meta: meta("k3", 0), Work: work, Marker: "M3"},
		},
	}
	got := progress.Of(model, item())
	if got.Work.ID != work || got.Notes.Branch != "new" || got.CommitMessage.Branch != "new" || got.PullRequest.Base != "new" {
		t.Errorf("progress %+v", got)
	}
	var markers []string
	for _, c := range got.Comments {
		markers = append(markers, c.Marker)
	}
	if !reflect.DeepEqual(markers, []string{"M1", "M3"}) {
		t.Errorf("comments %v", markers)
	}
	if got.Criteria != nil {
		t.Errorf("criteria %v", got.Criteria)
	}
}

func TestOfReturnsCopies(t *testing.T) {
	model := workflow.Model{Verdicts: []workflow.Verdict{verdict("v", 0, pass("c1"))}}
	got := progress.Of(model, item("c1"))
	got.Verdict.WorktreeHash = "changed"
	if model.Verdicts[0].WorktreeHash != "" {
		t.Error("the model changed")
	}
}

func TestCriteriaPairWithResults(t *testing.T) {
	model := workflow.Model{Verdicts: []workflow.Verdict{verdict("v", 0, pass("c2"), pass("c2"), pass("other"))}}
	got := progress.Of(model, item("c1", "c2"))
	want := []progress.Criterion{
		{Criterion: workflow.Criterion{ID: "c1", Text: "text c1"}},
		{Criterion: workflow.Criterion{ID: "c2", Text: "text c2"}, Outcome: workflow.Pass, Evidence: "c2 ok"},
	}
	if !reflect.DeepEqual(got.Criteria, want) {
		t.Errorf("criteria %+v, want %+v", got.Criteria, want)
	}
}

// accepting is a decision that accepts criteria of the work item: settled and
// verified by a person unless the test changes it.
func accepting(id string, criteria ...string) workflow.Decision {
	d := workflow.Decision{Meta: meta(id, 0), State: workflow.Settled}
	d.Header.Verified = []workflow.Event{{By: "tester/1.0.0"}, {By: "human:dana"}}
	for _, c := range criteria {
		d.Accepts = append(d.Accepts, workflow.Acceptance{Work: work, Criterion: c})
	}
	return d
}

func TestAcceptedCriteria(t *testing.T) {
	failed := func(c string) workflow.Result { return workflow.Result{Criterion: c, Outcome: workflow.Fail} }
	blocked := workflow.Result{Criterion: "c3", Outcome: workflow.Blocked}
	results := verdict("verdicts/v", 0, pass("c1"), failed("c2"), blocked, failed("c4"))
	deprecated := accepting("decisions/d", "c2", "c3", "c4")
	deprecated.Header.Status = workflow.Deprecated
	open := accepting("decisions/e", "c2", "c3", "c4")
	open.State = workflow.Open
	unverified := accepting("decisions/f", "c2", "c3", "c4")
	unverified.Header.Verified = []workflow.Event{{By: "tester/1.0.0"}}
	other := accepting("decisions/g", "c2")
	other.Accepts[0].Work = "work/other"
	tests := []struct {
		name      string
		decisions []workflow.Decision
		want      map[string]workflow.ConceptID
	}{
		{"a failed and a blocked criterion that a decision accepts", []workflow.Decision{accepting("decisions/a", "c2", "c3")}, map[string]workflow.ConceptID{"c2": "decisions/a", "c3": "decisions/a"}},
		{"a passing or uncovered criterion that a decision names", []workflow.Decision{accepting("decisions/a", "c1", "c5")}, map[string]workflow.ConceptID{}},
		{"the first decision by concept ID", []workflow.Decision{accepting("decisions/a", "c4"), accepting("decisions/b", "c2", "c4")}, map[string]workflow.ConceptID{"c2": "decisions/b", "c4": "decisions/a"}},
		{"a decision that is deprecated, not settled, not verified by a person or about other work", []workflow.Decision{deprecated, open, unverified, other}, map[string]workflow.ConceptID{}},
		{"no decision", nil, map[string]workflow.ConceptID{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := progress.Of(workflow.Model{Decisions: tt.decisions, Verdicts: []workflow.Verdict{results}}, item("c1", "c2", "c3", "c4", "c5"))
			accepted := map[string]workflow.ConceptID{}
			for _, c := range got.Criteria {
				if c.Accepted() {
					accepted[c.Criterion.ID] = c.AcceptedBy
				}
			}
			if !reflect.DeepEqual(accepted, tt.want) {
				t.Errorf("accepted %v, want %v", accepted, tt.want)
			}
			if got.Criteria[1].Outcome != workflow.Fail || got.Stage() != progress.Failing || got.Proof(progress.Current{}).Outcome != progress.Failed {
				t.Errorf("an acceptance changed the outcome %q, the stage %q or the proof %q", got.Criteria[1].Outcome, got.Stage(), got.Proof(progress.Current{}).Outcome)
			}
		})
	}
}
