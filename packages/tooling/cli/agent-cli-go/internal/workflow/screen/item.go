package screen

import (
	"slices"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workpackage"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/treecheck"
)

// StatusPanel says where a work item, a verdict or a work package stands: the
// state and its age, the results of a verdict as pips, the next action, the
// track, facts of the state, the last tree check and, for a work item, the
// link that shows it in the flow.
type StatusPanel struct {
	State Value
	Age   Value
	Pips  []Value
	Next  []Value
	Track []Step
	Facts []Fact
	Check *Check
	Flow  Value
}

// Check is the last tree check of a work item: what it found, when, the
// facts behind it, and the URL that checks the item again.
type Check struct {
	State  Value
	At     Value
	Facts  []Fact
	Action string
}

// WorkItem is the page of a work item.
type WorkItem struct {
	Record
	Status    StatusPanel
	Criteria  Criteria
	DependsOn []Dep
	NeededBy  []Dep
	Delivery  []Value
	Details   []Fact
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
// result word, its sentence, and the facts behind the result, as how it is
// verified and the evidence. Open is whether a folded row shows its facts at
// once.
type Criterion struct {
	ID     string
	Code   string
	Result Value
	Text   string
	Facts  []Fact
	Open   bool
}

// PackageFile is the page of the file of a work package: its state and next
// step, its items in dependency order with their graph, and its close-out.
type PackageFile struct {
	Record
	Status   StatusPanel
	Package  WorkPackage
	CloseOut Value
	Details  []Fact
}

func (s site) workItem(b *bundle, d document, w workflow.WorkItem) content {
	page := WorkItem{Details: workDetails(b, w)}
	item, current := b.item(w.ID)
	if current {
		page.Status = StatusPanel{State: itemState(item.State), Age: s.itemAge(b, item), Next: b.nextAction(item), Track: track(b, item)}
		check := s.check(b, item, b.documentURL(w.ID))
		page.Status.Check = &check
	} else {
		page.Status = StatusPanel{State: itemState(snapshot.ItemDeprecated), Next: []Value{text("Nothing to do. The item is deprecated.")}}
	}
	page.Status.Flow = b.flowLink(w.ID)
	page.Record = s.record(b, d, nil)
	page.Criteria = b.criteria(w, item.Progress)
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
	if len(page.DependsOn)+len(page.NeededBy) > 0 {
		parts = append(parts, part("Dependencies", "dependencies"))
	}
	if len(page.Delivery) > 0 {
		parts = append(parts, part("Delivery", "delivery"))
	}
	parts = append(parts, part("Details", "details"))
	h := s.head(b, d)
	h.Eyebrow[0] = text("Work item")
	h.Meta = append(workMeta(b, w), h.Meta...)
	return content{head: h, body: page, outline: outline(parts, page.Record)}
}

// workMeta starts the meta line of a work item: its team, its repository and
// its package.
func workMeta(b *bundle, w workflow.WorkItem) []Value {
	var out []Value
	for _, m := range []string{w.Team, w.Repository} {
		if m != "" {
			out = append(out, text(m))
		}
	}
	if w.Parent != "" {
		out = append(out, b.link(w.Parent))
	}
	return out
}

// workDetails are the facts of a work item as its file declares them.
func workDetails(b *bundle, w workflow.WorkItem) []Fact {
	out := []Fact{{Label: "Readiness", Values: []Value{readiness(w.Readiness)}}}
	if len(w.Decisions) > 0 {
		out = append(out, Fact{Label: "Decisions applied", Values: b.links(w.Decisions)})
	}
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
func (b *bundle) criteria(w workflow.WorkItem, p progress.Item) Criteria {
	results := map[string]progress.Criterion{}
	for _, c := range p.Criteria {
		results[c.Criterion.ID] = c
	}
	var rows []Criterion
	for _, c := range w.Criteria {
		r := results[c.ID]
		row := b.criterionRow(c.ID, c.Text, r.Outcome, r)
		row.Facts = append(row.Facts, proseFacts("Verification", c.Verification, "Evidence", r.Evidence)...)
		rows = append(rows, row)
	}
	return criteriaOf(rows, true)
}

// criterionRow is the row of a criterion with the outcome that a verdict gives
// it. An accepted failure is accepted, never a failure, and its first fact
// names the decision; a withdrawn acceptance says why it does not hold. A
// row whose criterion fails, or whose acceptance is in question, is open.
func (b *bundle) criterionRow(id, sentence string, o workflow.Outcome, c progress.Criterion) Criterion {
	row := Criterion{ID: anchor("criterion", id), Code: id, Result: resultWord(o, c), Text: sentence}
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
	view := Check{At: text("never"), Action: route.CheckURL(b.Name, item.Work, back)}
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
	page := PackageFile{Record: s.record(b, d, nil), Details: workDetails(b, w)}
	page.Status = StatusPanel{State: packageState(snapshot.PackageDeprecated), Next: []Value{text("Nothing to do. The package is deprecated.")}}
	for _, p := range b.View.Packages {
		if p.ID == w.ID {
			page.Status = StatusPanel{State: packageState(p.State), Next: b.packageNext(p.Next, len(packageOf(b, w.ID).Order()))}
		}
	}
	page.Status.Flow = b.flowLink(w.ID)
	for _, p := range s.packages(b) {
		if p.ID == "package-"+slugOf(string(w.ID)) {
			page.Package = p
		}
	}
	if c := packageOf(b, w.ID).CloseOut(b.View.Model); c != nil {
		page.CloseOut = b.link(c.ID)
	}
	parts := []NavEntry{part("Status", "status"), part("Work items", "items")}
	if page.CloseOut.Text != "" {
		parts = append(parts, part("Close-out", "close-out"))
	}
	parts = append(parts, part("Details", "details"))
	h := s.head(b, d)
	h.Eyebrow[0] = text("Work package")
	h.Meta = append(workMeta(b, w), h.Meta...)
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
