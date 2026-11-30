// Package flowtest builds in memory the read of a bundle with the shape of
// the largest bundle that the flow page has to show: the counts of
// documents and links of the viewer change, measured from its files.
package flowtest

import (
	"fmt"
	"slices"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/bundle"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// The shape of the large bundle.
const (
	// Decisions is the number of current decisions, all settled.
	Decisions = 39
	// Deprecated is the number of deprecated decisions, each superseded by a
	// current one.
	Deprecated = 21
	// Items is the number of work items, none in a work package, each with
	// its notes and its verdict.
	Items = 17
	// Seeds is the number of follow-up seeds of the close-out.
	Seeds = 4
	// Answers is the number of questions of the research that decisions
	// answer.
	Answers = 10
	// Critiques is the number of critiques of the plan.
	Critiques = 2
	// CitedCritiques is the number of decisions that cite each critique.
	CitedCritiques = 13
	// DecisionOrder is the number of links of the order between current
	// decisions, in DecisionLevels levels.
	DecisionOrder  = 48
	DecisionLevels = 6
	// ItemOrder is the number of links of the order between work items, in
	// ItemLevels levels.
	ItemOrder  = 26
	ItemLevels = 11
	// Applies is the number of decisions that the work items apply.
	Applies = 84
	// UsedInCode is the number of decision notes of the implementation notes.
	UsedInCode = 42
	// Between is the number of links between documents of two columns that
	// the default families hold.
	Between = Answers + 1 + Critiques + Critiques*CitedCritiques + Applies + UsedInCode + 2*Items + 1 + Seeds
)

// Large is the read of the large bundle at the path, made at the instant.
// Every list of its model is in concept ID order, as a read gives it.
func Large(at string, made time.Time) snapshot.Read {
	m := workflow.Model{}
	meta := func(id, title string) workflow.Meta {
		return workflow.Meta{ID: workflow.ConceptID(id), Path: id + ".md", Header: workflow.Header{Title: title, Generated: workflow.Event{By: "agent", At: made}}}
	}
	decision := func(i int) workflow.ConceptID {
		return workflow.ConceptID(fmt.Sprintf("decisions/d%02d-dkdk", i%Decisions+1))
	}
	item := func(i int) workflow.ConceptID { return workflow.ConceptID(fmt.Sprintf("work/w%02d-wkwk", i+1)) }

	research := workflow.Research{Meta: meta("research/whole-bundle-view-rkrk", "Whole bundle view")}
	for q := range Answers {
		research.Questions = append(research.Questions, workflow.Question{ID: fmt.Sprintf("q%d", q+1), Text: "Question"})
	}
	m.Research = []workflow.Research{research}

	plan := workflow.Plan{Meta: meta("plan", "Large bundle")}
	plan.Header.Sources = []workflow.Source{{Resource: "/" + string(research.ID) + ".md"}}
	m.Plan = &plan

	for i := range Decisions {
		d := workflow.Decision{Meta: meta(string(decision(i)), fmt.Sprintf("Decision %02d", i+1)), State: workflow.Settled}
		if i < Answers {
			d.Answers = []workflow.Answer{{Research: research.ID, Question: fmt.Sprintf("q%d", i+1)}}
		}
		// Seven decisions in a level make six levels; each decision after the
		// first level depends on the one a level before it, and every second
		// one on the one before that too, up to DecisionOrder links.
		if i >= 7 {
			d.DependsOn = append(d.DependsOn, decision(i-7))
		}
		if i >= 8 && i%2 == 0 {
			d.DependsOn = append(d.DependsOn, decision(i-8))
		}
		if critique := (i - Answers - 1) / CitedCritiques; i > Answers && critique < Critiques {
			d.Header.Sources = []workflow.Source{{Resource: fmt.Sprintf("/critiques/round-%d-ckck.md", critique+1)}}
		}
		m.Decisions = append(m.Decisions, d)
	}
	for i := range Deprecated {
		d := workflow.Decision{Meta: meta(fmt.Sprintf("decisions/old%02d-dkdk", i+1), fmt.Sprintf("Old decision %02d", i+1)), State: workflow.Settled, SupersededBy: decision(i)}
		d.Header.Status = workflow.Deprecated
		m.Decisions = append(m.Decisions, d)
	}

	for c := range Critiques {
		x := workflow.Critique{Meta: meta(fmt.Sprintf("critiques/round-%d-ckck", c+1), fmt.Sprintf("Round %d", c+1)), Plan: "plan"}
		if c > 0 {
			x.Header.Sources = []workflow.Source{{Resource: "/critiques/round-1-ckck.md"}}
		}
		m.Critiques = append(m.Critiques, x)
	}

	for i := range Items {
		w := workflow.WorkItem{Meta: meta(string(item(i)), fmt.Sprintf("Work item %02d", i+1)), Kind: workflow.Item, Repository: "platform", Readiness: workflow.Ready}
		// Eleven items in a chain give eleven levels, each item of the chain
		// after the second also depending on the item two before it; the
		// other items hang off the start of the chain.
		switch {
		case i >= 2 && i < ItemLevels:
			w.DependsOn = append(w.DependsOn, item(i-1), item(i-2))
		case i == 1, i == ItemLevels:
			w.DependsOn = append(w.DependsOn, item(0))
		case i == ItemLevels+1:
			w.DependsOn = append(w.DependsOn, item(1), item(ItemLevels))
		case i > ItemLevels:
			w.DependsOn = append(w.DependsOn, item(i-ItemLevels))
		}
		for t := range 5 {
			if i*5+t < Applies {
				w.Decisions = append(w.Decisions, decision(i*5+t))
			}
		}
		m.WorkItems = append(m.WorkItems, w)
		notes := workflow.ImplementationNotes{Meta: meta(fmt.Sprintf("implementation/w%02d-wkwk/notes", i+1), fmt.Sprintf("Notes of work item %02d", i+1)), Work: w.ID}
		for t := range 3 {
			if t < 2 || i < UsedInCode-2*Items {
				notes.DecisionNotes = append(notes.DecisionNotes, workflow.DecisionNote{Decision: decision(i*5 + t), Location: fmt.Sprintf("src/w%02d.go:%d", i+1, t+1)})
			}
		}
		m.ImplementationNotes = append(m.ImplementationNotes, notes)
		m.Verdicts = append(m.Verdicts, workflow.Verdict{Meta: meta(fmt.Sprintf("verdicts/w%02d-wkwk", i+1), fmt.Sprintf("Verdict of work item %02d", i+1)), Work: w.ID})
	}

	closeOut := workflow.CloseOut{Meta: meta("close-out", "Close-out"), Plan: "plan", Result: workflow.PartlyMet}
	for s := range Seeds {
		closeOut.Seeds = append(closeOut.Seeds, workflow.Seed{Title: fmt.Sprintf("Follow-up %d", s+1)})
	}
	m.CloseOut = &closeOut

	byID := func(a, b workflow.Meta) int { return ecma.Compare(string(a.ID), string(b.ID)) }
	slices.SortFunc(m.Decisions, func(a, b workflow.Decision) int { return byID(a.Meta, b.Meta) })
	return snapshot.Read{Path: at, Result: bundle.Result{Model: &m}, Times: map[string]time.Time{}}
}
