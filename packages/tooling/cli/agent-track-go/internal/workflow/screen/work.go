package screen

import (
	"strconv"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/next"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen/graph"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// Work is the work page: the summary of the current items, the legend, one
// section for each work package in package order and one for the items
// without a package, and the deprecated items. The filter of a long page
// finds an item in every package.
type Work struct {
	Summary    WorkSummary
	Legend     Legend
	Filter     *Filter
	Packages   []WorkPackage
	Deprecated []Entry
}

// WorkSummary is the current items as two sets: by state, with what the
// reader does next for each state, and by the word of each step.
type WorkSummary struct {
	States Meter
	Steps  []StepTotal
}

// StepTotal is one step of the track with the number of items that have
// each of its words.
type StepTotal struct {
	Label string
	Words []StepCount
}

// StepCount is the number of items with one word of a step, and the mark of
// that word.
type StepCount struct {
	Mark  Mark
	Word  string
	Count int
}

// Legend says what each state of an item, each word of the Validate step
// and each mark of a step means.
type Legend struct {
	States []Meaning
	Proofs []Meaning
	Marks  []MarkMeaning
}

// Meaning is a word with the sentence that says what it means.
type Meaning struct {
	Word    Value
	Meaning string
}

// MarkMeaning is a mark with the sentence that says what it means.
type MarkMeaning struct {
	Mark    Mark
	Meaning string
}

// WorkPackage is the section of one work package: its title, state, file and
// next step, its items in dependency order, what all of them share, and its
// dependency graph. The items without a package have no state, file or next
// step.
type WorkPackage struct {
	ID     string
	Title  string
	State  Value
	File   Value
	Next   []Value
	Rows   []WorkRow
	Shared string
	Graph  *Graph
}

// WorkRow is one work item as a row: its state, its title, the facts that
// not every row of its package shares, its track, the age of its last
// change, and the note that says how the item differs from the next action
// of its state. Usual is whether most rows of the list have the state.
// Traits are what a filter matches.
type WorkRow struct {
	ID     string
	Traits []Trait
	State  Value
	Usual  bool
	Age    Value
	Title  Value
	Meta   []Value
	Track  []Step
	Note   []Value
}

// Step is one step of the track of an item: Implement, Validate or Deliver,
// with its word, its mark, the document that records it, and whether it is
// the step of the next action. Usual is whether most rows of a list have
// the word in this step.
type Step struct {
	Label   string
	Word    Value
	Mark    Mark
	Link    Value
	Current bool
	Usual   bool
}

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
	page := Work{Summary: workSummary(b), Legend: legend()}
	page.Legend.Marks = markMeanings
	c := content{}
	if len(v.Items) > 0 {
		c.outline = append(c.outline, part("Summary", "summary"))
	}
	var found [][]Trait
	for _, p := range s.packages(b) {
		page.Packages = append(page.Packages, p)
		c.outline = append(c.outline, part(p.Title, p.ID))
		for _, row := range p.Rows {
			found = append(found, row.Traits)
		}
	}
	page.Filter = newFilter("work item", "work items", []facet{workStates()}, found)
	for _, w := range v.Model.WorkItems {
		if w.Header.Status == workflow.Deprecated {
			page.Deprecated = append(page.Deprecated, Entry{Main: []Value{b.link(w.ID)}, Meta: []Value{code(string(w.ID))}})
		}
	}
	if len(page.Deprecated) > 0 {
		c.outline = append(c.outline, part("Deprecated work items", "deprecated"))
	}
	c.head = Head{Title: workSection.label, Lead: []Value{text(workLead(v.Counts.States))}}
	c.body = page
	return c
}

