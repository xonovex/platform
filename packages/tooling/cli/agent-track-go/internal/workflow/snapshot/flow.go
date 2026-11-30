package snapshot

import (
	"path"
	"slices"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Column is one phase of the flow of a bundle.
type Column string

// The columns of the flow, in their order from left to right.
const (
	ResearchColumn       Column = "research"
	DecisionsColumn      Column = "decisions"
	PlanColumn           Column = "plan"
	CritiquesColumn      Column = "critiques"
	WorkColumn           Column = "work"
	ImplementationColumn Column = "implementation"
	VerdictsColumn       Column = "verdicts"
	DeliveriesColumn     Column = "deliveries"
	CloseOutColumn       Column = "close-out"
	SeedsColumn          Column = "seeds"
)

// Columns lists the columns of the flow from left to right.
var Columns = []Column{ResearchColumn, DecisionsColumn, PlanColumn, CritiquesColumn, WorkColumn, ImplementationColumn, VerdictsColumn, DeliveriesColumn, CloseOutColumn, SeedsColumn}

// The groups of the columns. A work package names its group by the concept
// ID of its file.
const (
	// GroupCurrent holds the research that no other research corrects.
	GroupCurrent = "current"
	// GroupCorrected holds the research that other research corrects.
	GroupCorrected = "corrected"
	// GroupNeedsYou holds the open and the partly settled decisions.
	GroupNeedsYou = "needs-you"
	// GroupPaused holds the paused decisions.
	GroupPaused = "paused"
	// GroupSettled holds the settled decisions and the critiques whose
	// findings all have a disposition.
	GroupSettled = "settled"
	// GroupOpen holds the critiques with a finding without a disposition.
	GroupOpen = "open"
	// GroupNone holds the work items without a work package.
	GroupNone = "none"
	// GroupDeprecated holds the deprecated documents of a column.
	GroupDeprecated = "deprecated"
)

// FlowDocument is one document of the flow: its column, the key of its group
// inside the column, empty for a column without groups, the work item of
// notes, a verdict or a delivery document, whose group it shares, and whether
// it is old: deprecated, superseded, research that other research corrects,
// or a document of an old work item.
type FlowDocument struct {
	ID     workflow.ConceptID
	Column Column
	Group  string
	Work   workflow.ConceptID
	Old    bool
}

// Flow is what the flow page shows of a bundle: every document of a column,
// in column order and then in concept ID order, and the follow-up seeds of the
// close-out. The links are those of Trace.
type Flow struct {
	Documents []FlowDocument
	Seeds     []workflow.Seed
}

// flowOf places each document of the model in its column and group.
func flowOf(m workflow.Model, findings []trace.Finding) Flow {
	var out Flow
	put := func(meta workflow.Meta, c Column, group string, old bool) {
		out.Documents = append(out.Documents, FlowDocument{ID: meta.ID, Column: c, Group: group, Old: old || meta.Header.Status == workflow.Deprecated})
	}
	corrected := map[workflow.ConceptID]bool{}
	for _, r := range m.Research {
		for _, id := range r.Corrects {
			corrected[id] = true
		}
	}
	for _, r := range m.Research {
		switch {
		case r.Header.Status == workflow.Deprecated:
			put(r.Meta, ResearchColumn, GroupDeprecated, true)
		case corrected[r.ID]:
			put(r.Meta, ResearchColumn, GroupCorrected, true)
		default:
			put(r.Meta, ResearchColumn, GroupCurrent, false)
		}
	}
	for _, d := range m.Decisions {
		switch {
		case d.Header.Status == workflow.Deprecated || d.SupersededBy != "":
			put(d.Meta, DecisionsColumn, GroupDeprecated, true)
		case d.State == workflow.Settled:
			put(d.Meta, DecisionsColumn, GroupSettled, false)
		case d.State == workflow.Paused:
			put(d.Meta, DecisionsColumn, GroupPaused, false)
		default:
			put(d.Meta, DecisionsColumn, GroupNeedsYou, false)
		}
	}
	if m.Plan != nil {
		put(m.Plan.Meta, PlanColumn, "", false)
	}
	open := map[workflow.ConceptID]bool{}
	for _, f := range findings {
		open[f.Critique] = open[f.Critique] || f.Open()
	}
	for _, c := range m.Critiques {
		switch {
		case c.Header.Status == workflow.Deprecated:
			put(c.Meta, CritiquesColumn, GroupDeprecated, true)
		case open[c.ID]:
			put(c.Meta, CritiquesColumn, GroupOpen, false)
		default:
			put(c.Meta, CritiquesColumn, GroupSettled, false)
		}
	}
	work := map[workflow.ConceptID]FlowDocument{}
	for _, w := range m.WorkItems {
		group := GroupNone
		switch {
		case w.Header.Status == workflow.Deprecated:
			group = GroupDeprecated
		case w.Kind == workflow.WorkPackage:
			group = string(w.ID)
		case isPackage(m, w.Parent):
			group = string(w.Parent)
		}
		put(w.Meta, WorkColumn, group, false)
		work[w.ID] = out.Documents[len(out.Documents)-1]
	}
	chain := func(meta workflow.Meta, c Column, item workflow.ConceptID) {
		of, known := work[item]
		if !known {
			of.Group = GroupNone
		}
		put(meta, c, of.Group, of.Old)
		out.Documents[len(out.Documents)-1].Work = item
	}
	for _, n := range m.ImplementationNotes {
		chain(n.Meta, ImplementationColumn, n.Work)
	}
	for _, v := range m.Verdicts {
		chain(v.Meta, VerdictsColumn, v.Work)
	}
	var deliveries []workflow.Meta
	byID := map[workflow.ConceptID]workflow.ConceptID{}
	for _, x := range m.CommitMessages {
		deliveries, byID[x.ID] = append(deliveries, x.Meta), x.Work
	}
	for _, x := range m.PullRequests {
		deliveries, byID[x.ID] = append(deliveries, x.Meta), x.Work
	}
	for _, x := range m.InlineComments {
		deliveries, byID[x.ID] = append(deliveries, x.Meta), x.Work
	}
	commit := map[workflow.ConceptID]int{}
	for _, w := range m.WorkItems {
		for i, c := range progress.Of(m, w).CommitMessages {
			commit[c.ID] = i
		}
	}
	slices.SortFunc(deliveries, func(a, b workflow.Meta) int {
		// The files of one commit-messages directory are adjacent in ID order,
		// so ordering them by their commits keeps the order of the column total.
		first, inA := commit[a.ID]
		second, inB := commit[b.ID]
		if inA && inB && path.Dir(string(a.ID)) == path.Dir(string(b.ID)) && first != second {
			return first - second
		}
		return ecma.Compare(string(a.ID), string(b.ID))
	})
	for _, d := range deliveries {
		chain(d, DeliveriesColumn, byID[d.ID])
	}
	if m.CloseOut != nil {
		put(m.CloseOut.Meta, CloseOutColumn, "", false)
		out.Seeds = m.CloseOut.Seeds
	}
	return out
}

// isPackage reports whether the concept ID names a work package file.
func isPackage(m workflow.Model, id workflow.ConceptID) bool {
	w, found := m.WorkItem(id)
	return found && w.Kind == workflow.WorkPackage
}
