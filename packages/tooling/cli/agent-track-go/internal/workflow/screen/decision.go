package screen

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// Decision is the page of a decision: the opening section of its body, which
// states the decision, then the rest of the body, whose top headings are
// parts of the page as the statement is, then the work items that apply the
// decision, what it accepts and the questions it answers. Without says in
// one sentence which of these it has none of. The body of the Record is the
// rest; a body without an opening section is whole under its heading.
type Decision struct {
	Record
	Text    Body
	Applies Listing
	Accepts Listing
	Answers Listing
	Without string
}

// Notes is the page of the implementation notes of a work item.
type Notes struct {
	Record
	Tasks         []Fact
	DecisionNotes []Fact
	Checks        []Fact
	SelfChecks    []Fact
}

func (s site) decisionsSection(b *bundle) content {
	all := b.View.Model.Decisions
	if len(all) == 0 {
		return content{body: DecisionsSection{Empty: &Empty{Title: "No decision", Text: one(text("A decision records the answer to one question of the change. The bundle has none yet."))}}}
	}
	applies := map[workflow.ConceptID]int{}
	waits := map[workflow.ConceptID][]Value{}
	for _, w := range b.View.Model.WorkItems {
		for _, id := range w.Decisions {
			applies[id]++
		}
		for _, id := range w.WaitsOn {
			waits[id] = append(waits[id], b.link(w.ID), b.workState(w.ID))
		}
	}
	var page DecisionsSection
	var found [][]Trait
	var settled, deprecated []workflow.Decision
	for _, d := range all {
		switch state := decisionState(d); state.Text {
		case "deprecated":
			deprecated = append(deprecated, d)
		case "settled":
			settled = append(settled, d)
		default:
			card := s.openDecision(b, d, state, waits[d.ID])
			page.Open.Cards = append(page.Open.Cards, card)
			found = append(found, card.Traits)
		}
	}
	open := len(page.Open.Cards)
	page.Summary.Meters = []TitledMeter{{
		Title: count(len(all), "decision", "decisions"),
		Meter: NewMeter("Decisions by state", []MeterPart{
			{Word: word("settled", Positive), Count: len(settled), URL: target(len(settled), "settled")},
			{Word: word("not settled", Attention), Count: open, URL: target(open, "needs-you")},
			{Word: word("deprecated", Neutral), Count: len(deprecated), URL: target(len(deprecated), "deprecated")},
		}),
	}}
	var parts []NavEntry
	if open > 0 {
		page.Open.Section = Section{ID: "needs-you", Title: "Needs you", Count: itoa(open)}
		parts = append(parts, page.Open.Section.entry())
	}
	if len(settled) > 0 {
		list, origin := settledList(b, settled, applies)
		page.Summary.Note = one(text(origin))
		page.Settled = Listing{
			Section: Section{ID: "settled", Title: "Settled", Count: itoa(len(settled)), Note: one(text("The newest first. In one day, the decision that the most work items apply comes first."))},
			List:    list,
		}
		found = append(found, traits(list)...)
		parts = append(parts, page.Settled.Section.entry())
	}
	if len(deprecated) > 0 {
		slices.SortStableFunc(deprecated, func(x, y workflow.Decision) int { return strings.Compare(x.Header.Title, y.Header.Title) })
		var rows []ListRow
		for _, d := range deprecated {
			var by []Value
			if d.SupersededBy != "" {
				by = one(b.link(d.SupersededBy))
			}
			rows = append(rows, ListRow{Traits: decisionTraits("deprecated"), Cells: cells(one(b.link(d.ID)), by)})
		}
		page.Deprecated = Folded{
			Fold: Fold{ID: "deprecated", Title: "Deprecated decisions", Count: itoa(len(deprecated))},
			List: List{Caption: "The deprecated decisions and the decision that replaces each", Columns: []Column{{"Decision", Title}, {"Replaced by", Wide}}, Groups: ungrouped(rows), Quiet: true},
		}
		found = append(found, traits(page.Deprecated.List)...)
		parts = append(parts, part("Deprecated", page.Deprecated.Fold.ID))
	}
	page.Filter = newFilter("decision", "decisions", []facet{decisionStates}, found)
	return content{body: page, outline: parts}
}

