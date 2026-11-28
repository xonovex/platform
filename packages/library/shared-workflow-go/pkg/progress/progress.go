// Package progress answers how far a work item has come: its implementation
// notes, its latest verdict with the result of each acceptance criterion, the
// decision that accepts a failed one and the acceptances that do not hold, and
// its delivery text. Beside the stage it derives the proof state: the source,
// the outcome of the verdict, the outcome that stands after the acceptances,
// and the freshness of the verdict, compared with a hash that the caller
// computes. It reads the typed model and the values it is given only.
package progress

import (
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Stage is the furthest step a work item has reached.
type Stage string

const (
	// Defined is an item with no implementation notes and no verdict.
	Defined Stage = "defined"
	// Implemented is an item with implementation notes and no verdict.
	Implemented Stage = "implemented"
	// Failing is an item whose latest verdict does not pass every criterion.
	Failing Stage = "failing"
	// Validated is an item whose latest verdict passes every criterion.
	Validated Stage = "validated"
	// DeliveryPrepared is an item with a pull request description.
	DeliveryPrepared Stage = "delivery-prepared"
)

// Criterion is one acceptance criterion with the result of the latest verdict.
// Outcome and Evidence are empty when the verdict does not cover it.
// AcceptedBy is the decision that accepts a criterion the verdict fails or
// blocks, and empty for every other criterion; the outcome stays as the
// verdict gives it. Withdrawn names each decision whose accepts names this
// failed or blocked criterion but does not hold, in concept ID order.
type Criterion struct {
	Criterion  workflow.Criterion
	Outcome    workflow.Outcome
	Evidence   string
	AcceptedBy workflow.ConceptID
	Withdrawn  []Withdrawal
}

// Standing is why the acceptances of a decision hold or do not hold.
type Standing string

const (
	// InForce is a settled decision that is not deprecated and that a person
	// verified: its acceptances hold.
	InForce Standing = "in-force"
	// Deprecated is a superseded decision, which withdraws its acceptances.
	// It is the only withdrawal in a bundle that the validator passes.
	Deprecated Standing = "deprecated"
	// NotSettled is a decision in a state other than settled; the validator
	// reports its acceptances as an error.
	NotSettled Standing = "not-settled"
	// NotVerified is a decision that no person verified; the validator reports
	// its acceptances as an error.
	NotVerified Standing = "not-verified"
)

// Withdrawal is a decision whose acceptance of a criterion does not hold, with
// the reason.
type Withdrawal struct {
	Decision workflow.ConceptID
	Standing Standing
}

// Accepted reports a failed or blocked criterion that a decision accepts.
func (c Criterion) Accepted() bool { return c.AcceptedBy != "" }

// Item is the progress of one work item. Each pointer is nil when the bundle
// has no such document. CommitMessages are in the order their commits apply.
type Item struct {
	Work           workflow.WorkItem
	Notes          *workflow.ImplementationNotes
	Verdict        *workflow.Verdict
	Criteria       []Criterion
	CommitMessages []workflow.CommitMessage
	PullRequest    *workflow.PullRequest
	Comments       []workflow.InlineComment
}

// Of collects the progress of a work item. When several documents of one type
// name the item, the latest by generated.at wins, and of equal instants the
// last by concept ID; the commit messages are all kept, in commit order.
func Of(m workflow.Model, work workflow.WorkItem) Item {
	item := Item{
		Work:           work,
		Notes:          latest(m.ImplementationNotes, work.ID, func(n workflow.ImplementationNotes) workflow.ConceptID { return n.Work }),
		Verdict:        latest(m.Verdicts, work.ID, func(v workflow.Verdict) workflow.ConceptID { return v.Work }),
		CommitMessages: commits(m.CommitMessages, work.ID),
		PullRequest:    latest(m.PullRequests, work.ID, func(p workflow.PullRequest) workflow.ConceptID { return p.Work }),
	}
	for _, comment := range m.InlineComments {
		if comment.Work == work.ID {
			item.Comments = append(item.Comments, comment)
		}
	}
	results := map[string]workflow.Result{}
	if item.Verdict != nil {
		for _, result := range item.Verdict.Results {
			results[result.Criterion] = result
		}
	}
	accepted, withdrawn := acceptances(m, work.ID)
	for _, criterion := range work.Criteria {
		result := results[criterion.ID]
		c := Criterion{Criterion: criterion, Outcome: result.Outcome, Evidence: result.Evidence}
		if result.Outcome == workflow.Fail || result.Outcome == workflow.Blocked {
			c.AcceptedBy, c.Withdrawn = accepted[criterion.ID], withdrawn[criterion.ID]
		}
		item.Criteria = append(item.Criteria, c)
	}
	return item
}

// acceptances maps each criterion of a work item that an acceptance in force
// names to its decision, the first in concept ID order when several name it,
// and to the decisions whose acceptance of it does not hold, in concept ID
// order.
func acceptances(m workflow.Model, work workflow.ConceptID) (map[string]workflow.ConceptID, map[string][]Withdrawal) {
	accepted, withdrawn := map[string]workflow.ConceptID{}, map[string][]Withdrawal{}
	for _, d := range m.Decisions {
		standing := StandingOf(d)
		for _, a := range d.Accepts {
			if a.Work != work {
				continue
			}
			_, taken := accepted[a.Criterion]
			switch {
			case standing == InForce && !taken:
				accepted[a.Criterion] = d.ID
			case standing != InForce && !names(withdrawn[a.Criterion], d.ID):
				withdrawn[a.Criterion] = append(withdrawn[a.Criterion], Withdrawal{Decision: d.ID, Standing: standing})
			}
		}
	}
	return accepted, withdrawn
}

// names reports a list whose last entry is the decision: the entries of one
// decision come one after the other, so a decision that names a criterion
// twice is listed once.
func names(list []Withdrawal, decision workflow.ConceptID) bool {
	return len(list) > 0 && list[len(list)-1].Decision == decision
}

// StandingOf tells whether the acceptances of a decision hold: settled, not
// deprecated, and verified by a person, so superseding it withdraws them. Of
// several reasons it gives the first in that order: deprecated, not settled,
// not verified.
func StandingOf(d workflow.Decision) Standing {
	switch {
	case d.Header.Status == workflow.Deprecated:
		return Deprecated
	case d.State != workflow.Settled:
		return NotSettled
	}
	for _, e := range d.Header.Verified {
		if provenance.ParseActor(e.By).Kind == provenance.Person {
			return InForce
		}
	}
	return NotVerified
}

// Stage returns the furthest step the item has reached.
func (i Item) Stage() Stage {
	switch {
	case i.PullRequest != nil:
		return DeliveryPrepared
	case i.Verdict != nil && i.passes():
		return Validated
	case i.Verdict != nil:
		return Failing
	case i.Notes != nil:
		return Implemented
	}
	return Defined
}

func (i Item) passes() bool {
	for _, criterion := range i.Criteria {
		if criterion.Outcome != workflow.Pass {
			return false
		}
	}
	return true
}

// commits returns the commit messages of a work item in the order their
// commits apply: each message without follows, in model order, then the
// message that follows it, and so on. A valid bundle holds one such chain.
func commits(list []workflow.CommitMessage, work workflow.ConceptID) []workflow.CommitMessage {
	var heads []workflow.CommitMessage
	after := map[workflow.ConceptID]workflow.CommitMessage{}
	for _, c := range list {
		switch {
		case c.Work != work:
		case c.Follows == "":
			heads = append(heads, c)
		default:
			after[c.Follows] = c
		}
	}
	var out []workflow.CommitMessage
	for _, head := range heads {
		for c, more := head, true; more; c, more = after[c.ID] {
			out = append(out, c)
		}
	}
	return out
}

func latest[T workflow.Document](list []T, work workflow.ConceptID, of func(T) workflow.ConceptID) *T {
	var best *T
	for i := range list {
		if of(list[i]) != work {
			continue
		}
		if best == nil || later(list[i].Metadata(), (*best).Metadata()) {
			best = &list[i]
		}
	}
	if best == nil {
		return nil
	}
	found := *best
	return &found
}

func later(a, b workflow.Meta) bool {
	x, y := a.Header.Generated.At, b.Header.Generated.At
	if !x.Equal(y) {
		return x.After(y)
	}
	return ecma.Less(string(b.ID), string(a.ID))
}