// workLead says in one sentence where the current items stand: the one
// state of all of them, or how many are delivered, need an action and wait,
// and how many of them fail.
func workLead(states map[snapshot.ItemState]int) string {
	total, kinds, only := 0, 0, ""
	for _, each := range itemStates {
		if n := states[each.state]; n > 0 {
			total, kinds, only = total+n, kinds+1, each.word.Text
		}
	}
	switch {
	case total == 0:
		return "The change has no current work item."
	case total == 1:
		return "The work item is " + only + "."
	case kinds == 1:
		return "All " + itoa(total) + " work items are " + only + "."
	}
	delivered, waiting, failing := states[snapshot.ItemDelivered], states[snapshot.ItemWaiting], states[snapshot.ItemFailing]
	var parts []string
	if delivered > 0 {
		parts = append(parts, itoa(delivered)+" delivered")
	}
	if action := total - delivered - waiting; action > 0 {
		parts = append(parts, itoa(action)+" "+plural(action, "needs", "need")+" an action")
	}
	if waiting > 0 {
		parts = append(parts, itoa(waiting)+" "+plural(waiting, "waits", "wait"))
	}
	lead := count(total, "work item", "work items") + ": " + joinAnd(parts) + "."
	if failing > 0 {
		lead += " " + itoa(failing) + " " + plural(failing, "is", "are") + " failing."
	}
	return lead
}

// stateActions say what the reader does next for the items of a state, with
// the skill that does it.
var stateActions = map[snapshot.ItemState]string{
	snapshot.ItemDelivered:   "Nothing to do.",
	snapshot.ItemToApply:     "Commit the change and open the pull request.",
	snapshot.ItemToDeliver:   actions[next.PrepareDelivery] + " (" + next.PrepareDelivery.Skill() + ").",
	snapshot.ItemToValidate:  actions[next.ValidateWork] + " (" + next.ValidateWork.Skill() + ").",
	snapshot.ItemToImplement: actions[next.ImplementWork] + " (" + next.ImplementWork.Skill() + ").",
	snapshot.ItemFailing:     fixAction + " (" + next.ImplementWork.Skill() + ").",
	snapshot.ItemToDefine:    actions[next.DefineWork] + " (" + next.DefineWork.Skill() + ").",
	snapshot.ItemWaiting:     "Finish the work items and settle the decisions that the item waits on.",
}

// workSummary counts the current items by state and by the word of each
// step. The states that have no item are not in the summary.
func workSummary(b *bundle) WorkSummary {
	v := b.View
	var parts []MeterPart
	for _, each := range itemStates {
		if n := v.Counts.States[each.state]; n > 0 {
			parts = append(parts, MeterPart{Word: each.word, Count: n, Note: stateActions[each.state]})
		}
	}
	tracks := make([][]Step, len(v.Items))
	for i, item := range v.Items {
		tracks[i] = track(b, item)
	}
	return WorkSummary{States: NewMeter("Work items by state", parts), Steps: stepTotals(tracks)}
}

// markOrder is the order of the words of a step in its total: what is done
// first, then what needs an action, what fails and what has not started.
var markOrder = []Mark{MarkDone, MarkAccepted, MarkDue, MarkFailing, MarkPending}

// stepTotals counts for each step the tracks that have each of its words. A
// word has the mark of its tone, so one word is one entry whether or not it
// is the next step of an item.
func stepTotals(tracks [][]Step) []StepTotal {
	if len(tracks) == 0 {
		return nil
	}
	out := make([]StepTotal, len(tracks[0]))
	for i := range out {
		out[i].Label = tracks[0][i].Label
		counts := map[string]int{}
		marks := map[string]Mark{}
		var words []string
		for _, t := range tracks {
			w := t[i].Word
			if counts[w.Text] == 0 {
				words = append(words, w.Text)
				marks[w.Text] = stepMark(w, false)
			}
			counts[w.Text]++
		}
		for _, m := range markOrder {
			for _, w := range words {
				if marks[w] == m {
					out[i].Words = append(out[i].Words, StepCount{Mark: m, Word: w, Count: counts[w]})
				}
			}
		}
	}
	return out
}

