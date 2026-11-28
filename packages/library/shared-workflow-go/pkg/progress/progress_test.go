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
	if got.Notes != nil || got.Verdict != nil || got.CommitMessages != nil || got.PullRequest != nil || got.Comments != nil {
		t.Errorf("progress %+v", got)
	}
	if got.Stage() != progress.Defined {
		t.Errorf("stage %q", got.Stage())
	}
}

func TestOfCollectsEveryDocument(t *testing.T) {
	model := workflow.Model{
		ImplementationNotes: []workflow.ImplementationNotes{{Meta: meta("implementation/a/notes", 1), Work: work, Branch: "old"}, {Meta: meta("implementation/b/notes", 2), Work: work, Branch: "new"}},
		CommitMessages: []workflow.CommitMessage{
			{Meta: meta("deliveries/a/commit-messages/ship", 1), Work: work, Follows: "deliveries/a/commit-messages/rename"},
			{Meta: meta("deliveries/b/commit-messages/other", 1), Work: "work/other"},
			{Meta: meta("deliveries/a/commit-messages/rename", 2), Work: work, Paths: []string{"a.go"}},
		},
		PullRequests: []workflow.PullRequest{{Meta: meta("deliveries/a/pull-request", 1), Work: work, Base: "old"}, {Meta: meta("deliveries/b/pull-request", 3), Work: work, Base: "new"}},
		InlineComments: []workflow.InlineComment{
			{Meta: meta("k1", 0), Work: work, Marker: "M1"},
			{Meta: meta("k2", 0), Work: "work/other", Marker: "M2"},
			{Meta: meta("k3", 0), Work: work, Marker: "M3"},
		},
	}
	got := progress.Of(model, item())
	if got.Work.ID != work || got.Notes.Branch != "new" || got.PullRequest.Base != "new" {
		t.Errorf("progress %+v", got)
	}
	var order []workflow.ConceptID
	for _, c := range got.CommitMessages {
		order = append(order, c.ID)
	}
	if !reflect.DeepEqual(order, []workflow.ConceptID{"deliveries/a/commit-messages/rename", "deliveries/a/commit-messages/ship"}) {
		t.Errorf("commit messages %v", order)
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
		effective progress.Outcome
	}{
		{"a failed and a blocked criterion that a decision accepts", []workflow.Decision{accepting("decisions/a", "c2", "c3")}, map[string]workflow.ConceptID{"c2": "decisions/a", "c3": "decisions/a"}, progress.Failed},
		{"every failed and blocked criterion accepted, one without a result", []workflow.Decision{accepting("decisions/a", "c2", "c3", "c4")}, map[string]workflow.ConceptID{"c2": "decisions/a", "c3": "decisions/a", "c4": "decisions/a"}, progress.Incomplete},
		{"a passing or uncovered criterion that a decision names", []workflow.Decision{accepting("decisions/a", "c1", "c5")}, map[string]workflow.ConceptID{}, progress.Failed},
		{"the first decision by concept ID", []workflow.Decision{accepting("decisions/a", "c4"), accepting("decisions/b", "c2", "c4")}, map[string]workflow.ConceptID{"c2": "decisions/b", "c4": "decisions/a"}, progress.Failed},
		{"a decision that is deprecated, not settled, not verified by a person or about other work", []workflow.Decision{deprecated, open, unverified, other}, map[string]workflow.ConceptID{}, progress.Failed},
		{"no decision", nil, map[string]workflow.ConceptID{}, progress.Failed},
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
			proof := got.Proof(progress.Current{})
			if got.Criteria[1].Outcome != workflow.Fail || got.Stage() != progress.Failing || proof.Outcome != progress.Failed {
				t.Errorf("an acceptance changed the outcome %q, the stage %q or the proof %q", got.Criteria[1].Outcome, got.Stage(), proof.Outcome)
			}
			if proof.Effective != tt.effective || proof.Accepted() {
				t.Errorf("effective %q, accepted %v, want %q and not accepted", proof.Effective, proof.Accepted(), tt.effective)
			}
		})
	}
}

func TestStandingOf(t *testing.T) {
	deprecatedOpen := accepting("decisions/a")
	deprecatedOpen.Header.Status, deprecatedOpen.State = workflow.Deprecated, workflow.Open
	paused := accepting("decisions/b")
	paused.State, paused.Header.Verified = workflow.Paused, nil
	unverified := accepting("decisions/c")
	unverified.Header.Verified = []workflow.Event{{By: "tester/1.0.0"}}
	tests := []struct {
		name     string
		decision workflow.Decision
		want     progress.Standing
	}{
		{"settled, current and verified by a person", accepting("decisions/d"), progress.InForce},
		{"deprecated before not settled", deprecatedOpen, progress.Deprecated},
		{"not settled before not verified", paused, progress.NotSettled},
		{"verified by a producer only", unverified, progress.NotVerified},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := progress.StandingOf(tt.decision); got != tt.want {
				t.Errorf("standing %q, want %q", got, tt.want)
			}
		})
	}
}

