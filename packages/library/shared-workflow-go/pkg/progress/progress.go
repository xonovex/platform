// Package progress answers how far a work item has come: its implementation
// notes, its latest verdict with the result of each acceptance criterion and
// the decision that accepts a failed one, and its delivery text. Beside the
// stage it derives the proof state: the source, the outcome and the freshness
// of the verdict, compared with a hash that the caller computes. It reads the typed model and the values it is given only.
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
// verdict gives it.
type Criterion struct {
	Criterion  workflow.Criterion
	Outcome    workflow.Outcome
	Evidence   string
	AcceptedBy workflow.ConceptID
}

// Accepted reports a failed or blocked criterion that a decision accepts.
func (c Criterion) Accepted() bool { return c.AcceptedBy != "" }

// Item is the progress of one work item. Each pointer is nil when the bundle
// has no such document.
type Item struct {
	Work          workflow.WorkItem
	Notes         *workflow.ImplementationNotes
	Verdict       *workflow.Verdict
	Criteria      []Criterion
	CommitMessage *workflow.CommitMessage
	PullRequest   *workflow.PullRequest
	Comments      []workflow.InlineComment
}

// Of collects the progress of a work item. When several documents of one type
// name the item, the latest by generated.at wins, and of equal instants the
// last by concept ID.
func Of(m workflow.Model, work workflow.WorkItem) Item {
	item := Item{
		Work:          work,
		Notes:         latest(m.ImplementationNotes, work.ID, func(n workflow.ImplementationNotes) workflow.ConceptID { return n.Work }),
		Verdict:       latest(m.Verdicts, work.ID, func(v workflow.Verdict) workflow.ConceptID { return v.Work }),
		CommitMessage: latest(m.CommitMessages, work.ID, func(c workflow.CommitMessage) workflow.ConceptID { return c.Work }),
		PullRequest:   latest(m.PullRequests, work.ID, func(p workflow.PullRequest) workflow.ConceptID { return p.Work }),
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
	accepted := acceptances(m, work.ID)
	for _, criterion := range work.Criteria {
		result := results[criterion.ID]
		c := Criterion{Criterion: criterion, Outcome: result.Outcome, Evidence: result.Evidence}
		if result.Outcome == workflow.Fail || result.Outcome == workflow.Blocked {
			c.AcceptedBy = accepted[criterion.ID]
		}
		item.Criteria = append(item.Criteria, c)
	}
	return item
}

// acceptances maps each criterion of a work item that an acceptance in force
// names to its decision, the first in concept ID order when several name it.
func acceptances(m workflow.Model, work workflow.ConceptID) map[string]workflow.ConceptID {
	out := map[string]workflow.ConceptID{}
	for _, d := range m.Decisions {
		if !inForce(d) {
			continue
		}
		for _, a := range d.Accepts {
			if _, taken := out[a.Criterion]; a.Work == work && !taken {
				out[a.Criterion] = d.ID
			}
		}
	}
	return out
}

// inForce reports a decision whose acceptances hold: settled, not deprecated,
// and verified by a person, so superseding it withdraws them.
func inForce(d workflow.Decision) bool {
	if d.State != workflow.Settled || d.Header.Status == workflow.Deprecated {
		return false
	}
	for _, e := range d.Header.Verified {
		if provenance.ParseActor(e.By).Kind == provenance.Person {
			return true
		}
	}
	return false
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