// markMeanings say what each mark of a step means, in the order of
// markOrder.
var markMeanings = []MarkMeaning{
	{MarkDone, "The step is done."},
	{MarkAccepted, "The step is done because a decision accepts a criterion that fails."},
	{MarkDue, "The step needs an action now."},
	{MarkFailing, "A criterion fails and no decision accepts it."},
	{MarkPending, "The step has not started, or it is not its turn."},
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
		facts := make([][]string, len(order))
		for i, w := range order {
			p.Rows = append(p.Rows, s.row(b, w))
			facts[i] = rowFacts(w)
		}
		same, rest := shared(facts)
		if len(same) > 0 {
			p.Shared = "The same for all " + itoa(len(order)) + " work items: " + strings.Join(same, ", ") + "."
		}
		for i := range p.Rows {
			p.Rows[i].Meta = texts(rest[i])
		}
		markUsual(p.Rows)
		if len(order) > 0 {
			p.Graph = b.packageGraph(p.ID, p.Title, order, of)
		}
		out = append(out, p)
	}
	return out
}

// fewRows is the number of rows up to which a list has no usual value: each
// row of so short a list is read.
const fewRows = 2

// markUsual marks the values that most rows of a list repeat: the state of
// a row, and the word of each step, that more than half of the rows have. A
// page shows a usual value quiet, so the row that differs stands out. A
// failing value is never usual.
func markUsual(rows []WorkRow) {
	if len(rows) <= fewRows {
		return
	}
	values := func(r WorkRow) []Value {
		out := []Value{r.State}
		for _, step := range r.Track {
			out = append(out, step.Word)
		}
		return out
	}
	counts := map[int]map[Value]int{}
	for _, r := range rows {
		for at, v := range values(r) {
			if counts[at] == nil {
				counts[at] = map[Value]int{}
			}
			counts[at][v]++
		}
	}
	usual := func(at int, v Value) bool { return v.Tone != Risk && 2*counts[at][v] > len(rows) }
	for i := range rows {
		rows[i].Usual = usual(0, rows[i].State)
		for j := range rows[i].Track {
			rows[i].Track[j].Usual = usual(j+1, rows[i].Track[j].Word)
		}
	}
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
	state := itemState(item.State)
	return WorkRow{
		ID:     anchor("item", string(w.ID)),
		Traits: []Trait{trait(stateFacet, state.Text)},
		State:  state,
		Age:    s.itemAge(b, item),
		Title:  b.link(w.ID),
		Track:  track(b, item),
		Note:   b.rowNote(w, item),
	}
}

// stateFacet is the label of the facet of the state of a work item.
const stateFacet = "State"

// workStates is the facet of the state of a work item, in the order of the
// summaries.
func workStates() facet {
	f := facet{label: stateFacet}
	for _, each := range itemStates {
		f.order = append(f.order, each.word.Text)
	}
	return f
}

// rowFacts are the facts of a work item that the rows of a package often
// share, each at its own place: its team, its repository, who wrote it and
// who verified it. A fact that the item does not have is empty.
func rowFacts(w workflow.WorkItem) []string {
	p := provenance.Of(w.Meta)
	out := []string{"", "", "written by " + origin(p.Written), verification(p).Text}
	if w.Team != "" {
		out[0] = "team " + w.Team
	}
	if w.Repository != "" {
		out[1] = "repository " + w.Repository
	}
	return out
}

// shared splits the facts of the rows of a list, which every row gives in
// the same order. Same are the facts that two or more rows all have with
// the same value; rest are for each row the facts that are left.
func shared(rows [][]string) (same []string, rest [][]string) {
	rest = make([][]string, len(rows))
	if len(rows) == 0 {
		return nil, rest
	}
	for at, first := range rows[0] {
		all := len(rows) > 1 && first != ""
		for _, row := range rows {
			all = all && row[at] == first
		}
		if all {
			same = append(same, first)
			continue
		}
		for i, row := range rows {
			if row[at] != "" {
				rest[i] = append(rest[i], row[at])
			}
		}
	}
	return same, rest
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
// the current one; an item that waits or is to define has no current step,
// and neither has a delivered item.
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
	}
	at, has := current[item.State]
	for i := range steps {
		steps[i].Current = has && i == at
		steps[i].Mark = stepMark(steps[i].Word, steps[i].Current)
	}
	return steps
}

// stepMark is the mark of a step with the word. A word that fails has the
// failing mark. The step of the next action is due unless its word is done,
// and so is every word that asks for an action. A word that is done has the
// done mark, or the accepted mark when a decision accepts its failure. Every
// other step is pending.
func stepMark(w Value, current bool) Mark {
	switch {
	case w.Tone == Risk:
		return MarkFailing
	case current && w.Tone != Positive, w.Tone == Attention:
		return MarkDue
	case w == proofClass(snapshot.Accepted):
		return MarkAccepted
	case w.Tone == Positive:
		return MarkDone
	}
	return MarkPending
}