// acceptanceCase is one case of the acceptance axis: the results of an
// independent verdict hashed with git on the criteria c1 to c3, the decisions
// of the bundle and the hash the caller gives.
type acceptanceCase struct {
	name      string
	source    workflow.CheckSource
	results   []workflow.Result
	decisions []workflow.Decision
	current   progress.Current
	outcome   progress.Outcome
	effective progress.Outcome
	accepted  bool
	proven    bool
	done      bool
	by        map[string]workflow.ConceptID
	withdrawn map[string][]progress.Withdrawal
}

// TestTheAcceptanceAxis covers each case of the accepted state: the verdict
// outcome stays as the verdict gives it, the effective outcome counts the
// acceptances in force, an accepted verdict is never proven, an independent
// accepted verdict is done, and the stage does not change.
func TestTheAcceptanceAxis(t *testing.T) {
	blocked := func(c string) workflow.Result { return workflow.Result{Criterion: c, Outcome: workflow.Blocked} }
	superseded := accepting("decisions/latency-first", "c3")
	superseded.Header.Status = workflow.Deprecated
	unsettled := accepting("decisions/open", "c2")
	unsettled.State = workflow.Open
	unverified := accepting("decisions/unverified", "c2")
	unverified.Header.Verified = nil
	twice := accepting("decisions/twice", "c3", "c3")
	twice.Header.Status = workflow.Deprecated
	worktree := progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: treeHash}
	none := map[string][]progress.Withdrawal{}
	tests := []acceptanceCase{
		{name: "every result passes", results: []workflow.Result{pass("c1"), pass("c2"), pass("c3")}, current: worktree,
			outcome: progress.Passed, effective: progress.Passed, proven: true, done: true, by: map[string]workflow.ConceptID{}, withdrawn: none},
		{name: "a failed criterion accepted in force", results: []workflow.Result{pass("c1"), failed("c2"), pass("c3")}, decisions: []workflow.Decision{accepting("decisions/latency-kept", "c2")}, current: worktree,
			outcome: progress.Failed, effective: progress.Passed, accepted: true, done: true, by: map[string]workflow.ConceptID{"c2": "decisions/latency-kept"}, withdrawn: none},
		{name: "a blocked criterion accepted in force", results: []workflow.Result{pass("c1"), blocked("c2"), pass("c3")}, decisions: []workflow.Decision{accepting("decisions/latency-kept", "c2")}, current: worktree,
			outcome: progress.Failed, effective: progress.Passed, accepted: true, done: true, by: map[string]workflow.ConceptID{"c2": "decisions/latency-kept"}, withdrawn: none},
		{name: "an accepted and a failed criterion", results: []workflow.Result{pass("c1"), failed("c2"), failed("c3")}, decisions: []workflow.Decision{accepting("decisions/latency-kept", "c2")},
			outcome: progress.Failed, effective: progress.Failed, by: map[string]workflow.ConceptID{"c2": "decisions/latency-kept"}, withdrawn: none},
		{name: "an accepted criterion and one without a result", results: []workflow.Result{pass("c1"), failed("c2")}, decisions: []workflow.Decision{accepting("decisions/latency-kept", "c2")},
			outcome: progress.Failed, effective: progress.Incomplete, by: map[string]workflow.ConceptID{"c2": "decisions/latency-kept"}, withdrawn: none},
		{name: "a blocked criterion whose accepting decision is deprecated", results: []workflow.Result{pass("c1"), pass("c2"), blocked("c3")}, decisions: []workflow.Decision{superseded},
			outcome: progress.Failed, effective: progress.Failed, by: map[string]workflow.ConceptID{}, withdrawn: map[string][]progress.Withdrawal{"c3": {{Decision: "decisions/latency-first", Standing: progress.Deprecated}}}},
		{name: "acceptances on decisions not settled and not verified", results: []workflow.Result{pass("c1"), failed("c2"), pass("c3")}, decisions: []workflow.Decision{unsettled, unverified},
			outcome: progress.Failed, effective: progress.Failed, by: map[string]workflow.ConceptID{}, withdrawn: map[string][]progress.Withdrawal{"c2": {{Decision: "decisions/open", Standing: progress.NotSettled}, {Decision: "decisions/unverified", Standing: progress.NotVerified}}}},
		{name: "a deprecated decision that names a criterion twice", results: []workflow.Result{pass("c1"), pass("c2"), blocked("c3")}, decisions: []workflow.Decision{twice},
			outcome: progress.Failed, effective: progress.Failed, by: map[string]workflow.ConceptID{}, withdrawn: map[string][]progress.Withdrawal{"c3": {{Decision: "decisions/twice", Standing: progress.Deprecated}}}},
		{name: "an acceptance in force beside a withdrawn one", results: []workflow.Result{pass("c1"), pass("c2"), blocked("c3")}, decisions: []workflow.Decision{superseded, accepting("decisions/latency-kept", "c3")},
			outcome: progress.Failed, effective: progress.Passed, accepted: true, done: true, by: map[string]workflow.ConceptID{"c3": "decisions/latency-kept"}, withdrawn: map[string][]progress.Withdrawal{"c3": {{Decision: "decisions/latency-first", Standing: progress.Deprecated}}}},
		{name: "an acceptance of a passing criterion has no effect", results: []workflow.Result{pass("c1"), pass("c2"), pass("c3")}, decisions: []workflow.Decision{accepting("decisions/latency-kept", "c2"), superseded}, current: worktree,
			outcome: progress.Passed, effective: progress.Passed, proven: true, done: true, by: map[string]workflow.ConceptID{}, withdrawn: none},
		{name: "an accepted self-checked verdict", source: workflow.SelfCheck, results: []workflow.Result{pass("c1"), failed("c2"), pass("c3")}, decisions: []workflow.Decision{accepting("decisions/latency-kept", "c2")}, current: worktree,
			outcome: progress.Failed, effective: progress.Passed, accepted: true, by: map[string]workflow.ConceptID{"c2": "decisions/latency-kept"}, withdrawn: none},
		{name: "an accepted verdict whose worktree changed", results: []workflow.Result{pass("c1"), failed("c2"), pass("c3")}, decisions: []workflow.Decision{accepting("decisions/latency-kept", "c2")}, current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: otherHash},
			outcome: progress.Failed, effective: progress.Passed, accepted: true, done: true, by: map[string]workflow.ConceptID{"c2": "decisions/latency-kept"}, withdrawn: none},
		{name: "an accepted verdict whose change matches", results: []workflow.Result{pass("c1"), failed("c2"), pass("c3")}, decisions: []workflow.Decision{accepting("decisions/latency-kept", "c2")}, current: progress.Current{Target: progress.Change, Method: workflow.HashGit, Hash: changeHash},
			outcome: progress.Failed, effective: progress.Passed, accepted: true, done: true, by: map[string]workflow.ConceptID{"c2": "decisions/latency-kept"}, withdrawn: none},
		{name: "a failed result for an id the item lacks is never accepted", results: []workflow.Result{pass("c1"), pass("c2"), pass("c3"), failed("c9")}, decisions: []workflow.Decision{accepting("decisions/latency-kept", "c9")},
			outcome: progress.Failed, effective: progress.Failed, by: map[string]workflow.ConceptID{}, withdrawn: none},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkAcceptance(t, tt) })
	}
}

