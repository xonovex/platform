package snapshot

import "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

// PhaseName names one phase of a change, in the order the workflow skills
// usually take them; a person may take them in any order.
type PhaseName string

const (
	// Research is the research files and their questions.
	Research PhaseName = "research"
	// Decisions is the decisions and their states.
	Decisions PhaseName = "decisions"
	// Plan is the plan and the inputs of revising-plan beside the critique:
	// FIXME notes, page corrections and research corrections.
	Plan PhaseName = "plan"
	// Critique is the critique findings and their dispositions.
	Critique PhaseName = "critique"
	// Work is the work items and their readiness.
	Work PhaseName = "work"
	// Validation is the proof of the work items: an item counts when its
	// verdict is passed, proven or accepted.
	Validation PhaseName = "validation"
	// Delivery is the delivery text of the work items.
	Delivery PhaseName = "delivery"
	// CloseOut is the close-out record.
	CloseOut PhaseName = "close-out"
)

// PhaseStatus is the one status word of a phase.
type PhaseStatus string

const (
	// NotStarted is a phase without its documents.
	NotStarted PhaseStatus = "not-started"
	// InProgress is a phase that has started and is not done, with nothing
	// that waits on the person.
	InProgress PhaseStatus = "in-progress"
	// NeedsYou is a phase with an entry of the attention list.
	NeedsYou PhaseStatus = "needs-you"
	// Done is a phase with nothing left.
	Done PhaseStatus = "done"
)

// Phase is one entry of the task list of the overview. Its one fact is Done
// of Total, counted by the rule of the phase in Counts.
type Phase struct {
	Name   PhaseName
	Status PhaseStatus
	Done   int
	Total  int
}

// phaseOf names the phase whose status an entry of the attention list
// turns to NeedsYou.
var phaseOf = map[Need]PhaseName{
	DecisionOpen:           Decisions,
	CriterionFailing:       Validation,
	FindingOpen:            Critique,
	QuestionOpen:           Research,
	PageCorrectionOpen:     Plan,
	ResearchCorrectionOpen: Plan,
	NoteOpen:               Plan,
}

// Phase is the phase in which an entry with the need waits: the phase whose
// status the entry turns to NeedsYou.
func (n Need) Phase() PhaseName { return phaseOf[n] }

// phases derives the task list from the counts and the attention list. A
// phase that has started needs the person while an entry of the attention
// list belongs to it, and is done when its rule says so.
func phases(m workflow.Model, v View) []Phase {
	c := v.Counts
	needs := map[PhaseName]bool{}
	for _, a := range v.Attention {
		needs[a.Need.Phase()] = true
	}
	phase := func(name PhaseName, started, finished bool, done, total int) Phase {
		status := Done
		switch {
		case !started:
			status = NotStarted
		case needs[name]:
			status = NeedsYou
		case !finished:
			status = InProgress
		}
		return Phase{Name: name, Status: status, Done: done, Total: total}
	}
	passing := c.Classes[Passed] + c.Classes[Proven] + c.Classes[Accepted]
	return []Phase{
		phase(Research, len(m.Research) > 0, true, c.Answered, c.Questions),
		phase(Decisions, c.Decisions > 0, true, c.Settled, c.Decisions),
		phase(Plan, m.Plan != nil, c.SuccessCriteria > 0, c.Revised, c.Revisions),
		phase(Critique, len(m.Critiques) > 0, true, c.Dispositioned, c.Findings),
		phase(Work, c.WorkItems > 0, c.Ready == c.WorkItems, c.Ready, c.WorkItems),
		phase(Validation, c.Classes[Unvalidated] < c.WorkItems, passing == c.WorkItems, passing, c.WorkItems),
		phase(Delivery, c.Prepared > 0, c.Prepared == c.WorkItems, c.Prepared, c.WorkItems),
		phase(CloseOut, m.CloseOut != nil, true, c.Met, c.CloseOutCriteria),
	}
}