// decisionStates is the facet of the state of a decision, in the order of
// the meter of the page. A decision that is not settled and not deprecated
// has the state "not settled", whatever its own word is.
var decisionStates = facet{label: "State", order: []string{"settled", "not settled", "deprecated"}}

// decisionTraits are the traits of a decision of the state.
func decisionTraits(state string) []Trait { return []Trait{trait(decisionStates.label, state)} }

// target is the link to a part of the page, and no link when the part has no
// member and so does not show.
func target(n int, id string) string {
	if n == 0 {
		return ""
	}
	return "#" + id
}

// openDecision is the card of a decision that is not settled.
func (s site) openDecision(b *bundle, d workflow.Decision, state Value, waits []Value) OpenDecision {
	card := OpenDecision{Title: b.link(d.ID), State: state, Text: d.Header.Description, Traits: decisionTraits("not settled")}
	if d.Owner != "" {
		card.Facts = append(card.Facts, Fact{Label: "Owner", Values: one(text(d.Owner))})
	}
	if len(waits) > 0 {
		card.Facts = append(card.Facts, Fact{Label: "Waits on it", Values: waits})
	}
	card.Facts = append(card.Facts, Fact{Label: "Changed", Values: one(s.changed(b, d.Meta))})
	return card
}

// settledAt is the instant at which a decision was settled: its last
// verification, or its generation when no one verified it.
func settledAt(d workflow.Decision) time.Time {
	var at time.Time
	for _, v := range d.Header.Verified {
		if v.At.After(at) {
			at = v.At
		}
	}
	if at.IsZero() {
		return d.Header.Generated.At
	}
	return at
}

