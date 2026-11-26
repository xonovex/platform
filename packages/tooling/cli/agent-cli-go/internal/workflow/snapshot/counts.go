package snapshot

import (
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// ProofClass sorts the proof of a work item into the one class the view
// shows. Only Proven is proof; every other class says why an item is not
// proven.
type ProofClass string

const (
	// Unvalidated is an item without a verdict.
	Unvalidated ProofClass = "unvalidated"
	// Failing is a verdict with a result that fails or is blocked.
	Failing ProofClass = "failing"
	// Incomplete is a verdict without a result for a criterion.
	Incomplete ProofClass = "incomplete"
	// SelfChecked is a passing verdict that the implementer wrote.
	SelfChecked ProofClass = "self-checked"
	// Changed is an independent passing verdict whose work changed after it.
	Changed ProofClass = "changed"
	// Passed is an independent passing verdict that was not compared with the
	// work, or cannot be.
	Passed ProofClass = "passed"
	// Proven is an independent passing verdict whose hash matches the work.
	Proven ProofClass = "proven"
)

// classOf takes the first class that applies, in the order of the reasons of
// the next step: a failure before a gap, a gap before the source, the source
// before the freshness.
func classOf(p progress.Proof) ProofClass {
	switch {
	case p.Outcome == progress.Unvalidated:
		return Unvalidated
	case p.Outcome == progress.Failed:
		return Failing
	case p.Outcome == progress.Incomplete:
		return Incomplete
	case p.Source != workflow.Independent:
		return SelfChecked
	case p.Freshness == progress.Differs:
		return Changed
	case p.Proven():
		return Proven
	}
	return Passed
}

// Counts holds every count the overview shows, each by the rule its field
// states. A current decision is neither deprecated nor superseded, and a
// current work item is a work item, not a package, that is not deprecated.
type Counts struct {
	// Questions is the number of questions of the current research files, and
	// Answered the number of them that a current decision answers.
	Questions, Answered int
	// Decisions is the number of current decisions, and Settled the number of
	// them in the settled state.
	Decisions, Settled int
	// SuccessCriteria is the number of success criteria of the plan.
	SuccessCriteria int
	// Revisions is the number of inputs of revising-plan outside a critique:
	// FIXME notes, page corrections and research corrections; Revised is the
	// number of them with a disposition.
	Revisions, Revised int
	// Findings is the number of critique findings, and Dispositioned the
	// number of them with a disposition.
	Findings, Dispositioned int
	// WorkItems is the number of current work items, Ready the number of them
	// that are ready, and Waiting the number that wait on decisions.
	WorkItems, Ready, Waiting int
	// Classes is the number of current work items in each proof class; every
	// current work item is in exactly one.
	Classes map[ProofClass]int
	// Prepared is the number of current work items with a commit message or a
	// pull request description.
	Prepared int
	// CloseOutCriteria is the number of criteria of the close-out record, and
	// Met the number of them that are met.
	CloseOutCriteria, Met int
	// NeedsYou is the number of entries of the attention list.
	NeedsYou int
}

func count(m workflow.Model, v View) Counts {
	c := Counts{Classes: map[ProofClass]int{}, NeedsYou: len(v.Attention)}
	c.Questions, c.Answered = tally(v.Trace.Questions)
	for _, d := range decisions(m) {
		c.Decisions++
		if d.State == workflow.Settled {
			c.Settled++
		}
	}
	if m.Plan != nil {
		c.SuccessCriteria = len(m.Plan.SuccessCriteria)
	}
	notes, notesRevised := tally(v.Trace.Notes)
	pages, pagesRevised := tally(v.Trace.PageCorrections)
	research, researchRevised := tally(v.Trace.ResearchCorrections)
	c.Revisions, c.Revised = notes+pages+research, notesRevised+pagesRevised+researchRevised
	c.Findings, c.Dispositioned = tally(v.Trace.Findings)
	for _, work := range current(m) {
		c.WorkItems++
		switch work.Readiness {
		case workflow.Ready:
			c.Ready++
		case workflow.Waiting:
			c.Waiting++
		}
		if state := progress.Of(m, work); state.CommitMessage != nil || state.PullRequest != nil {
			c.Prepared++
		}
	}
	for _, item := range v.Items {
		c.Classes[item.Class]++
	}
	if m.CloseOut != nil {
		for _, criterion := range m.CloseOut.Criteria {
			c.CloseOutCriteria++
			if criterion.Status == workflow.CriterionMet {
				c.Met++
			}
		}
	}
	return c
}

// tally counts the entries of a trace and those that no longer wait.
func tally[T trace.Waiter](list []T) (int, int) {
	return len(list), len(list) - len(trace.Waiting(list))
}

// decisions lists the current decisions in concept ID order.
func decisions(m workflow.Model) []workflow.Decision {
	var out []workflow.Decision
	for _, d := range m.Decisions {
		if d.Header.Status != workflow.Deprecated && d.SupersededBy == "" {
			out = append(out, d)
		}
	}
	return out
}