// deliveryWords are the words of the Deliver step in the order of the
// summaries, the furthest first, with what each means.
var deliveryWords = []struct {
	word    Value
	meaning string
}{
	{word("delivered", Positive), "The delivery is applied. Nothing is left to do."},
	{word("prepared", Attention), "The delivery is prepared. Commit the change and open the pull request."},
	{word("out of date", Attention), "The delivery does not match the verdict. Prepare the delivery again."},
	{word("not prepared", Neutral), "The item has no commit message and no pull request description."},
}

// deliveryWord is the word of the Deliver step. A prepared delivery is not a
// finished step: the item still needs the delivery applied.
func deliveryWord(item snapshot.Item) Value {
	switch {
	case item.Next.Step == next.Done:
		return deliveryWords[0].word
	case item.Next.Reason == next.VerdictAfterDelivery, item.Next.Reason == next.DeliveryUnmatched:
		return deliveryWords[2].word
	case len(item.Progress.CommitMessages) > 0, item.Progress.PullRequest != nil:
		return deliveryWords[1].word
	}
	return deliveryWords[3].word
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

// fixAction is the verb of the next step of an item whose verdict fails.
const fixAction = "Fix the item"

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
		verb = fixAction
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

// rowNote says how an item differs from the next action of its state: the
// criteria that fail, what it waits on, the decision that accepts a failure
// or why it needs its step again. An item that only waits on work items
// names them; every other item names each dependency that is not done.
func (b *bundle) rowNote(w workflow.WorkItem, item snapshot.Item) []Value {
	n := item.Next
	var out []Value
	switch {
	case n.Step == next.Wait:
		var on []Value
		for _, blocker := range n.Blockers {
			on = append(on, b.link(blocker.Work))
		}
		return append(append([]Value{text("Waits on ")}, joined(on)...), text("."))
	case n.Reason == next.WaitsOnDecisions:
		out = append(append([]Value{text("Waits on " + plural(len(n.Decisions), "the decision ", "the decisions "))}, joined(b.links(n.Decisions))...), text("."))
	case n.Reason == next.VerdictFails:
		out = []Value{text(joinAnd(n.Criteria) + " " + plural(len(n.Criteria), "fails.", "fail."))}
	case n.Reason == next.VerdictAccepted:
		out = b.acceptances(item.Progress)
	case reasons[n.Reason] != "":
		out = []Value{text(capital(reasons[n.Reason]) + ".")}
	}
	for _, id := range w.DependsOn {
		if d := b.dependency(id); !d.Done {
			if len(out) > 0 {
				out = append(out, text(" "))
			}
			out = append(out, text("Depends on "), d.Name, text(": "+d.Word+"."))
		}
	}
	return out
}

// capital starts a sentence with a capital letter.
func capital(s string) string {
	return strings.ToUpper(s[:1]) + s[1:]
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

// graphIndent is the width of the three marks of an item in a node of the
// dependency graph, with the gap before its state.
const graphIndent = 3*graphMark + 2*graphMarkGap + 8

// graphMark is the side in pixels of the mark of a step in a dependency
// graph, graphMarkGap the gap between two marks, and graphMarkRise how far
// the top of a mark stands above the baseline of the status, so the middle
// of the mark is the middle of the text.
const (
	graphMark     = 16
	graphMarkGap  = 3
	graphMarkRise = 13
)

// graphOpenHeight is the greatest height in pixels of a drawing that the
// page shows open when every dependency is done.
const graphOpenHeight = 480

// packageGraph is the dependency graph of the items of one package. A
// dependency in another package is a node of its own, marked with the title
// of its package; an edge leads from the dependency to the item that waits on
// it, and is done when the dependency counts as done. The graph is open when
// a dependency is not done, or when its drawing is small.
func (b *bundle) packageGraph(id, title string, items []workflow.WorkItem, of map[workflow.ConceptID]string) *Graph {
	var nodes []graph.Node
	var shown []Node
	var tracks [][]Step
	index := map[workflow.ConceptID]int{}
	keys := GraphKeys{}
	add := func(w workflow.ConceptID, external string) int {
		if i, found := index[w]; found {
			return i
		}
		index[w] = len(nodes)
		name := b.link(w)
		n := Node{URL: name.URL, Title: name.Text, Status: "not in the bundle", Tone: Attention, External: external}
		drawn := graph.Node{Title: name.Text}
		var steps []Step
		if item, current := b.item(w); current {
			n.Status, n.Tone, steps = itemState(item.State).Text, itemState(item.State).Tone, track(b, item)
			if item.Class == snapshot.Accepted {
				n.Status += ", accepted"
			}
			drawn.Indent = graphIndent
			keys.Marks = true
		} else if _, known := b.documents[w]; known {
			n.Status, n.Tone = "deprecated", Neutral
		}
		if external != "" {
			n.Status += ", " + external
			keys.External = true
		}
		keys.Failing = keys.Failing || n.Tone == Risk
		drawn.Status = n.Status
		n.Label = nodeLabel(n.Title, n.Status, steps)
		nodes = append(nodes, drawn)
		shown = append(shown, n)
		tracks = append(tracks, steps)
		return len(nodes) - 1
	}
	for _, w := range items {
		add(w.ID, "")
	}
	var edges []graph.Edge
	var done []Edge
	waiting := 0
	for _, w := range items {
		for _, on := range w.DependsOn {
			external := ""
			if _, inside := index[on]; !inside && of[on] != "" {
				external = "in " + of[on]
			}
			edges = append(edges, graph.Edge{From: add(on, external), To: index[w.ID]})
			e := Edge{Done: b.dependency(on).Done}
			done = append(done, e)
			if e.Done {
				keys.Done = true
			} else {
				keys.Waits = true
				waiting++
			}
		}
	}
	caption := "Dependency graph of " + title
	if id == "without-a-package" {
		caption = "Dependency graph of the work items without a package"
	}
	layout := graph.Lay(nodes, edges, graph.Options{})
	for i, steps := range tracks {
		shown[i].Marks = nodeMarks(steps, layout.Boxes[i].Status)
	}
	return &Graph{
		ID:        "graph-" + id,
		Caption:   caption,
		Summary:   graphSummary(len(items), len(edges), waiting),
		Open:      waiting > 0 || layout.Height <= graphOpenHeight,
		Describes: "items-" + id,
		Layout:    layout,
		Nodes:     shown,
		Edges:     done,
		Keys:      keys,
	}
}

// nodeLabel names a node for a reader that does not see the drawing: the
// title, the status and the word of each step.
func nodeLabel(title, status string, steps []Step) string {
	out := title + ": " + status
	if len(steps) == 0 {
		return out
	}
	words := make([]string, len(steps))
	for i, s := range steps {
		words[i] = s.Label + " " + s.Word.Text
	}
	return out + ". " + strings.Join(words, ", ") + "."
}

// nodeMarks places the marks of the steps in the room that the layout left
// before the first line of the status.
func nodeMarks(steps []Step, status []graph.Line) []NodeMark {
	if len(steps) == 0 || len(status) == 0 {
		return nil
	}
	first := status[0].At
	out := make([]NodeMark, len(steps))
	for i, s := range steps {
		out[i] = NodeMark{Mark: s.Mark, At: graph.Point{X: first.X - graphIndent + i*(graphMark+graphMarkGap), Y: first.Y - graphMarkRise}}
	}
	return out
}

// graphSummary says what a dependency graph holds: its items, its
// dependencies and how many of them are not done.
func graphSummary(items, dependencies, waiting int) string {
	out := count(items, "work item", "work items") + ", "
	switch {
	case dependencies == 0:
		return out + "no dependency"
	case waiting > 0:
		return out + count(dependencies, "dependency", "dependencies") + ", " + itoa(waiting) + " not done"
	case dependencies == 1:
		return out + "1 dependency, done"
	}
	return out + itoa(dependencies) + " dependencies, all of them done"
}