// settledList is the list of the settled decisions and the sentence that
// says their origin one time. The decisions are grouped by the day of
// settling, the newest day first; in a day the decision that the most work
// items apply comes first, and the title orders the rest.
func settledList(b *bundle, settled []workflow.Decision, applies map[workflow.ConceptID]int) (List, string) {
	metas := make([]workflow.Meta, len(settled))
	top := 0
	for i, d := range settled {
		metas[i] = d.Meta
		top = max(top, applies[d.ID])
	}
	origin := sayOnce("settled decision", metas, true)
	type dated struct {
		day string
		row ListRow
		d   workflow.Decision
	}
	rows := make([]dated, len(settled))
	for i, d := range settled {
		var accepts []Value
		if n := len(d.Accepts); n > 0 {
			accepts = one(text(count(n, "criterion", "criteria")))
		}
		rows[i] = dated{day: settledAt(d).UTC().Format(time.DateOnly), d: d, row: ListRow{Traits: decisionTraits("settled"), Cells: []ListCell{{Values: append(one(b.link(d.ID)), origin.Differs[i]...)}, measure(applies[d.ID], top, "work items", ""), {Values: accepts}}}}
	}
	slices.SortStableFunc(rows, func(x, y dated) int {
		return cmp.Or(strings.Compare(y.day, x.day), cmp.Compare(applies[y.d.ID], applies[x.d.ID]), strings.Compare(x.d.Header.Title, y.d.Header.Title))
	})
	list := List{Caption: "The settled decisions by the day of settling, the newest first", Columns: []Column{{"Decision", Title}, {"Work items", Measure}, {"Accepts", Note}}}
	for _, r := range rows {
		if n := len(list.Groups); n == 0 || list.Groups[n-1].ID != "settled-"+r.day {
			list.Groups = append(list.Groups, ListGroup{ID: "settled-" + r.day, Title: one(text("Settled on " + r.day))})
		}
		g := &list.Groups[len(list.Groups)-1]
		g.Rows = append(g.Rows, r.row)
		g.Count = count(len(g.Rows), "decision", "decisions")
	}
	return list, origin.Sentence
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
	text := textParts(page.Body)
	if opening, found := markdown.OpeningOf(page.Body.Markdown, page.Body.Resolver); found {
		page.Text = page.Body
		page.Text.Heading, page.Text.ID, page.Text.Part = opening.Heading.Text, opening.Heading.ID, markdown.Opening
		page.Text.Outline = markdown.Outline(page.Body.Markdown, page.Body.Resolver, markdown.Opening)
		page.Body.Heading, page.Body.Part, page.Body.Outline = "", markdown.Rest, markdown.Outline(page.Body.Markdown, page.Body.Resolver, markdown.Rest)
		text = []NavEntry{part(opening.Heading.Text, opening.Heading.ID)}
		for _, h := range page.Body.Outline {
			if h.Level <= opening.Heading.Level {
				text = append(text, part(h.Text, h.ID))
			}
		}
		if !opening.More {
			page.Body = Body{}
		}
	}
	var parts []NavEntry
	standing := progress.StandingOf(x)
	var accepts, applies, answers []ListRow
	for _, a := range x.Accepts {
		item, current, c := b.criterion(a)
		work := []Value{b.link(a.Work)}
		if current {
			work = append(work, itemState(item.State))
		}
		result := b.result(c)
		accepts = append(accepts, ListRow{Cells: []ListCell{
			{Values: work},
			{Values: []Value{link(a.Criterion, b.documentURL(a.Work)+"#"+anchor("criterion", a.Criterion))}},
			{Result: &result},
			{Values: []Value{acceptance(x.ID, standing, current, c)}},
		}})
	}
	for _, w := range b.View.Model.WorkItems {
		if slices.Contains(w.Decisions, x.ID) {
			applies = append(applies, ListRow{Cells: cells(one(b.link(w.ID)), one(b.workState(w.ID)))})
		}
	}
	for _, a := range x.Answers {
		answers = append(answers, ListRow{Cells: cells(one(b.answered(a)), one(b.link(a.Research)))})
	}
	var without []string
	if len(applies) > 0 {
		page.Applies = Listing{
			Section: Section{ID: "applies", Title: "Applies to", Count: itoa(len(applies))},
			List:    List{Caption: "The work items that apply the decision", Columns: []Column{{"Work item", Title}, {"State", Note}}, Groups: ungrouped(applies), Headless: true},
		}
		parts = append(parts, page.Applies.Section.entry())
	} else {
		without = append(without, "applies to no work item")
	}
	if len(accepts) > 0 {
		page.Accepts = Listing{
			Section: Section{ID: "accepts", Title: "Accepts", Count: itoa(len(accepts))},
			List:    List{Caption: "The criteria this decision accepts and the result of the latest verdict", Columns: []Column{{"Work item", Title}, {"Criterion", Key}, {"Result now", Note}, {"Acceptance", Wide}}, Groups: ungrouped(accepts)},
		}
		parts = append(parts, page.Accepts.Section.entry())
	} else {
		without = append(without, "accepts no criterion")
	}
	if len(answers) > 0 {
		page.Answers = Listing{
			Section: Section{ID: "answers", Title: "Answers", Count: itoa(len(answers))},
			List:    List{Caption: "The questions of research that the decision answers", Columns: []Column{{"Question", Title}, {"Research file", Plain}}, Groups: ungrouped(answers), Headless: true},
		}
		parts = append(parts, page.Answers.Section.entry())
	} else {
		without = append(without, "answers no question of research")
	}
	if len(without) > 0 {
		page.Without = "This decision " + joinAnd(without) + "."
	}
	h := s.head(b, d)
	h.State = decisionState(x)
	return content{head: h, body: page, outline: append(append(text, parts...), about())}
}

// workState is the state of a work item, which is deprecated when the
// bundle has no current item for it.
func (b *bundle) workState(id workflow.ConceptID) Value {
	if item, has := b.item(id); has {
		return itemState(item.State)
	}
	return itemState(snapshot.ItemDeprecated)
}

// answered is the question of research that a decision answers, as a link to
// the question on the page of its research file. A question that the
// research does not hold shows as its ID.
func (b *bundle) answered(a workflow.Answer) Value {
	for _, q := range b.View.Trace.Questions {
		if q.Research == a.Research && q.Question.ID == a.Question {
			return link(q.Question.Text, b.documentURL(a.Research)+"#"+anchor("question", a.Question))
		}
	}
	return code(a.Question)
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
	var parts []NavEntry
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
