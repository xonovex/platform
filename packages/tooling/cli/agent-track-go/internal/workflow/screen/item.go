package screen

import (
	"regexp"
	"slices"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

// StatusPanel says what follows from the state of a work item, a verdict or
// a work package, which the head of the page names: the results of a verdict
// as pips, the next action, the track, facts of the state and the last tree
// check.
type StatusPanel struct {
	Pips  []Value
	Next  []Value
	Track []Step
	Facts []Fact
	Check *Check
}

// Check is the last tree check of a work item: the sentence that says what
// a tree check is, what the check found, when, the facts behind it, and the
// URL that checks the item again.
type Check struct {
	About  string
	State  Value
	At     Value
	Facts  []Fact
	Action string
}

// treeCheck says in one sentence what a tree check is and when to run it. A
// page says it one time, where it first shows a tree check.
const treeCheck = "Run a tree check before you rely on a verdict: it tells whether the work is still as the verdict checked it."

// WorkItem is the page of a work item. Applied are the decisions that the
// item applies.
type WorkItem struct {
	Record
	Status    StatusPanel
	Criteria  Criteria
	DependsOn []Dep
	NeededBy  []Dep
	Applied   []Value
	Delivery  []Value
}

// Criteria are the criteria of a work item, or the results of a verdict, as
// a list of results: the result word of each criterion as a pip, the count
// of the results in words, and one row for each criterion. Folded rows show
// their facts on request.
type Criteria struct {
	Pips   []Value
	Count  string
	Rows   []Criterion
	Folded bool
}

// Criterion is one criterion with its result: the id of its row, its ID, its
// result word, its sentence with each decision it names as a link, and the
// facts behind the result, as how it is verified and the evidence. Open is
// whether a folded row shows its facts at once.
type Criterion struct {
	ID     string
	Code   string
	Result Value
	Text   []Value
	Facts  []Fact
	Open   bool
}

// PackageFile is the page of the file of a work package: its state and next
// step, its items in dependency order with their graph, the decisions that
// the package applies, and its close-out.
type PackageFile struct {
	Record
	Status   StatusPanel
	Package  WorkPackage
	Applied  []Value
	CloseOut Value
}

func (s site) workItem(b *bundle, d document, w workflow.WorkItem) content {
	var page WorkItem
	h := s.head(b, d)
	h.Eyebrow[0] = text("Work item")
	item, current := b.item(w.ID)
	if current {
		h.State = itemState(item.State)
		changed := s.itemAge(b, item)
		changed.Text = "changed"
		h.Meta = append(h.Meta, changed)
		page.Status = StatusPanel{Next: b.nextAction(item), Track: track(b, item)}
		check := s.check(b, item, b.documentURL(w.ID))
		page.Status.Check = &check
	} else {
		h.State = itemState(snapshot.ItemDeprecated)
		page.Status = StatusPanel{Next: []Value{text("Nothing to do. The item is deprecated.")}}
	}
	page.Record = s.record(b, d, nil, workFacts(b, w)...)
	page.Criteria = s.criteria(b, w, item.Progress)
	page.Applied = b.links(w.Decisions)
	for _, id := range w.DependsOn {
		page.DependsOn = append(page.DependsOn, b.dependency(id))
	}
	for _, other := range b.View.Model.WorkItems {
		if slices.Contains(other.DependsOn, w.ID) {
			state := itemState(snapshot.ItemDeprecated)
			if o, has := b.item(other.ID); has {
				state = itemState(o.State)
			}
			page.NeededBy = append(page.NeededBy, Dep{Name: b.link(other.ID), Word: state.Text})
		}
	}
	p := item.Progress
	for _, c := range p.CommitMessages {
		page.Delivery = append(page.Delivery, b.link(c.ID))
	}
	if p.PullRequest != nil {
		page.Delivery = append(page.Delivery, b.link(p.PullRequest.ID))
	}
	for _, c := range p.Comments {
		page.Delivery = append(page.Delivery, b.link(c.ID))
	}
	parts := []NavEntry{part("Status", "status"), part("Acceptance criteria", "criteria")}
	var beside []NavEntry
	if len(page.DependsOn)+len(page.NeededBy) > 0 {
		beside = append(beside, part("Dependencies", "dependencies"))
	}
	beside = append(beside, appliedPart(page.Applied)...)
	if len(page.Delivery) > 0 {
		beside = append(beside, part("Delivery", "delivery"))
	}
	return content{head: h, body: page, outline: outline(parts, page.Record, beside...)}
}

// workFacts are the facts of the file of a work item: its team, its
// repository and its package, then what the file declares.
func workFacts(b *bundle, w workflow.WorkItem) []Fact {
	var out []Fact
	if w.Team != "" {
		out = append(out, Fact{Label: "Team", Values: []Value{text(w.Team)}})
	}
	if w.Repository != "" {
		out = append(out, Fact{Label: "Repository", Values: []Value{text(w.Repository)}})
	}
	if w.Parent != "" {
		out = append(out, Fact{Label: "Work package", Values: []Value{b.link(w.Parent)}})
	}
	out = append(out, Fact{Label: "Readiness", Values: []Value{readiness(w.Readiness)}})
	if len(w.SkillsToConsult) > 0 {
		out = append(out, Fact{Label: "Skills to consult", Values: codes(w.SkillsToConsult)})
	}
	if len(w.WaitsOn) > 0 {
		out = append(out, Fact{Label: "Waits on", Values: b.links(w.WaitsOn)})
	}
	return out
}

// criteria are the acceptance criteria of a work item with the result of
// each in its latest verdict, how it is verified and the evidence. The rows
// are folded.
func (s site) criteria(b *bundle, w workflow.WorkItem, p progress.Item) Criteria {
	results := map[string]progress.Criterion{}
	for _, c := range p.Criteria {
		results[c.Criterion.ID] = c
	}
	var rows []Criterion
	for _, c := range w.Criteria {
		r := results[c.ID]
		row := s.criterionRow(b, c.ID, c.Text, r.Outcome, r)
		row.Facts = append(row.Facts, proseFacts("Verification", c.Verification, "Evidence", r.Evidence)...)
		rows = append(rows, row)
	}
	return criteriaOf(rows, true)
}

// criterionRow is the row of a criterion with the outcome that a verdict gives
// it. An accepted failure is accepted, never a failure, and its first fact
// names the decision; a withdrawn acceptance says why it does not hold. A
// row whose criterion fails, or whose acceptance is in question, is open.
func (s site) criterionRow(b *bundle, id, sentence string, o workflow.Outcome, c progress.Criterion) Criterion {
	row := Criterion{ID: anchor("criterion", id), Code: id, Result: resultWord(o, c), Text: s.cited(b, sentence)}
	var acceptance []Value
	if c.Accepted() {
		acceptance = []Value{text("The verdict gives " + string(c.Outcome) + ". "), b.link(c.AcceptedBy), text(" accepts this result, so the item does not count as failing.")}
	}
	for _, w := range c.Withdrawn {
		if len(acceptance) > 0 {
			acceptance = append(acceptance, text(" "))
		}
		acceptance = append(acceptance, text("The acceptance by "), b.link(w.Decision), text(" does not hold: "+standingReason(w.Standing)+"."))
	}
	if len(acceptance) > 0 {
		row.Facts = []Fact{{Label: "Acceptance", Values: acceptance}}
	}
	row.Open = row.Result.Tone == Risk || len(acceptance) > 0
	return row
}

// decisionsDirectory is the directory of the decisions of a bundle, which
// starts the concept ID of each.
const decisionsDirectory = "decisions/"

// decisionID is the shape of the ID of a decision in a sentence: the name of
// its file, with or without the directory of the decisions.
var decisionID = regexp.MustCompile(`(?:` + decisionsDirectory + `)?[a-z0-9]+(?:-[a-z0-9]+)+`)

// cited is a sentence with each ID of a decision in it as a link to the
// decision. The resolver of a body at the root of the bundle resolves the
// ID, so a word of that shape that names no document stays text.
func (s site) cited(b *bundle, sentence string) []Value {
	r := resolver{site: s, at: b}
	var out []Value
	rest := 0
	for _, at := range decisionID.FindAllStringIndex(sentence, -1) {
		id := sentence[at[0]:at[1]]
		target := r.Link(decisionsDirectory + strings.TrimPrefix(id, decisionsDirectory))
		if target.Href == "" {
			continue
		}
		if at[0] > rest {
			out = append(out, text(sentence[rest:at[0]]))
		}
		out = append(out, link(id, target.Href))
		rest = at[1]
	}
	if rest < len(sentence) {
		out = append(out, text(sentence[rest:]))
	}
	return out
}

// appliedPart is the outline entry of the decisions that a work item or a
// work package applies, when it applies one.
func appliedPart(applied []Value) []NavEntry {
	if len(applied) == 0 {
		return nil
	}
	return []NavEntry{part("Decisions applied", "applied")}
}

// resultWord is the word of the result of a criterion: the outcome that the
// verdict gives it, or accepted when a decision accepts its failure.
func resultWord(o workflow.Outcome, c progress.Criterion) Value {
	if c.Accepted() {
		return proofClass(snapshot.Accepted)
	}
	return outcome(o)
}

// proseFacts are the facts of the pairs of a label and a text that have a
// text.
func proseFacts(pairs ...string) []Fact {
	var out []Fact
	for i := 0; i < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			out = append(out, Fact{Label: pairs[i], Values: []Value{text(pairs[i+1])}})
		}
	}
	return out
}

