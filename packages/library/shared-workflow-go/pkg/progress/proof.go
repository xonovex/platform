package progress

import "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

// Outcome is what the latest verdict of a work item found over its criteria.
type Outcome string

const (
	// Unvalidated is an item without a verdict.
	Unvalidated Outcome = "unvalidated"
	// Passed is a verdict whose every result passes and that has a result for
	// every criterion of the work item.
	Passed Outcome = "passed"
	// Incomplete is a verdict whose every result passes but that has no result
	// for a criterion of the work item.
	Incomplete Outcome = "incomplete"
	// Failed is a verdict with a result that fails or is blocked.
	Failed Outcome = "failed"
)

// Freshness tells whether a verdict still describes the work it checked.
type Freshness string

const (
	// NotChecked is a verdict that the caller has not compared with the work.
	NotChecked Freshness = "not-checked"
	// NotCheckable is a comparison that cannot be made: there is no verdict,
	// the verdict has no hash of the kind given because no version control
	// served the work, or the given hash was made by another method.
	NotCheckable Freshness = "not-checkable"
	// Matches is a given hash equal to the verdict's hash of the same kind and
	// method.
	Matches Freshness = "matches"
	// Differs is a given hash of the same kind and method that is not the
	// verdict's: the work changed after the verdict.
	Differs Freshness = "differs"
)

// Target names what a given hash is a hash of.
type Target string

const (
	// Worktree is the content hash of the item's worktree, compared with the
	// verdict's worktree_hash.
	Worktree Target = "worktree"
	// Change is the hash of a delivered change against its base, compared with
	// the verdict's change_hash, for an item whose worktree no longer exists.
	Change Target = "change"
)

// Current is a hash of the work of an item that the caller computed now,
// through the version-control method of the work repository. The zero Current
// is no hash: the caller did not check.
type Current struct {
	Target Target
	Method workflow.HashMethod
	Hash   string
}

// Proof is the proof state of a work item: who checked it, what the check
// found, what stands after the acceptances, and whether the check still
// describes the work. Outcome is what the verdict gives: any result that is
// not pass makes it Failed. Effective is the outcome when each result that an
// acceptance in force covers counts as pass. Target is the kind of the given
// hash, empty when the caller gave none.
type Proof struct {
	Source    workflow.CheckSource
	Outcome   Outcome
	Effective Outcome
	Freshness Freshness
	Target    Target
}

// Accepted reports a verdict that fails and that passes when its acceptances
// count.
func (p Proof) Accepted() bool { return p.Outcome == Failed && p.Effective == Passed }

// Proven reports an item whose verdict is independent, passes every criterion
// and has a hash equal to a given hash made by the same method. An accepted
// verdict is never proven, because a failed criterion is not proof.
func (p Proof) Proven() bool {
	return p.Source == workflow.Independent && p.Outcome == Passed && p.Freshness == Matches
}

// Done reports an item that counts as done for the items that depend on it,
// as the preconditions of implementing-work-item define it: an independent
// verdict that passes once its acceptances count, because a person already
// accepted each failure in a verified decision. Freshness is not part of that
// rule.
func (p Proof) Done() bool {
	return p.Source == workflow.Independent && p.Effective == Passed
}

// Proof derives the proof state of the item from its latest verdict and the
// hash the caller gives; the library itself computes no hash.
func (i Item) Proof(current Current) Proof {
	if i.Verdict == nil {
		return Proof{Outcome: Unvalidated, Effective: Unvalidated, Freshness: NotCheckable, Target: current.Target}
	}
	return Proof{Source: i.Verdict.Source, Outcome: i.outcome(), Effective: i.effective(), Freshness: freshness(*i.Verdict, current), Target: current.Target}
}

func (i Item) outcome() Outcome {
	for _, result := range i.Verdict.Results {
		if result.Outcome != workflow.Pass {
			return Failed
		}
	}
	for _, criterion := range i.Criteria {
		if criterion.Outcome != workflow.Pass {
			return Incomplete
		}
	}
	return Passed
}

// effective is the outcome when each failed or blocked criterion that an
// acceptance in force covers counts as pass. A result for an id the item does
// not have is never accepted, so it keeps the outcome Failed.
func (i Item) effective() Outcome {
	accepted := map[string]bool{}
	for _, c := range i.Criteria {
		accepted[c.Criterion.ID] = c.Accepted()
	}
	for _, result := range i.Verdict.Results {
		if result.Outcome != workflow.Pass && !accepted[result.Criterion] {
			return Failed
		}
	}
	for _, criterion := range i.Criteria {
		if criterion.Outcome == "" {
			return Incomplete
		}
	}
	return Passed
}

func freshness(v workflow.Verdict, current Current) Freshness {
	if v.WorktreeHashMethod == workflow.HashNone && v.ChangeHashMethod == workflow.HashNone {
		return NotCheckable
	}
	var method workflow.HashMethod
	var hash string
	switch current.Target {
	case "":
		return NotChecked
	case Worktree:
		method, hash = v.WorktreeHashMethod, v.WorktreeHash
	case Change:
		method, hash = v.ChangeHashMethod, v.ChangeHash
	default:
		return NotCheckable
	}
	switch {
	case method == workflow.HashNone || method == "" || hash == "" || current.Method != method:
		return NotCheckable
	case current.Hash == hash:
		return Matches
	}
	return Differs
}
