package progress_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

const (
	treeHash   = "1111111111111111111111111111111111111111"
	changeHash = "2222222222222222222222222222222222222222"
	otherHash  = "3333333333333333333333333333333333333333"
)

// hashed is a verdict of one source whose hashes were made by method: git
// records both hashes, none records neither.
func hashed(source workflow.CheckSource, method workflow.HashMethod, results ...workflow.Result) workflow.Verdict {
	v := verdict("verdicts/w-aaaa", 0, results...)
	v.Source = source
	v.WorktreeHashMethod, v.ChangeHashMethod = method, method
	if method == workflow.HashGit {
		v.WorktreeHash, v.ChangeHash = treeHash, changeHash
	}
	return v
}

func proofOf(v workflow.Verdict, current progress.Current) progress.Proof {
	return progress.Of(workflow.Model{Verdicts: []workflow.Verdict{v}}, item("c1", "c2")).Proof(current)
}

func failed(criterion string) workflow.Result {
	return workflow.Result{Criterion: criterion, Outcome: workflow.Fail, Evidence: "broke"}
}

// TestProofIsProvenOnlyWhenIndependentPassingAndMatching covers c1: every
// combination of source, outcome and given hash, with hashes of each method.
func TestProofIsProvenOnlyWhenIndependentPassingAndMatching(t *testing.T) {
	git := func(target progress.Target, hash string) progress.Current {
		return progress.Current{Target: target, Method: workflow.HashGit, Hash: hash}
	}
	independent := hashed(workflow.Independent, workflow.HashGit, pass("c1"), pass("c2"))
	tests := []struct {
		name    string
		verdict workflow.Verdict
		current progress.Current
		want    progress.Proof
	}{
		{"an independent passing verdict whose worktree hash matches", independent, git(progress.Worktree, treeHash),
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.Matches, Target: progress.Worktree}},
		{"an independent passing verdict whose change hash matches", independent, git(progress.Change, changeHash),
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.Matches, Target: progress.Change}},
		{"a worktree that changed after the verdict", independent, git(progress.Worktree, otherHash),
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.Differs, Target: progress.Worktree}},
		{"a delivered change that differs", independent, git(progress.Change, treeHash),
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.Differs, Target: progress.Change}},
		{"no given hash", independent, progress.Current{},
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.NotChecked}},
		{"a given hash of another method", independent, progress.Current{Target: progress.Worktree, Method: "fossil", Hash: treeHash},
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.NotCheckable, Target: progress.Worktree}},
		{"a given hash without a method", independent, progress.Current{Target: progress.Worktree, Hash: treeHash},
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.NotCheckable, Target: progress.Worktree}},
		{"a given hash of an unknown target", independent, git("tarball", treeHash),
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.NotCheckable, Target: "tarball"}},
		{"a self-checked verdict that matches", hashed(workflow.SelfCheck, workflow.HashGit, pass("c1"), pass("c2")), git(progress.Worktree, treeHash),
			progress.Proof{Source: workflow.SelfCheck, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.Matches, Target: progress.Worktree}},
		{"a failing verdict that matches", hashed(workflow.Independent, workflow.HashGit, pass("c1"), failed("c2")), git(progress.Worktree, treeHash),
			progress.Proof{Source: workflow.Independent, Outcome: progress.Failed, Effective: progress.Failed, Freshness: progress.Matches, Target: progress.Worktree}},
		{"a blocked result", hashed(workflow.Independent, workflow.HashGit, pass("c1"), workflow.Result{Criterion: "c2", Outcome: workflow.Blocked}), git(progress.Worktree, treeHash),
			progress.Proof{Source: workflow.Independent, Outcome: progress.Failed, Effective: progress.Failed, Freshness: progress.Matches, Target: progress.Worktree}},
		{"a failing result for an id the item lacks", hashed(workflow.Independent, workflow.HashGit, pass("c1"), pass("c2"), failed("c9")), git(progress.Worktree, treeHash),
			progress.Proof{Source: workflow.Independent, Outcome: progress.Failed, Effective: progress.Failed, Freshness: progress.Matches, Target: progress.Worktree}},
		{"a verdict without a result for a criterion", hashed(workflow.Independent, workflow.HashGit, pass("c1")), git(progress.Worktree, treeHash),
			progress.Proof{Source: workflow.Independent, Outcome: progress.Incomplete, Effective: progress.Incomplete, Freshness: progress.Matches, Target: progress.Worktree}},
		{"a verdict of method none, given no hash", hashed(workflow.Independent, workflow.HashNone, pass("c1"), pass("c2")), progress.Current{},
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.NotCheckable}},
		{"a verdict of method none, given a git hash", hashed(workflow.Independent, workflow.HashNone, pass("c1"), pass("c2")), git(progress.Worktree, treeHash),
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.NotCheckable, Target: progress.Worktree}},
		{"a verdict of method none, given a hash of method none", hashed(workflow.Independent, workflow.HashNone, pass("c1"), pass("c2")), progress.Current{Target: progress.Worktree, Method: workflow.HashNone},
			progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.NotCheckable, Target: progress.Worktree}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := proofOf(tt.verdict, tt.current)
			if got != tt.want {
				t.Errorf("proof %+v, want %+v", got, tt.want)
			}
			wantProven := tt.want.Source == workflow.Independent && tt.want.Outcome == progress.Passed && tt.want.Freshness == progress.Matches
			if got.Proven() != wantProven {
				t.Errorf("proven %v, want %v", got.Proven(), wantProven)
			}
			if got.Freshness == progress.NotCheckable && got.Proven() {
				t.Error("a proof whose freshness is not checkable is proven")
			}
		})
	}
}

