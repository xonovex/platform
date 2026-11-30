package screen

import (
	"strconv"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// Plan is the page of the plan: its success criteria by status with its
// close-out, and each criterion below its status.
type Plan struct {
	Record
	Summary  Summary
	Criteria SuccessCriteria
}

// CloseOut is the page of a close-out record: how many criteria are met,
// what blocks the rest, each criterion below its status, the decisions that
// are not settled and the follow-up seeds.
type CloseOut struct {
	Record
	Summary    Summary
	Blockers   Blockers
	Criteria   SuccessCriteria
	NotSettled Listing
	Seeds      Seeds
}

// SuccessCriteria is the part of a page with the criteria of the plan: one group
// for each status that a criterion has.
type SuccessCriteria struct {
	Section Section
	Groups  []SuccessCriteriaGroup
}

// SuccessCriteriaGroup is the criteria of one status. The group of the met criteria
// is folded, as it asks nothing of the reader.
type SuccessCriteriaGroup struct {
	Fold Fold
	Rows []SuccessCriterion
}

// SuccessCriterion is one criterion of the plan: its ID, its sentence and, at the
// close-out, the gate and the owner that hold it and its evidence.
type SuccessCriterion struct {
	Anchor   string
	ID       string
	Text     string
	Gate     string
	Owner    string
	Evidence string
}

// Blockers is the part of a close-out with what holds criteria back.
type Blockers struct {
	Section Section
	Items   []Blocker
}

// Blocker is one thing that holds criteria back: its name, its kind, and its
// owner and what it holds back as facts.
type Blocker struct {
	Name  string
	Kind  Value
	Facts []Fact
}

// Seeds is the part of a close-out with the titles of the follow-up seeds.
type Seeds struct {
	Section Section
	Titles  []string
}

// Delivery is the page of a commit message, a pull request description or
// an inline comment.
type Delivery struct {
	Record
}

// Extension is the page of a document of a type that the workflow does not
// define.
type Extension struct {
	Record
}

// notClosedOut is the status of a success criterion that no close-out
// criterion checks.
const notClosedOut workflow.CriterionStatus = "not closed out"

// criterionStatuses are the statuses of a criterion in the order of the
// groups of a page: what asks the most of the reader first, the met criteria
// last.
var criterionStatuses = []struct {
	status workflow.CriterionStatus
	title  string
	word   Value
}{
	{workflow.CriterionOpen, "Open", word("open", Attention)},
	{workflow.CriterionGated, "Gated", word("gated", Neutral)},
	{notClosedOut, "Not closed out", word("not closed out", Neutral)},
	{workflow.CriterionMet, "Met", word("met", Positive)},
}

// criteriaID is the id of the group of a status on a page.
func criteriaID(s workflow.CriterionStatus) string { return "criteria-" + slugOf(string(s)) }

// successCriteria groups the criteria by status and gives the meter of the
// statuses, the met ones first in the bar. The status that no criterion can
// have on the page stays out of the legend when unclosed is false.
func successCriteria(rows map[workflow.CriterionStatus][]SuccessCriterion, unclosed bool) ([]SuccessCriteriaGroup, Meter) {
	var groups []SuccessCriteriaGroup
	var parts []MeterPart
	for _, each := range criterionStatuses {
		mine := rows[each.status]
		if len(mine) > 0 {
			groups = append(groups, SuccessCriteriaGroup{
				Fold: Fold{ID: criteriaID(each.status), Title: each.title, Count: count(len(mine), "criterion", "criteria"), Open: each.status != workflow.CriterionMet},
				Rows: mine,
			})
		}
		p := MeterPart{Word: each.word, Count: len(mine), URL: target(len(mine), criteriaID(each.status)), Rest: each.status == notClosedOut}
		switch {
		case each.status == workflow.CriterionMet:
			parts = append([]MeterPart{p}, parts...)
		case unclosed || each.status != notClosedOut:
			parts = append(parts, p)
		}
	}
	return groups, NewMeter("Criteria by status", parts)
}

// closedOut is the status of a success criterion from the close-out criteria
// that check it: the one that asks the most of the reader.
func closedOut(checks []workflow.CloseOutCriterion) workflow.CriterionStatus {
	for _, each := range criterionStatuses {
		for _, c := range checks {
			if c.Status == each.status {
				return each.status
			}
		}
	}
	return notClosedOut
}

func (s site) plan(b *bundle, d document, p workflow.Plan) content {
	page := Plan{Record: s.record(b, d, nil, Fact{Label: "Skills to consult", Values: codes(p.SkillsToConsult)})}
	rows := map[workflow.CriterionStatus][]SuccessCriterion{}
	for _, c := range b.View.Trace.Criteria {
		status := closedOut(c.CloseOut)
		rows[status] = append(rows[status], SuccessCriterion{Anchor: anchor("criterion", c.Criterion.ID), ID: c.Criterion.ID, Text: c.Criterion.Text})
	}
	n := len(b.View.Trace.Criteria)
	groups, meter := successCriteria(rows, true)
	page.Criteria = SuccessCriteria{Section: Section{ID: "success-criteria", Title: "Success criteria", Count: itoa(n)}, Groups: groups}
	closeOut := Stat{Label: "Close-out", Words: one(text("not written"))}
	if c := b.View.Model.CloseOut; c != nil {
		closeOut.Words = []Value{b.link(c.ID), closeOutResult(c.Result)}
		changed := s.changed(b, c.Meta)
		changed.Text = "changed"
		closeOut.Note = one(changed)
		page.Criteria.Section.Note = []Value{text("The evidence of each criterion is in the "), link("close-out", b.documentURL(c.ID)+"#close-out-criteria"), text(".")}
	}
	page.Summary.Stats = []Stat{closeOut}
	if len(p.Owners) > 0 {
		page.Summary.Stats = append(page.Summary.Stats, Stat{Label: "Owners", Words: joined(texts(p.Owners))})
	}
	if len(p.Repositories) > 0 {
		var repositories []Value
		for _, r := range p.Repositories {
			repositories = append(repositories, external(r.Name, r.Resource))
		}
		page.Summary.Stats = append(page.Summary.Stats, Stat{Label: "Repositories", Words: joined(repositories)})
	}
	var parts []NavEntry
	if n > 0 {
		page.Summary.Meters = []TitledMeter{{Title: count(n, "success criterion", "success criteria"), Meter: meter}}
		parts = append(parts, page.Criteria.Section.entry())
	}
	return content{head: s.head(b, d), body: page, outline: outline(parts, page.Record)}
}

func (s site) closeOut(b *bundle, d document, c workflow.CloseOut) content {
	page := CloseOut{Record: s.record(b, d, nil,
		Fact{Label: "Plan", Values: []Value{b.link(c.Plan)}},
		Fact{Label: "Package", Values: []Value{b.link(c.Package)}},
	)}
	rows := map[workflow.CriterionStatus][]SuccessCriterion{}
	for _, x := range c.Criteria {
		rows[x.Status] = append(rows[x.Status], SuccessCriterion{Anchor: anchor("criterion", x.Criterion), ID: x.SuccessCriterion, Text: x.Criterion, Gate: x.Gate, Owner: x.Owner, Evidence: x.Evidence})
	}
	groups, meter := successCriteria(rows, false)
	blockers := Stat{Label: "Blockers", Count: len(c.Blockers)}
	var names []string
	for _, x := range c.Blockers {
		names = append(names, x.Name)
		page.Blockers.Items = append(page.Blockers.Items, Blocker{Name: x.Name, Kind: word(spoken(x.Kind), Neutral), Facts: []Fact{{Label: "Owner", Values: one(text(x.Owner))}, {Label: "Holds back", Values: texts(x.Gates)}}})
	}
	blockers.Note = note(joinAnd(names))
	var register []ListRow
	for _, x := range c.Register {
		recorded := "not recorded"
		if x.Recorded {
			recorded = "recorded"
		}
		register = append(register, ListRow{Cells: cells(one(text(x.Question)), one(text(x.Owner)), one(text(x.Recommendation)), one(text(recorded)))})
	}
	for _, x := range c.Seeds {
		page.Seeds.Titles = append(page.Seeds.Titles, x.Title)
	}
	page.Summary = Summary{
		Stats: []Stat{blockers, {Label: "Decisions not settled", Count: len(register)}, {Label: "Follow-up seeds", Count: len(c.Seeds)}, {Label: "Source of the check", Words: one(text(spoken(c.Source)))}},
	}
	var parts []NavEntry
	if len(c.Blockers) > 0 {
		page.Blockers.Section = Section{ID: "blockers", Title: "Blockers", Count: itoa(len(c.Blockers))}
		parts = append(parts, page.Blockers.Section.entry())
	}
	if n := len(c.Criteria); n > 0 {
		page.Summary.Result = numbered(len(rows[workflow.CriterionMet]), n, "criterion met", "criteria met")
		page.Summary.Meters = []TitledMeter{{Meter: meter}}
		page.Criteria = SuccessCriteria{Section: Section{ID: "close-out-criteria", Title: "Criteria", Count: itoa(n)}, Groups: groups}
		parts = append(parts, page.Criteria.Section.entry())
	}
	if len(register) > 0 {
		page.NotSettled = Listing{
			Section: Section{ID: "decisions-not-settled", Title: "Decisions not settled", Count: itoa(len(register))},
			List:    List{Caption: "The decisions that are not settled, with the recommendation for each", Columns: []Column{{"Question", Title}, {"Owner", Note}, {"Recommendation", Wide}, {"Decision file", Note}}, Groups: ungrouped(register)},
		}
		parts = append(parts, page.NotSettled.Section.entry())
	}
	if len(c.Seeds) > 0 {
		page.Seeds.Section = Section{ID: "seeds", Title: "Follow-up seeds", Count: itoa(len(c.Seeds))}
		parts = append(parts, page.Seeds.Section.entry())
	}
	h := s.head(b, d)
	h.State = closeOutResult(c.Result)
	return content{head: h, body: page, outline: outline(parts, page.Record)}
}

// delivery is the page of a delivery document: the commit message shown as
// it is, or the description or comment from Markdown.
func (s site) delivery(b *bundle, d document) content {
	var facts []Fact
	switch x := d.typed.(type) {
	case workflow.CommitMessage:
		facts = []Fact{{Label: "Work item", Values: []Value{b.link(x.Work)}}, {Label: "Branch", Values: []Value{code(x.Branch)}}}
		if x.Follows != "" {
			facts = append(facts, Fact{Label: "Follows", Values: []Value{b.link(x.Follows)}})
		}
		if len(x.Paths) > 0 {
			paths := make([]Value, 0, len(x.Paths))
			for _, p := range x.Paths {
				paths = append(paths, code(p))
			}
			facts = append(facts, Fact{Label: "Paths", Values: paths})
		}
	case workflow.PullRequest:
		facts = []Fact{{Label: "Work item", Values: []Value{b.link(x.Work)}}, {Label: "Base", Values: []Value{code(x.Base)}}, {Label: "Head", Values: []Value{code(x.Head)}}, {Label: "Verdict", Values: []Value{b.link(x.Verdict)}}, {Label: "Matches the verdict", Values: []Value{yesNo(x.VerdictMatches)}}}
	case workflow.InlineComment:
		facts = []Fact{{Label: "Work item", Values: []Value{b.link(x.Work)}}, {Label: "File", Values: []Value{code(x.FilePath)}}, {Label: "Line", Values: []Value{text(strconv.Itoa(x.Line) + ", " + string(x.Side) + " side")}}, {Label: "Marker", Values: []Value{code(x.Marker)}}, {Label: "Label", Values: []Value{text(string(x.Label))}}}
		if x.Decision != "" {
			facts = append(facts, Fact{Label: "Decision", Values: []Value{b.link(x.Decision)}})
		}
	}
	page := Delivery{Record: s.record(b, d, nil, facts...)}
	return content{head: s.head(b, d), body: page, outline: outline(nil, page.Record)}
}

func (s site) extension(b *bundle, d document, e snapshot.Extension) content {
	page := Extension{Record: s.record(b, d, nil)}
	page.Body.Frontmatter = e.Frontmatter
	h := s.head(b, d)
	h.Lead = nil
	return content{head: h, body: page, outline: outline(nil, page.Record)}
}