func checkAcceptance(t *testing.T, tt acceptanceCase) {
	t.Helper()
	source := tt.source
	if source == "" {
		source = workflow.Independent
	}
	got := progress.Of(workflow.Model{Decisions: tt.decisions, Verdicts: []workflow.Verdict{hashed(source, workflow.HashGit, tt.results...)}}, item("c1", "c2", "c3"))
	proof := got.Proof(tt.current)
	if proof.Outcome != tt.outcome || proof.Effective != tt.effective || proof.Accepted() != tt.accepted {
		t.Errorf("outcome %q, effective %q, accepted %v; want %q, %q, %v", proof.Outcome, proof.Effective, proof.Accepted(), tt.outcome, tt.effective, tt.accepted)
	}
	if proof.Proven() != tt.proven || proof.Done() != tt.done {
		t.Errorf("proven %v, done %v; want %v, %v", proof.Proven(), proof.Done(), tt.proven, tt.done)
	}
	by, withdrawn := map[string]workflow.ConceptID{}, map[string][]progress.Withdrawal{}
	for _, c := range got.Criteria {
		if c.Accepted() {
			by[c.Criterion.ID] = c.AcceptedBy
		}
		if c.Withdrawn != nil {
			withdrawn[c.Criterion.ID] = c.Withdrawn
		}
	}
	if !reflect.DeepEqual(by, tt.by) || !reflect.DeepEqual(withdrawn, tt.withdrawn) {
		t.Errorf("accepted by %v, withdrawn %v; want %v, %v", by, withdrawn, tt.by, tt.withdrawn)
	}
	wantStage := progress.Validated
	for _, c := range got.Criteria {
		if c.Outcome != workflow.Pass {
			wantStage = progress.Failing
		}
	}
	if got.Stage() != wantStage {
		t.Errorf("stage %q, want %q", got.Stage(), wantStage)
	}
}
