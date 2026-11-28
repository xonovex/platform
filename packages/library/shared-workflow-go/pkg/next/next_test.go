package next_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"
)

const (
	work       = workflow.ConceptID("work/w-aaaa")
	dependency = workflow.ConceptID("work/d-aaaa")
	treeHash   = "1111111111111111111111111111111111111111"
	changeHash = "2222222222222222222222222222222222222222"
	otherHash  = "3333333333333333333333333333333333333333"
)

func meta(id workflow.ConceptID, minute int) workflow.Meta {
	m := workflow.Meta{ID: id}
	m.Header.Generated.At = time.Date(2026, 11, 26, 10, minute, 0, 0, time.UTC)
	return m
}

func item(id workflow.ConceptID) workflow.WorkItem {
	return workflow.WorkItem{
		Meta: meta(id, 0), Kind: workflow.Item, Readiness: workflow.Ready, Repository: "platform",
		Criteria: []workflow.Criterion{{ID: "c1", Verification: "go test"}, {ID: "c2", Verification: "go vet"}},
	}
}

func notes(of workflow.ConceptID) workflow.ImplementationNotes {
	return workflow.ImplementationNotes{Meta: meta("implementation/"+of+"/notes", 1), Work: of}
}

func result(criterion string, outcome workflow.Outcome) workflow.Result {
	return workflow.Result{Criterion: criterion, Outcome: outcome, Evidence: "seen"}
}

// verdict is a verdict on an item at minute 2, hashed with git.
func verdict(of workflow.ConceptID, source workflow.CheckSource, results ...workflow.Result) workflow.Verdict {
	return workflow.Verdict{
		Meta: meta("verdicts/"+of[len("work/"):], 2), Work: of, Source: source, Results: results,
		WorktreeHashMethod: workflow.HashGit, WorktreeHash: treeHash, ChangeHashMethod: workflow.HashGit, ChangeHash: changeHash,
	}
}

func passing(of workflow.ConceptID) workflow.Verdict {
	return verdict(of, workflow.Independent, result("c1", workflow.Pass), result("c2", workflow.Pass))
}

func unhashed(v workflow.Verdict) workflow.Verdict {
	v.WorktreeHashMethod, v.WorktreeHash, v.ChangeHashMethod, v.ChangeHash = workflow.HashNone, "", workflow.HashNone, ""
	return v
}

func commit(minute int) workflow.CommitMessage {
	return workflow.CommitMessage{Meta: meta("deliveries/w-aaaa/commit-messages/ship-aaaa", minute), Work: work}
}

func pullRequest(minute int, matches bool) workflow.PullRequest {
	return workflow.PullRequest{Meta: meta("deliveries/w-aaaa/pull-request", minute), Work: work, VerdictMatches: matches}
}

func git(target progress.Target, hash string) progress.Current {
	return progress.Current{Target: target, Method: workflow.HashGit, Hash: hash}
}

func with(edit func(*workflow.WorkItem)) workflow.WorkItem {
	w := item(work)
	edit(&w)
	return w
}