// TestProofOfAnEmptyDiff covers a verdict that has a worktree hash but no
// change hash, because its diff was empty.
func TestProofOfAnEmptyDiff(t *testing.T) {
	v := hashed(workflow.Independent, workflow.HashGit, pass("c1"), pass("c2"))
	v.ChangeHashMethod, v.ChangeHash = workflow.HashNone, ""
	if got := proofOf(v, progress.Current{Target: progress.Change, Method: workflow.HashGit, Hash: changeHash}).Freshness; got != progress.NotCheckable {
		t.Errorf("change freshness %q, want %q", got, progress.NotCheckable)
	}
	if got := proofOf(v, progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: treeHash}).Freshness; got != progress.Matches {
		t.Errorf("worktree freshness %q, want %q", got, progress.Matches)
	}
}

func TestProofWithoutAVerdict(t *testing.T) {
	got := progress.Of(workflow.Model{}, item("c1")).Proof(progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: treeHash})
	want := progress.Proof{Outcome: progress.Unvalidated, Effective: progress.Unvalidated, Freshness: progress.NotCheckable, Target: progress.Worktree}
	if got != want || got.Proven() || got.Done() {
		t.Errorf("proof %+v, want %+v, neither proven nor done", got, want)
	}
}

// TestDoneIgnoresFreshness keeps the rule of implementing-work-item for a
// dependency: an independent verdict that passes once its acceptances count,
// however old.
func TestDoneIgnoresFreshness(t *testing.T) {
	tests := []struct {
		name  string
		proof progress.Proof
		want  bool
	}{
		{"independent and passing", progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.Differs}, true},
		{"independent and not checkable", progress.Proof{Source: workflow.Independent, Outcome: progress.Passed, Effective: progress.Passed, Freshness: progress.NotCheckable}, true},
		{"independent and accepted", progress.Proof{Source: workflow.Independent, Outcome: progress.Failed, Effective: progress.Passed, Freshness: progress.Differs}, true},
		{"self-checked", progress.Proof{Source: workflow.SelfCheck, Outcome: progress.Passed, Effective: progress.Passed}, false},
		{"self-checked and accepted", progress.Proof{Source: workflow.SelfCheck, Outcome: progress.Failed, Effective: progress.Passed}, false},
		{"failing", progress.Proof{Source: workflow.Independent, Outcome: progress.Failed, Effective: progress.Failed}, false},
		{"incomplete", progress.Proof{Source: workflow.Independent, Outcome: progress.Incomplete, Effective: progress.Incomplete}, false},
		{"accepted and incomplete", progress.Proof{Source: workflow.Independent, Outcome: progress.Failed, Effective: progress.Incomplete}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.proof.Done(); got != tt.want {
				t.Errorf("done %v, want %v", got, tt.want)
			}
		})
	}
}