// criteriaOf is the list of the rows with a pip for each result and the
// count of the results in words: how many pass of all, then how many are
// accepted, fail and have no result.
func criteriaOf(rows []Criterion, folded bool) Criteria {
	out := Criteria{Rows: rows, Folded: folded}
	passed, accepted, failed, open := 0, 0, 0, 0
	for _, r := range rows {
		out.Pips = append(out.Pips, r.Result)
		switch {
		case r.Result == proofClass(snapshot.Accepted):
			accepted++
		case r.Result.Tone == Positive:
			passed++
		case r.Result.Tone == Risk:
			failed++
		default:
			open++
		}
	}
	out.Count = numbered(passed, len(rows), "criterion passes", "criteria pass")
	if accepted > 0 {
		out.Count += ", " + itoa(accepted) + " accepted"
	}
	if failed > 0 {
		out.Count += ", " + itoa(failed) + " " + plural(failed, "fails", "fail")
	}
	if open > 0 {
		out.Count += ", " + itoa(open) + " without a result"
	}
	return out
}

// result is the result of a criterion in the latest verdict of its item. An
// accepted failure is accepted, with the result of the verdict beside it, and
// never a failure.
func (b *bundle) result(c progress.Criterion) Result {
	if c.Accepted() {
		return Result{Word: word("accepted", Positive), Verdict: "verdict: " + string(c.Outcome), By: b.link(c.AcceptedBy)}
	}
	r := Result{Word: outcome(c.Outcome)}
	for _, w := range c.Withdrawn {
		r.Withdrawn = append(r.Withdrawn, b.link(w.Decision))
	}
	return r
}

