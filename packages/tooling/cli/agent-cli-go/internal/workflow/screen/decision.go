package screen

import (
	"slices"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// Decision is the page of a decision: the opening section of its body, which
// states the decision, what it accepts, the questions it answers and the
// work items that apply it. The body of the Record is the rest.
type Decision struct {
	Record
	Text    Body
	Accepts Table
	Answers []Entry
	Applies []Entry
}

// Notes is the page of the implementation notes of a work item.
type Notes struct {
	Record
	Tasks         []Fact
	DecisionNotes []Fact
	Checks        []Fact
	SelfChecks    []Fact
}

func (s site) decision(b *bundle, d document, x workflow.Decision) content {
	var notices []Notice
	if x.SupersededBy != "" || x.Header.Status == workflow.Deprecated {
		notice := []Value{text("This decision is deprecated.")}
		if x.SupersededBy != "" {
			notice = []Value{b.link(x.SupersededBy), text(" supersedes this decision.")}
		}
		var withdrawn []string
		for _, a := range x.Accepts {
			if _, _, c := b.criterion(a); !c.Accepted() {
				withdrawn = append(withdrawn, a.Criterion)
			}
		}
		if len(withdrawn) > 0 {
			notice = append(notice, text(" Its "+plural(len(withdrawn), "acceptance", "acceptances")+" of "+joinAnd(withdrawn)+" "+plural(len(withdrawn), "is", "are")+" withdrawn."))
		}
		notices = append(notices, Notice{Tone: Attention, Text: notice})
	}
	page := Decision{Record: s.record(b, d, notices, Fact{Label: "Owner", Values: []Value{text(x.Owner)}})}
	var parts []NavEntry
	if opening, found := markdown.OpeningOf(page.Body.Markdown, page.Body.Resolver); found {
		page.Text = page.Body
		page.Text.Heading, page.Text.ID, page.Text.Part = opening.Heading.Text, opening.Heading.ID, markdown.Opening
		page.Text.Outline = markdown.Outline(page.Body.Markdown, page.Body.Resolver, markdown.Opening)
		page.Body.Part, page.Body.Outline = markdown.Rest, markdown.Outline(page.Body.Markdown, page.Body.Resolver, markdown.Rest)
		if !opening.More {
			page.Body = Body{}
		}
		parts = append(parts, part(opening.Heading.Text, opening.Heading.ID))
	}
	standing := progress.StandingOf(x)
	page.Accepts = Table{Caption: "The criteria this decision accepts and the result of the latest verdict", Columns: []Column{{"Work item", Prose}, {"Criterion", Key}, {"Result now", Status}, {"Acceptance", Status}}}
	for _, a := range x.Accepts {
		item, current, c := b.criterion(a)
		work := []Value{b.link(a.Work)}
		if current {
			work = append(work, itemState(item.State))
		}
		result := b.result(c)
		page.Accepts.Rows = append(page.Accepts.Rows, Row{Cells: []Cell{
			{Values: work},
			{Values: []Value{link(a.Criterion, b.documentURL(a.Work)+"#"+anchor("criterion", a.Criterion))}},
			{Result: &result},
			{Values: []Value{acceptance(x.ID, standing, current, c)}},
		}})
	}
	for _, a := range x.Answers {
		page.Answers = append(page.Answers, Entry{Main: []Value{b.link(a.Research)}, Meta: []Value{code(a.Question)}})
	}
	for _, w := range b.View.Model.WorkItems {
		if slices.Contains(w.Decisions, x.ID) {
			entry := Entry{Main: []Value{b.link(w.ID)}}
			if item, has := b.item(w.ID); has {
				entry.Main = append(entry.Main, itemState(item.State))
			}
			page.Applies = append(page.Applies, entry)
		}
	}
	if len(page.Accepts.Rows) > 0 {
		parts = append(parts, part("Accepts", "accepts"))
	}
	if len(page.Answers) > 0 {
		parts = append(parts, part("Answers", "answers"))
	}
	if len(page.Applies) > 0 {
		parts = append(parts, part("Applies to", "applies"))
	}
	parts = append(parts, part("Details", "details"))
	h := s.head(b, d)
	h.State = decisionState(x)
	return content{head: h, body: page, outline: outline(parts, page.Record)}
}

// criterion is the item of an acceptance, whether it is current, and the
// criterion it accepts with its result in the latest verdict.
func (b *bundle) criterion(a workflow.Acceptance) (snapshot.Item, bool, progress.Criterion) {
	item, current := b.item(a.Work)
	for _, c := range item.Progress.Criteria {
		if c.Criterion.ID == a.Criterion {
			return item, current, c
		}
	}
	return item, current, progress.Criterion{}
}

// acceptance says whether the acceptance of a criterion by the decision
// holds: in force, withdrawn or without effect, or that nothing is accepted
// yet because the criterion has no failure.
func acceptance(id workflow.ConceptID, standing progress.Standing, current bool, c progress.Criterion) Value {
	switch {
	case standing != progress.InForce:
		return word(standings[standing], Neutral)
	case !current:
		return word("no effect: the work item is deprecated", Neutral)
	case c.AcceptedBy == id:
		return word(standings[progress.InForce], Positive)
	case c.Accepted():
		return word("no effect: another decision accepts it", Neutral)
	case c.Outcome == "":
		return word("no verdict yet", Neutral)
	}
	return word("no effect: the criterion passes", Neutral)
}

func (s site) notes(b *bundle, d document, n workflow.ImplementationNotes) content {
	page := Notes{Record: s.record(b, d, nil,
		Fact{Label: "Work item", Values: []Value{b.link(n.Work)}},
		Fact{Label: "Branch", Values: []Value{code(n.Branch)}},
		Fact{Label: "Worktree", Values: []Value{code(n.Worktree)}},
	)}
	for _, t := range n.Tasks {
		page.Tasks = append(page.Tasks, Fact{Label: t.ID, Values: []Value{text(t.Concern + ": " + t.Summary)}})
	}
	for _, x := range n.DecisionNotes {
		page.DecisionNotes = append(page.DecisionNotes, Fact{Label: b.link(x.Decision).Text, Values: []Value{code(x.Location), text(x.Note)}})
	}
	for _, c := range n.Checks {
		page.Checks = append(page.Checks, Fact{Label: c.Command, Values: []Value{text(c.Result)}})
	}
	for _, c := range n.SelfChecks {
		page.SelfChecks = append(page.SelfChecks, Fact{Label: c.Criterion, Values: []Value{text(spoken(c.Result))}})
	}
	h := s.head(b, d)
	h.Title = "Notes of " + b.link(n.Work).Text
	h.State = itemState(snapshot.ItemDeprecated)
	if item, has := b.item(n.Work); has {
		h.State = itemState(item.State)
	}
	h.Meta = append([]Value{b.link(n.Work)}, h.Meta...)
	parts := []NavEntry{part("Details", "details")}
	for _, each := range []struct {
		label, id string
		facts     []Fact
	}{{"Tasks", "tasks", page.Tasks}, {"Decision notes", "decision-notes", page.DecisionNotes}, {"Checks", "checks", page.Checks}, {"Self-checks", "self-checks", page.SelfChecks}} {
		if len(each.facts) > 0 {
			parts = append(parts, part(each.label, each.id))
		}
	}
	return content{head: h, body: page, outline: outline(parts, page.Record)}
}
