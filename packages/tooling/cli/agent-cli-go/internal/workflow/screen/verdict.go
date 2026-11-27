package screen

import (
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Verdict is the page of a verdict: what it found and whether it still
// holds, then each result.
type Verdict struct {
	Record
	Status  StatusPanel
	Results Table
}

func (s site) verdict(b *bundle, d document, v workflow.Verdict) content {
	item, current := b.item(v.Work)
	latest := current && item.Progress.Verdict != nil && item.Progress.Verdict.ID == v.ID
	criteria := map[string]progress.Criterion{}
	var notices []Notice
	page := Verdict{}
	if latest {
		for _, c := range item.Progress.Criteria {
			criteria[c.Criterion.ID] = c
		}
		notices = b.acceptanceNotices(item.Progress)
		check := s.check(b, item, b.documentURL(v.ID))
		page.Status = StatusPanel{State: proofClass(item.Class), Next: b.findings(v, criteria), Check: &check}
	} else {
		page.Status = StatusPanel{State: word("not the latest verdict", Neutral), Next: []Value{text("The work item is deprecated.")}}
		if current && item.Progress.Verdict != nil {
			page.Status.Next = []Value{text("A later verdict replaces this verdict: "), b.link(item.Progress.Verdict.ID), text(".")}
		}
	}
	page.Status.Facts = []Fact{{Label: "Source", Values: []Value{text(spoken(v.Source))}}}
	page.Record = s.record(b, d, notices,
		Fact{Label: "Work item", Values: []Value{b.link(v.Work)}},
		Fact{Label: "Worktree hash", Values: hash(v.WorktreeHashMethod, v.WorktreeHash)},
		Fact{Label: "Change hash", Values: hash(v.ChangeHashMethod, v.ChangeHash)},
	)
	page.Results = Table{Caption: "The result of each criterion with its evidence", Columns: []Column{{"Criterion", Key}, {"Result", Status}, {"Evidence", Prose}}}
	for _, r := range v.Results {
		result := Result{Word: outcome(r.Outcome)}
		if c, found := criteria[r.Criterion]; found {
			result = b.result(c)
		}
		page.Results.Rows = append(page.Results.Rows, Row{ID: anchor("criterion", r.Criterion), Cells: []Cell{{Values: []Value{code(r.Criterion)}}, {Result: &result}, {Values: []Value{text(r.Evidence)}}}})
	}
	h := s.head(b, d)
	h.Title = "Verdict of " + b.link(v.Work).Text
	parts := []NavEntry{part("Status", "status"), part("Results", "results"), part("Details", "details")}
	return content{head: h, body: page, outline: outline(parts, page.Record)}
}

// findings say in one sentence how many criteria pass, and for each that does
// not, its result and the decision that accepts it.
func (b *bundle) findings(v workflow.Verdict, criteria map[string]progress.Criterion) []Value {
	passed := 0
	var rest []Value
	for _, r := range v.Results {
		if r.Outcome == workflow.Pass {
			passed++
			continue
		}
		phrase := r.Criterion + " fails"
		if r.Outcome == workflow.Blocked {
			phrase = r.Criterion + " is blocked"
		}
		rest = append(rest, text(" "))
		if c := criteria[r.Criterion]; c.Accepted() {
			rest = append(rest, text(phrase+", and "), b.link(c.AcceptedBy), text(" accepts it."))
		} else {
			rest = append(rest, text(phrase+"."))
		}
	}
	return append([]Value{text(numbered(passed, len(v.Results), "criterion passes.", "criteria pass."))}, rest...)
}