// TestItemFollowsThePreconditionsOfTheSkills covers c2 over in-memory
// bundles: each state of a work item and each unmet precondition.
func TestItemFollowsThePreconditionsOfTheSkills(t *testing.T) {
	blocked := func(proof progress.Proof) next.Next {
		return next.Next{Step: next.Wait, Reason: next.DependenciesNotDone, Blockers: []next.Blocker{{Work: dependency, Proof: proof}}}
	}
	dependsOn := with(func(w *workflow.WorkItem) { w.DependsOn = []workflow.ConceptID{dependency} })
	tests := []struct {
		name    string
		model   workflow.Model
		work    workflow.WorkItem
		current progress.Current
		want    next.Next
	}{
		{"a deprecated item", workflow.Model{}, with(func(w *workflow.WorkItem) { w.Header.Status = workflow.Deprecated }), progress.Current{},
			next.Next{Step: next.Nothing, Reason: next.Deprecated}},
		{"a work package file", workflow.Model{}, with(func(w *workflow.WorkItem) { w.Kind = workflow.WorkPackage }), progress.Current{},
			next.Next{Step: next.Nothing, Reason: next.PackageFile}},
		{"a ready item", workflow.Model{}, item(work), progress.Current{},
			next.Next{Step: next.ImplementWork, Reason: next.NotImplemented}},
		{"a criterion without verification", workflow.Model{}, with(func(w *workflow.WorkItem) { w.Criteria[1].Verification = "" }), progress.Current{},
			next.Next{Step: next.DefineWork, Reason: next.Unverifiable, Criteria: []string{"c2"}}},
		{"a waiting item", workflow.Model{}, with(func(w *workflow.WorkItem) {
			w.Readiness, w.WaitsOn = workflow.Waiting, []workflow.ConceptID{"decisions/a-aaaa", "decisions/b-aaaa"}
		}), progress.Current{},
			next.Next{Step: next.SettleQuestions, Reason: next.WaitsOnDecisions, Decisions: []workflow.ConceptID{"decisions/a-aaaa", "decisions/b-aaaa"}}},
		{"a dependency without a verdict", workflow.Model{WorkItems: []workflow.WorkItem{item(dependency)}}, dependsOn, progress.Current{},
			blocked(progress.Proof{Outcome: progress.Unvalidated, Effective: progress.Unvalidated, Freshness: progress.NotCheckable})},
		{"a dependency that is not in the bundle", workflow.Model{}, dependsOn, progress.Current{},
			blocked(progress.Proof{Outcome: progress.Unvalidated, Effective: progress.Unvalidated, Freshness: progress.NotCheckable})},
		{"a dependency with a self-checked verdict", workflow.Model{WorkItems: []workflow.WorkItem{item(dependency)},
			Verdicts: []workflow.Verdict{verdict(dependency, workflow.SelfCheck, result("c1", workflow.Pass), result("c2", workflow.Pass))}}, dependsOn, progress.Current{},
			blocked(progress.Proof{Source: workflow.SelfCheck, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.NotChecked})},
		{"a dependency with a failing verdict", workflow.Model{WorkItems: []workflow.WorkItem{item(dependency)},
			Verdicts: []workflow.Verdict{verdict(dependency, workflow.Independent, result("c1", workflow.Pass), result("c2", workflow.Blocked))}}, dependsOn, progress.Current{},
			blocked(progress.Proof{Source: workflow.Independent, Outcome: progress.Failed, Effective: progress.Failed, Freshness: progress.NotChecked})},
		{"a dependency with an incomplete verdict", workflow.Model{WorkItems: []workflow.WorkItem{item(dependency)},
			Verdicts: []workflow.Verdict{verdict(dependency, workflow.Independent, result("c1", workflow.Pass))}}, dependsOn, progress.Current{},
			blocked(progress.Proof{Source: workflow.Independent, Outcome: progress.Incomplete, Effective: progress.Incomplete, Freshness: progress.NotChecked})},
		{"a dependency with an independent passing verdict", workflow.Model{WorkItems: []workflow.WorkItem{item(dependency)},
			Verdicts: []workflow.Verdict{passing(dependency)}}, dependsOn, progress.Current{},
			next.Next{Step: next.ImplementWork, Reason: next.NotImplemented}},
		{"no repository", workflow.Model{}, with(func(w *workflow.WorkItem) { w.Repository = "" }), progress.Current{},
			next.Next{Step: next.DefineWork, Reason: next.NoRepository}},
		{"implemented", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}}, item(work), progress.Current{},
			next.Next{Step: next.ValidateWork, Reason: next.NotValidated}},
		{"implemented with a criterion without verification", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}},
			with(func(w *workflow.WorkItem) { w.Criteria[0].Verification = "" }), progress.Current{},
			next.Next{Step: next.DefineWork, Reason: next.Unverifiable, Criteria: []string{"c1"}}},
		{"implemented, waiting and blocked, which validation does not check", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}},
			with(func(w *workflow.WorkItem) {
				w.Readiness, w.WaitsOn, w.DependsOn = workflow.Waiting, []workflow.ConceptID{"decisions/a-aaaa"}, []workflow.ConceptID{dependency}
			}), progress.Current{},
			next.Next{Step: next.ValidateWork, Reason: next.NotValidated}},
		{"a failing verdict", workflow.Model{Verdicts: []workflow.Verdict{verdict(work, workflow.Independent,
			result("c1", workflow.Pass), result("c2", workflow.Fail), result("c9", workflow.Blocked), result("c9", workflow.Blocked), result("c8", workflow.Pass))}},
			item(work), progress.Current{},
			next.Next{Step: next.ImplementWork, Reason: next.VerdictFails, Criteria: []string{"c2", "c9"}}},
		{"a failing verdict on a blocked item", workflow.Model{Verdicts: []workflow.Verdict{verdict(work, workflow.SelfCheck, result("c1", workflow.Fail))}},
			dependsOn, progress.Current{},
			blocked(progress.Proof{Outcome: progress.Unvalidated, Effective: progress.Unvalidated, Freshness: progress.NotCheckable})},
		{"an incomplete verdict", workflow.Model{Verdicts: []workflow.Verdict{verdict(work, workflow.Independent, result("c1", workflow.Pass))}},
			item(work), progress.Current{},
			next.Next{Step: next.ValidateWork, Reason: next.VerdictIncomplete, Criteria: []string{"c2"}}},
		{"a self-checked passing verdict", workflow.Model{Verdicts: []workflow.Verdict{verdict(work, workflow.SelfCheck, result("c1", workflow.Pass), result("c2", workflow.Pass))}},
			item(work), git(progress.Worktree, treeHash),
			next.Next{Step: next.ValidateWork, Reason: next.SelfChecked}},
		{"a worktree that changed after the verdict", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{passing(work)}},
			item(work), git(progress.Worktree, otherHash),
			next.Next{Step: next.ValidateWork, Reason: next.WorkChanged}},
		{"an independent passing verdict", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{passing(work)}},
			item(work), git(progress.Worktree, treeHash),
			next.Next{Step: next.PrepareDelivery, Reason: next.VerdictPasses}},
		{"a passing verdict that was not checked", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{passing(work)}},
			item(work), progress.Current{},
			next.Next{Step: next.PrepareDelivery, Reason: next.VerdictPasses}},
		{"a passing verdict without notes", workflow.Model{Verdicts: []workflow.Verdict{passing(work)}},
			item(work), progress.Current{},
			next.Next{Step: next.ImplementWork, Reason: next.NotesMissing}},
		{"a passing verdict without notes on a waiting item", workflow.Model{Verdicts: []workflow.Verdict{passing(work)}},
			with(func(w *workflow.WorkItem) {
				w.Readiness, w.WaitsOn = workflow.Waiting, []workflow.ConceptID{"decisions/a-aaaa"}
			}), progress.Current{},
			next.Next{Step: next.SettleQuestions, Reason: next.WaitsOnDecisions, Decisions: []workflow.ConceptID{"decisions/a-aaaa"}}},
		{"a verdict newer than the delivery", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{passing(work)},
			CommitMessages: []workflow.CommitMessage{commit(1)}, PullRequests: []workflow.PullRequest{pullRequest(1, false)}},
			item(work), progress.Current{},
			next.Next{Step: next.PrepareDelivery, Reason: next.VerdictAfterDelivery}},
		{"a delivery that matched no verdict", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{passing(work)},
			CommitMessages: []workflow.CommitMessage{commit(3)}, PullRequests: []workflow.PullRequest{pullRequest(3, false)}},
			item(work), progress.Current{},
			next.Next{Step: next.ValidateWork, Reason: next.DeliveryUnmatched}},
		{"a prepared pull request", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{passing(work)},
			CommitMessages: []workflow.CommitMessage{commit(1)}, PullRequests: []workflow.PullRequest{pullRequest(3, true)}},
			item(work), git(progress.Worktree, treeHash),
			next.Next{Step: next.ApplyDelivery, Reason: next.DeliveryPrepared}},
		{"a prepared commit", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{passing(work)},
			CommitMessages: []workflow.CommitMessage{commit(3)}},
			item(work), progress.Current{},
			next.Next{Step: next.ApplyDelivery, Reason: next.DeliveryPrepared}},
		{"a delivered change", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{passing(work)},
			CommitMessages: []workflow.CommitMessage{commit(3)}},
			item(work), git(progress.Change, changeHash),
			next.Next{Step: next.Done, Reason: next.Delivered}},
		{"a delivered change that differs", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{passing(work)},
			CommitMessages: []workflow.CommitMessage{commit(3)}},
			item(work), git(progress.Change, otherHash),
			next.Next{Step: next.ValidateWork, Reason: next.WorkChanged}},
		{"work without version control, delivered", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{unhashed(passing(work))},
			CommitMessages: []workflow.CommitMessage{commit(3)}},
			item(work), git(progress.Worktree, treeHash),
			next.Next{Step: next.Done, Reason: next.NoVersionControl}},
		{"work without version control, not delivered", workflow.Model{ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, Verdicts: []workflow.Verdict{unhashed(passing(work))}},
			item(work), progress.Current{},
			next.Next{Step: next.PrepareDelivery, Reason: next.VerdictPasses}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := next.Item(tt.model, tt.work, tt.current); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("next\n got %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

// accepting is a settled decision that a person verified and that accepts
// criteria of a work item.
func accepting(id workflow.ConceptID, of workflow.ConceptID, criteria ...string) workflow.Decision {
	d := workflow.Decision{Meta: meta(id, 0), State: workflow.Settled}
	d.Header.Verified = []workflow.Event{{By: "human:dana"}}
	for _, c := range criteria {
		d.Accepts = append(d.Accepts, workflow.Acceptance{Work: of, Criterion: c})
	}
	return d
}

// TestAcceptedVerdicts covers a verdict whose failed or blocked criteria a
// decision accepts: it goes on to delivery unless a criterion still fails or
// has no result, and it counts as done for the items that depend on it.
func TestAcceptedVerdicts(t *testing.T) {
	three := with(func(w *workflow.WorkItem) {
		w.Criteria = append(w.Criteria, workflow.Criterion{ID: "c3", Verification: "go test -run C3"})
	})
	failsC2 := verdict(work, workflow.Independent, result("c1", workflow.Pass), result("c2", workflow.Fail))
	blocksC2 := verdict(work, workflow.Independent, result("c1", workflow.Pass), result("c2", workflow.Blocked))
	acceptsC2 := []workflow.Decision{accepting("decisions/latency-kept", work, "c2")}
	withdrawn := accepting("decisions/latency-first", work, "c2")
	withdrawn.Header.Status = workflow.Deprecated
	notesOf := []workflow.ImplementationNotes{notes(work)}
	accepted := func(model workflow.Model) workflow.Model {
		model.Decisions, model.ImplementationNotes = acceptsC2, notesOf
		return model
	}
	dependsOn := with(func(w *workflow.WorkItem) { w.DependsOn = []workflow.ConceptID{dependency} })
	acceptedDependency := verdict(dependency, workflow.Independent, result("c1", workflow.Pass), result("c2", workflow.Fail))
	tests := []struct {
		name    string
		model   workflow.Model
		work    workflow.WorkItem
		current progress.Current
		want    next.Next
	}{
		{"a failed criterion accepted", accepted(workflow.Model{Verdicts: []workflow.Verdict{failsC2}}), item(work), git(progress.Worktree, treeHash),
			next.Next{Step: next.PrepareDelivery, Reason: next.VerdictAccepted, Criteria: []string{"c2"}}},
		{"a blocked criterion accepted, not checked", accepted(workflow.Model{Verdicts: []workflow.Verdict{blocksC2}}), item(work), progress.Current{},
			next.Next{Step: next.PrepareDelivery, Reason: next.VerdictAccepted, Criteria: []string{"c2"}}},
		{"an accepted verdict without notes", workflow.Model{Decisions: acceptsC2, Verdicts: []workflow.Verdict{failsC2}}, item(work), progress.Current{},
			next.Next{Step: next.ImplementWork, Reason: next.NotesMissing}},
		{"an accepted and a failed criterion", accepted(workflow.Model{Verdicts: []workflow.Verdict{verdict(work, workflow.Independent,
			result("c1", workflow.Pass), result("c2", workflow.Fail), result("c3", workflow.Fail))}}), three, progress.Current{},
			next.Next{Step: next.ImplementWork, Reason: next.VerdictFails, Criteria: []string{"c3"}}},
		{"an accepted criterion and one without a result", accepted(workflow.Model{Verdicts: []workflow.Verdict{failsC2}}), three, progress.Current{},
			next.Next{Step: next.ValidateWork, Reason: next.VerdictIncomplete, Criteria: []string{"c3"}}},
		{"a withdrawn acceptance", workflow.Model{Decisions: []workflow.Decision{withdrawn}, ImplementationNotes: notesOf, Verdicts: []workflow.Verdict{failsC2}}, item(work), progress.Current{},
			next.Next{Step: next.ImplementWork, Reason: next.VerdictFails, Criteria: []string{"c2"}}},
		{"an accepted self-checked verdict", accepted(workflow.Model{Verdicts: []workflow.Verdict{verdict(work, workflow.SelfCheck, result("c1", workflow.Pass), result("c2", workflow.Fail))}}), item(work), progress.Current{},
			next.Next{Step: next.ValidateWork, Reason: next.SelfChecked}},
		{"an accepted verdict whose worktree changed", accepted(workflow.Model{Verdicts: []workflow.Verdict{failsC2}}), item(work), git(progress.Worktree, otherHash),
			next.Next{Step: next.ValidateWork, Reason: next.WorkChanged}},
		{"an accepted verdict newer than the delivery", accepted(workflow.Model{Verdicts: []workflow.Verdict{failsC2}, CommitMessages: []workflow.CommitMessage{commit(1)}}), item(work), progress.Current{},
			next.Next{Step: next.PrepareDelivery, Reason: next.VerdictAfterDelivery}},
		{"an accepted verdict with its delivery prepared", accepted(workflow.Model{Verdicts: []workflow.Verdict{failsC2}, CommitMessages: []workflow.CommitMessage{commit(3)}}), item(work), git(progress.Worktree, treeHash),
			next.Next{Step: next.ApplyDelivery, Reason: next.DeliveryPrepared}},
		{"an accepted verdict whose change is delivered", accepted(workflow.Model{Verdicts: []workflow.Verdict{failsC2}, CommitMessages: []workflow.CommitMessage{commit(3)}}), item(work), git(progress.Change, changeHash),
			next.Next{Step: next.Done, Reason: next.Delivered}},
		{"a dependent of an accepted item", workflow.Model{WorkItems: []workflow.WorkItem{item(dependency)}, Decisions: []workflow.Decision{accepting("decisions/latency-kept", dependency, "c2")},
			Verdicts: []workflow.Verdict{acceptedDependency}}, dependsOn, progress.Current{},
			next.Next{Step: next.ImplementWork, Reason: next.NotImplemented}},
		{"a dependent of an item whose acceptance is withdrawn", func() workflow.Model {
			d := accepting("decisions/latency-first", dependency, "c2")
			d.Header.Status = workflow.Deprecated
			return workflow.Model{WorkItems: []workflow.WorkItem{item(dependency)}, Decisions: []workflow.Decision{d}, Verdicts: []workflow.Verdict{acceptedDependency}}
		}(), dependsOn, progress.Current{},
			next.Next{Step: next.Wait, Reason: next.DependenciesNotDone, Blockers: []next.Blocker{{Work: dependency,
				Proof: progress.Proof{Source: workflow.Independent, Outcome: progress.Failed, Effective: progress.Failed, Freshness: progress.NotChecked}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := next.Item(tt.model, tt.work, tt.current); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("next\n got %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestPackage(t *testing.T) {
	second := workflow.ConceptID("work/x-aaaa")
	plan := &workflow.Plan{SuccessCriteria: []workflow.SuccessCriterion{{ID: "s1"}}}
	delivered := workflow.Model{
		Plan:                plan,
		ImplementationNotes: []workflow.ImplementationNotes{notes(work), notes(second)},
		Verdicts:            []workflow.Verdict{passing(work), passing(second)},
		CommitMessages:      []workflow.CommitMessage{commit(3), {Meta: meta("deliveries/x-aaaa/commit-messages/ship-aaaa", 3), Work: second}},
	}
	both := workpackage.Package{Items: []workflow.WorkItem{item(work), item(second)}}
	packageFile := item("work/p-aaaa")
	packageFile.Kind = workflow.WorkPackage
	packageFile.Header.Status = workflow.Deprecated
	tests := []struct {
		name   string
		model  workflow.Model
		pkg    workpackage.Package
		checks map[workflow.ConceptID]progress.Current
		want   next.Next
	}{
		{"a deprecated package", delivered, workpackage.Package{File: &packageFile, Items: both.Items}, nil,
			next.Next{Step: next.Nothing, Reason: next.Deprecated}},
		{"no plan", workflow.Model{}, both, nil, next.Next{Step: next.WritePlan, Reason: next.NoPlan}},
		{"a plan without success criteria", workflow.Model{Plan: &workflow.Plan{}}, both, nil, next.Next{Step: next.RevisePlan, Reason: next.NoSuccessCriteria}},
		{"no current item", workflow.Model{Plan: plan}, workpackage.Package{Items: []workflow.WorkItem{with(func(w *workflow.WorkItem) { w.Header.Status = workflow.Deprecated })}}, nil,
			next.Next{Step: next.DefineWork, Reason: next.NoItems}},
		{"a closed-out package", workflow.Model{Plan: plan, CloseOut: &workflow.CloseOut{Result: workflow.PartlyMet}}, both, nil,
			next.Next{Step: next.Done, Reason: next.ClosedOut}},
		{"an item in progress", workflow.Model{Plan: plan, Verdicts: []workflow.Verdict{passing(work)}, ImplementationNotes: []workflow.ImplementationNotes{notes(work)}, CommitMessages: []workflow.CommitMessage{commit(3)}}, both, nil,
			next.Next{Step: next.Wait, Reason: next.ItemsInProgress, Items: []workflow.ConceptID{second}}},
		{"an item whose check found a change", delivered, both, map[workflow.ConceptID]progress.Current{second: git(progress.Worktree, otherHash)},
			next.Next{Step: next.Wait, Reason: next.ItemsInProgress, Items: []workflow.ConceptID{second}}},
		{"every item delivered or prepared", delivered, both, map[workflow.ConceptID]progress.Current{work: git(progress.Change, changeHash)},
			next.Next{Step: next.ValidatePackage, Reason: next.ItemsDelivered}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := next.Package(tt.model, tt.pkg, tt.checks); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("next\n got %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestSkill(t *testing.T) {
	for step, want := range map[next.Step]string{
		next.Nothing: "", next.Wait: "", next.ApplyDelivery: "", next.Done: "",
		next.WritePlan: "writing-plan", next.RevisePlan: "revising-plan", next.SettleQuestions: "settling-questions",
		next.DefineWork: "defining-work-items", next.ImplementWork: "implementing-work-item", next.ValidateWork: "validating-work-item",
		next.PrepareDelivery: "preparing-delivery", next.ValidatePackage: "validating-work-package",
	} {
		if got := step.Skill(); got != want {
			t.Errorf("skill of %q is %q, want %q", step, got, want)
		}
	}
}