// standingReason says why an acceptance does not hold.
func standingReason(st progress.Standing) string {
	switch st {
	case progress.Deprecated:
		return "the decision is deprecated"
	case progress.NotSettled:
		return "the decision is not settled"
	}
	return "no person verified the decision"
}

// check shows the last tree check of the item. A hashed worktree shows
// whether its hash matches the verdict, since that is what the check
// decides; every other state names what the check found instead of a hash.
func (s site) check(b *bundle, item snapshot.Item, back string) Check {
	c := item.Check
	view := Check{About: treeCheck, At: text("never"), Action: route.CheckURL(b.Name, item.Work, back)}
	if !c.At.IsZero() {
		view.At = instant(c.At, s.snapshot.At)
	}
	switch c.State {
	case treecheck.Hashed:
		view.State = freshness(item.Proof.Freshness)
	case treecheck.Delivered:
		view.State = word("delivered in a commit", Positive)
	case treecheck.Elsewhere:
		view.State = word("worktree elsewhere", Attention)
	case treecheck.NotProvable:
		view.State = word("not provable", Attention)
	case treecheck.NotCheckable:
		view.State = freshness(progress.NotCheckable)
	default:
		view.State = freshness(progress.NotChecked)
	}
	add := func(label, v string) {
		if v != "" {
			view.Facts = append(view.Facts, Fact{Label: label, Values: []Value{code(v)}})
		}
	}
	add("Hash", c.Current.Hash)
	add("Revision", c.Revision)
	add("Worktree", c.Path)
	if c.Reason != "" {
		view.Facts = append(view.Facts, Fact{Label: "Reason", Values: []Value{text(c.Reason)}})
	}
	return view
}

func (s site) packageFile(b *bundle, d document, w workflow.WorkItem) content {
	page := PackageFile{Record: s.record(b, d, nil, workFacts(b, w)...)}
	h := s.head(b, d)
	h.Eyebrow[0] = text("Work package")
	h.State = packageState(snapshot.PackageDeprecated)
	page.Status = StatusPanel{Next: []Value{text("Nothing to do. The package is deprecated.")}}
	for _, p := range b.View.Packages {
		if p.ID == w.ID {
			h.State = packageState(p.State)
			page.Status = StatusPanel{Next: b.packageNext(p.Next, len(packageOf(b, w.ID).Order()))}
		}
	}
	page.Applied = b.links(w.Decisions)
	for _, p := range s.packages(b) {
		if p.ID == "package-"+slugOf(string(w.ID)) {
			page.Package = p
		}
	}
	if c := packageOf(b, w.ID).CloseOut(b.View.Model); c != nil {
		page.CloseOut = b.link(c.ID)
	}
	parts := append([]NavEntry{part("Status", "status"), part("Work items", "items")}, appliedPart(page.Applied)...)
	if page.CloseOut.Text != "" {
		parts = append(parts, part("Close-out", "close-out"))
	}
	return content{head: h, body: page, outline: outline(parts, page.Record)}
}

// packageOf is the work package of the file with the concept ID.
func packageOf(b *bundle, id workflow.ConceptID) workpackage.Package {
	for _, g := range workpackage.Packages(b.View.Model) {
		if g.ID() == id {
			return g
		}
	}
	return workpackage.Package{}
}
