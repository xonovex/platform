package screen

import (
	"strconv"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/screen/graph"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// Work is the work page: the count of each state, the legend, one section
// for each work package in package order and one for the items without a
// package, and the deprecated items.
type Work struct {
	States     []StateCount
	Legend     Legend
	Packages   []WorkPackage
	Deprecated []Entry
}

// StateCount is the number of items in one state.
type StateCount struct {
	Word  Value
	Count int
}

// Legend says what each state of an item and each word of the Validate step
// means.
type Legend struct {
	States []Meaning
	Proofs []Meaning
}

// Meaning is a word with the sentence that says what it means.
type Meaning struct {
	Word    Value
	Meaning string
}

// WorkPackage is the section of one work package: its title, state, file and
// next step, its items in dependency order and its dependency graph. The
// items without a package have no state, file or next step.
type WorkPackage struct {
	ID    string
	Title string
	State Value
	File  Value
	Next  []Value
	Rows  []WorkRow
	Graph *Graph
}

// WorkRow is one work item as a row: its state and age, its title, ID and
// meta line, its track, its next action and its dependencies.
type WorkRow struct {
	ID    string
	State Value
	Age   Value
	Title Value
	Code  string
	Meta  []Value
	Track []Step
	Next  []Value
	Deps  []Dep
}

// Step is one step of the track of an item: Implement, Validate or Deliver,
// with its word, the document that records it, and where it stands against
// the next action.
type Step struct {
	Label string
	Word  Value
	Link  Value
	Phase Phase
}

// Phase is where a step stands against the next action of the item.
type Phase string

const (
	// PhaseDone is a step before the next action.
	PhaseDone Phase = "done"
	// PhaseCurrent is the step of the next action.
	PhaseCurrent Phase = "current"
	// PhasePending is a step after the next action.
	PhasePending Phase = "pending"
)

// Dep is one dependency of an item, or one item that needs it: the item,
// whether it counts as done, and the words of its state.
type Dep struct {
	Name Value
	Done bool
	Word string
}

// workPage builds the work page.
func (s site) workPage(b *bundle) content {
	v := b.View
	page := Work{States: stateCounts(v.Counts), Legend: legend()}
	var c content
	inPackage, outside := 0, 0
	for _, p := range s.packages(b) {
		page.Packages = append(page.Packages, p)
		c.outline = append(c.outline, part(p.Title, p.ID))
		if p.State.Text == "" {
			outside += len(p.Rows)
		} else {
			inPackage += len(p.Rows)
		}
	}
	for _, w := range v.Model.WorkItems {
		if w.Header.Status == workflow.Deprecated {
			page.Deprecated = append(page.Deprecated, Entry{Main: []Value{b.link(w.ID)}, Meta: []Value{code(string(w.ID))}})
		}
	}
	if len(page.Deprecated) > 0 {
		c.outline = append(c.outline, part("Deprecated work items", "deprecated"))
	}
	c.head = Head{Eyebrow: []Value{text("Change: " + b.title())}, Title: workSection.label, Lead: []Value{text(workLead(len(v.Items), inPackage, outside, page.Packages))}}
	c.body = page
	return c
}

// workLead counts the items by where they sit.
func workLead(total, inPackage, outside int, packages []WorkPackage) string {
	switch {
	case total == 0:
		return "The change has no current work item."
	case inPackage == 0:
		return count(total, "work item", "work items") + ", none of them in a package."
	}
	var parts []string
	for _, p := range packages {
		if p.State.Text != "" && len(p.Rows) > 0 {
			parts = append(parts, itoa(len(p.Rows))+" in "+p.Title)
		}
	}
	if outside > 0 {
		parts = append(parts, itoa(outside)+" without a package")
	}
	return count(total, "work item", "work items") + ": " + joinAnd(parts) + "."
}

// stateCounts lists the states that have items, the furthest first.
func stateCounts(c snapshot.Counts) []StateCount {
	var out []StateCount
	for _, each := range itemStates {
		if n := c.States[each.state]; n > 0 {
			out = append(out, StateCount{Word: each.word, Count: n})
		}
	}
	return out
}

func legend() Legend {
	var out Legend
	for _, each := range itemStates[:len(itemStates)-1] {
		out.States = append(out.States, Meaning{Word: each.word, Meaning: each.meaning})
	}
	for _, each := range proofWords {
		out.Proofs = append(out.Proofs, Meaning{Word: each.word, Meaning: each.meaning})
	}
	return out
}

// packages builds the section of each work package in package order, then
// the items without a package when there are any.
func (s site) packages(b *bundle) []WorkPackage {
	v := b.View
	states := map[workflow.ConceptID]snapshot.Package{}
	for _, p := range v.Packages {
		states[p.ID] = p
	}
	groups := workpackage.Packages(v.Model)
	of := map[workflow.ConceptID]string{}
	for _, g := range groups {
		for _, w := range g.Items {
			of[w.ID] = packageTitle(g)
		}
	}
	var out []WorkPackage
	for _, g := range groups {
		order := g.Order()
		p := WorkPackage{ID: "package-" + slugOf(string(g.ID())), Title: packageTitle(g)}
		if g.File == nil {
			p.ID = "without-a-package"
		} else {
			state := states[g.ID()]
			p.State, p.File, p.Next = packageState(state.State), link("Package file", b.documentURL(g.ID())), b.packageNext(state.Next, len(order))
		}
		for _, w := range order {
			p.Rows = append(p.Rows, s.row(b, w))
		}
		if len(order) > 0 {
			p.Graph = b.packageGraph(p.ID, p.Title, order, of)
		}
		out = append(out, p)
	}
	return out
}

// packageTitle is the title of the file of a package, or names the items
// without a package.
func packageTitle(g workpackage.Package) string {
	if g.File == nil {
		return "Work items without a package"
	}
	return g.File.Header.Title
}

// row builds the row of one current work item.
func (s site) row(b *bundle, w workflow.WorkItem) WorkRow {
	item, _ := b.item(w.ID)
	p := provenance.Of(w.Meta)
	r := WorkRow{
		ID:    anchor("item", string(w.ID)),
		State: itemState(item.State),
		Age:   s.itemAge(b, item),
		Title: b.link(w.ID),
		Code:  string(w.ID),
		Track: track(b, item),
		Next:  b.nextAction(item),
	}
	for _, m := range []string{w.Team, w.Repository} {
		if m != "" {
			r.Meta = append(r.Meta, text(m))
		}
	}
	r.Meta = append(r.Meta, text("written by "+origin(p.Written)), text(verification(p).Text))
	for _, id := range w.DependsOn {
		r.Deps = append(r.Deps, b.dependency(id))
	}
	return r
}

// itemAge is the last change of any document of the item: its work file,
// its notes, its verdict or its delivery.
func (s site) itemAge(b *bundle, item snapshot.Item) Value {
	p := item.Progress
	metas := []workflow.Meta{p.Work.Meta}
	if p.Notes != nil {
		metas = append(metas, p.Notes.Meta)
	}
	if p.Verdict != nil {
		metas = append(metas, p.Verdict.Meta)
	}
	for _, c := range p.CommitMessages {
		metas = append(metas, c.Meta)
	}
	if p.PullRequest != nil {
		metas = append(metas, p.PullRequest.Meta)
	}
	var latest time.Time
	for _, m := range metas {
		if at := s.changed(b, m).At; at.After(latest) {
			latest = at
		}
	}
	return instant(latest, s.snapshot.At)
}

// track builds the three steps of an item. The step of the next action is
// current, the steps before it are done and the steps after it pending; an
// item that waits or is to define has no current step, and a delivered item
// has every step done.
func track(b *bundle, item snapshot.Item) []Step {
	p := item.Progress
	implement := Step{Label: "Implement", Word: word("not started", Neutral)}
	if item.Stage != progress.Defined {
		implement.Word = word("done", Positive)
	}
	if p.Notes != nil {
		implement.Link = link("Implementation notes", b.documentURL(p.Notes.ID))
	}
	validate := Step{Label: "Validate", Word: proofClass(item.Class)}
	if p.Verdict != nil {
		validate.Link = link("Verdict, "+spoken(p.Verdict.Source), b.documentURL(p.Verdict.ID))
	}
	deliver := Step{Label: "Deliver", Word: deliveryWord(item)}
	switch {
	case p.PullRequest != nil:
		deliver.Link = link("Pull request description", b.documentURL(p.PullRequest.ID))
	case len(p.CommitMessages) == 1:
		deliver.Link = link("Commit message", b.documentURL(p.CommitMessages[0].ID))
	case len(p.CommitMessages) > 1:
		deliver.Link = link("First of "+strconv.Itoa(len(p.CommitMessages))+" commit messages", b.documentURL(p.CommitMessages[0].ID))
	}
	steps := []Step{implement, validate, deliver}
	current := map[snapshot.ItemState]int{
		snapshot.ItemToImplement: 0,
		snapshot.ItemFailing:     0,
		snapshot.ItemToValidate:  1,
		snapshot.ItemToDeliver:   2,
		snapshot.ItemToApply:     2,
		snapshot.ItemDelivered:   len(steps),
	}
	at, has := current[item.State]
	for i := range steps {
		switch {
		case !has || i > at:
			steps[i].Phase = PhasePending
		case i == at:
			steps[i].Phase = PhaseCurrent
		default:
			steps[i].Phase = PhaseDone
		}
	}
	return steps
}

// deliveryWord is the word of the Deliver step.
func deliveryWord(item snapshot.Item) Value {
	switch {
	case item.Next.Step == next.Done:
		return word("delivered", Positive)
	case item.Next.Reason == next.VerdictAfterDelivery, item.Next.Reason == next.DeliveryUnmatched:
		return word("out of date", Attention)
	case len(item.Progress.CommitMessages) > 0, item.Progress.PullRequest != nil:
		return word("prepared", Positive)
	}
	return word("not prepared", Neutral)
}

// dependency is one dependency of an item: done when its proof counts as
// done for the items that depend on it, with the state that keeps it from
// being done.
func (b *bundle) dependency(id workflow.ConceptID) Dep {
	d := Dep{Name: b.link(id)}
	item, current := b.item(id)
	_, known := b.documents[id]
	switch {
	case current && item.Proof.Done():
		d.Done, d.Word = true, "done"
		if item.Class == snapshot.Accepted {
			d.Word = "done (accepted)"
		}
	case current:
		d.Word = "not done (" + itemState(item.State).Text + ")"
	case known:
		d.Word = "not done (deprecated)"
	default:
		d.Word = "not in the bundle"
	}
	return d
}

// reasons explain a next step in the words that follow its skill.
var reasons = map[next.Reason]string{
	next.Unverifiable:         "a criterion does not say how it is verified",
	next.NoRepository:         "the item names no repository",
	next.VerdictIncomplete:    "the verdict has no result for a criterion",
	next.SelfChecked:          "the implementer wrote the verdict",
	next.WorkChanged:          "the work changed after the verdict",
	next.NotesMissing:         "the implementation notes are missing",
	next.VerdictAfterDelivery: "the verdict is newer than the delivery",
	next.DeliveryUnmatched:    "the pull request description matches no verdict",
}

// actions are the verbs of the next step of an item, by its step.
var actions = map[next.Step]string{
	next.DefineWork:      "Define the item",
	next.SettleQuestions: "Settle the decisions it waits on",
	next.ImplementWork:   "Implement the item",
	next.ValidateWork:    "Validate the item",
	next.PrepareDelivery: "Prepare the delivery",
}

// nextAction is the sentence of the next action of an item, with its skill
// as code and the documents it names as links.
func (b *bundle) nextAction(item snapshot.Item) []Value {
	n := item.Next
	switch n.Step {
	case next.Wait:
		var on []Value
		for _, blocker := range n.Blockers {
			on = append(on, b.link(blocker.Work))
		}
		return append(append([]Value{text("Waits on ")}, joined(on)...), text("."))
	case next.ApplyDelivery:
		return []Value{text("Apply the delivery: commit the change and open the pull request.")}
	case next.Done:
		return []Value{text("Nothing to do. The delivery is done.")}
	case next.Nothing:
		return []Value{text("Nothing to do. The item is deprecated.")}
	}
	verb := actions[n.Step]
	if n.Reason == next.VerdictFails {
		verb = "Fix the item"
	}
	out := []Value{text(verb + " ("), code(n.Step.Skill()), text(")")}
	switch {
	case n.Reason == next.WaitsOnDecisions:
		out = append(append(append(out, text(": ")), joined(b.links(n.Decisions))...), text("."))
	case n.Reason == next.VerdictFails:
		out = append(out, text(": "+joinAnd(n.Criteria)+" "+plural(len(n.Criteria), "fails.", "fail.")))
	case n.Reason == next.VerdictAccepted:
		out = append(append(out, text(". ")), b.acceptances(item.Progress)...)
	case reasons[n.Reason] != "":
		out = append(out, text(": "+reasons[n.Reason]+"."))
	default:
		out = append(out, text("."))
	}
	return out
}

// acceptances say which decision accepts which criteria of an item, such as
// "Latency kept accepts c2."
func (b *bundle) acceptances(p progress.Item) []Value {
	var order []workflow.ConceptID
	by := map[workflow.ConceptID][]string{}
	for _, c := range p.Criteria {
		if c.Accepted() {
			if by[c.AcceptedBy] == nil {
				order = append(order, c.AcceptedBy)
			}
			by[c.AcceptedBy] = append(by[c.AcceptedBy], c.Criterion.ID)
		}
	}
	var out []Value
	for i, id := range order {
		if i > 0 {
			out = append(out, text(" "))
		}
		out = append(out, b.link(id), text(" accepts "+joinAnd(by[id])+"."))
	}
	return out
}

// packageNext is the sentence of the next step of a work package with items
// current items.
func (b *bundle) packageNext(n next.Next, items int) []Value {
	skill := func(verb string, s next.Step, after string) []Value {
		return []Value{text(verb + " ("), code(s.Skill()), text(")" + after)}
	}
	switch n.Step {
	case next.Wait:
		return append([]Value{text("Waits on " + numbered(len(n.Items), items, "work item", "work items") + ". Then validate the package (")}, code(next.ValidatePackage.Skill()), text(")."))
	case next.DefineWork:
		return skill("Define the work items of the package", n.Step, ".")
	case next.WritePlan:
		return skill("Write the plan", n.Step, ". The package is validated against its success criteria.")
	case next.RevisePlan:
		return skill("Add success criteria to the plan", n.Step, ". The package is validated against them.")
	case next.ValidatePackage:
		return skill("Validate the package", n.Step, ".")
	case next.Done:
		return []Value{text("Nothing to do. A close-out record closes the package.")}
	}
	return []Value{text("Nothing to do. The package is deprecated.")}
}

// packageGraph is the dependency graph of the items of one package. A
// dependency in another package is a node of its own, marked with the title
// of its package; an edge leads from the dependency to the item that waits on
// it, and is done when the dependency counts as done.
func (b *bundle) packageGraph(id, title string, items []workflow.WorkItem, of map[workflow.ConceptID]string) *Graph {
	var nodes []graph.Node
	var shown []Node
	index := map[workflow.ConceptID]int{}
	add := func(w workflow.ConceptID, external string) int {
		if i, found := index[w]; found {
			return i
		}
		index[w] = len(nodes)
		status := "not in the bundle"
		tone := Attention
		if item, current := b.item(w); current {
			status, tone = itemState(item.State).Text, itemState(item.State).Tone
			if item.Class == snapshot.Accepted {
				status += ", accepted"
			}
		} else if _, known := b.documents[w]; known {
			status, tone = "deprecated", Neutral
		}
		if external != "" {
			status += ", " + external
		}
		name := b.link(w)
		nodes = append(nodes, graph.Node{Title: name.Text, Status: status})
		shown = append(shown, Node{URL: name.URL, Title: name.Text, Status: status, Tone: tone, External: external})
		return len(nodes) - 1
	}
	for _, w := range items {
		add(w.ID, "")
	}
	var edges []graph.Edge
	var done []Edge
	for _, w := range items {
		for _, on := range w.DependsOn {
			external := ""
			if _, inside := index[on]; !inside && of[on] != "" {
				external = "in " + of[on]
			}
			edges = append(edges, graph.Edge{From: add(on, external), To: index[w.ID]})
			done = append(done, Edge{Done: b.dependency(on).Done})
		}
	}
	caption := "Dependency graph of " + title
	if id == "without-a-package" {
		caption = "Dependency graph of the work items without a package"
	}
	return &Graph{
		ID:        "graph-" + id,
		Caption:   caption,
		Describes: "items-" + id,
		Layout:    graph.Lay(nodes, edges, graph.Options{}),
		Nodes:     shown,
		Edges:     done,
	}
}
