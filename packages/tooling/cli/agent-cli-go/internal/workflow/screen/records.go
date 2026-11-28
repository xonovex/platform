package screen

import (
	"slices"
	"strconv"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// Plan is the page of the plan: its success criteria first.
type Plan struct {
	Record
	Criteria Table
}

// ResearchFile is the page of a research file: its questions and the
// corrections it asks of pages.
type ResearchFile struct {
	Record
	Questions   []Entry
	Corrections []Entry
}

// CritiqueFile is the page of a critique: its findings.
type CritiqueFile struct {
	Record
	Findings Table
}

// LogEntry is the page of the log entry of one run: its dispositions.
type LogEntry struct {
	Record
	Dispositions []Entry
}

// CloseOut is the page of a close-out record: each criterion, what blocks
// the rest, the decisions that are not settled and the follow-up seeds.
type CloseOut struct {
	Record
	Criteria Table
	Blockers []Entry
	Register []Entry
	Seeds    []Entry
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

func (s site) plan(b *bundle, d document, p workflow.Plan) content {
	var repositories []Value
	for _, r := range p.Repositories {
		repositories = append(repositories, external(r.Name, r.Resource))
	}
	page := Plan{Record: s.record(b, d, nil,
		Fact{Label: "Owners", Values: texts(p.Owners)},
		Fact{Label: "Repositories", Values: repositories},
		Fact{Label: "Skills to consult", Values: codes(p.SkillsToConsult)},
	)}
	page.Criteria = Table{Caption: "The success criteria and their close-out status", Columns: []Column{{"ID", Key}, {"Criterion", Prose}, {"Close-out", Status}}}
	for _, c := range b.View.Trace.Criteria {
		var status []Value
		for _, closed := range c.CloseOut {
			status = append(status, criterionStatus(closed.Status))
		}
		if status == nil {
			status = []Value{word("not closed out", Neutral)}
		}
		page.Criteria.Rows = append(page.Criteria.Rows, Row{ID: anchor("criterion", c.Criterion.ID), Cells: []Cell{{Values: []Value{code(c.Criterion.ID)}}, {Values: []Value{text(c.Criterion.Text)}}, {Values: status}}})
	}
	parts := []NavEntry{part("Success criteria", "success-criteria"), part("Details", "details")}
	return content{head: s.head(b, d), body: page, outline: outline(parts, page.Record)}
}

func (s site) researchFile(b *bundle, d document, r workflow.Research) content {
	var notices []Notice
	for _, other := range b.View.Model.Research {
		if slices.Contains(other.Corrects, r.ID) {
			notices = append(notices, Notice{Tone: Attention, Text: []Value{text("Later research corrects this research: "), b.link(other.ID), text(".")}})
		}
	}
	page := ResearchFile{Record: s.record(b, d, notices,
		Fact{Label: "Subject", Values: []Value{text(r.Subject)}},
		Fact{Label: "Kind", Values: []Value{text(r.Kind)}},
		Fact{Label: "Roles", Values: texts(r.Roles)},
		Fact{Label: "Skills to consult", Values: codes(r.SkillsToConsult)},
	)}
	for _, q := range b.View.Trace.Questions {
		if q.Research == r.ID {
			page.Questions = append(page.Questions, question(b, q, false))
		}
	}
	for _, c := range b.View.Trace.PageCorrections {
		if c.Research == r.ID {
			page.Corrections = append(page.Corrections, pageCorrection(b, c, false))
		}
	}
	parts := []NavEntry{part("Questions", "questions")}
	if len(page.Corrections) > 0 {
		parts = append(parts, part("Page corrections", "page-corrections"))
	}
	parts = append(parts, part("Details", "details"))
	return content{head: s.head(b, d), body: page, outline: outline(parts, page.Record)}
}

// question is one question of research: its text, and the decisions that
// answer it or the word open.
func question(b *bundle, q trace.Question, withResearch bool) Entry {
	e := Entry{ID: anchor("question", q.Question.ID), Main: []Value{code(q.Question.ID), text(q.Question.Text)}}
	if q.Open() {
		e.Main = append(e.Main, word("open", Attention))
	} else {
		e.Main = append(append(append(e.Main, text("Answered by")), joined(b.links(q.AnsweredBy))...), text("."))
	}
	if withResearch {
		e.Meta = append(e.Meta, b.link(q.Research))
	}
	return e
}

// pageCorrection is one correction that research asks of a page, with its
// dispositions.
func pageCorrection(b *bundle, c trace.PageCorrection, withResearch bool) Entry {
	e := Entry{ID: anchor("correction", c.Correction.ID), Main: []Value{code(c.Correction.ID), text(c.Correction.Text)}, Meta: []Value{text("page " + c.Correction.Page)}}
	e.Main = append(e.Main, dispositions(b, c.Records)...)
	if withResearch {
		e.Meta = append(e.Meta, b.link(c.Research))
	}
	return e
}

// dispositions lists the dispositions that runs recorded for an entry, each
// with the run, or says that it has none.
func dispositions(b *bundle, records []trace.Record) []Value {
	if len(records) == 0 {
		return []Value{word("no disposition", Attention)}
	}
	var out []Value
	for _, r := range records {
		out = append(out, word(spoken(r.Disposition.Disposition), Neutral), b.link(r.Log))
	}
	return out
}

func (s site) critiqueFile(b *bundle, d document, c workflow.Critique) content {
	page := CritiqueFile{Record: s.record(b, d, nil,
		Fact{Label: "Reviews", Values: []Value{b.link(c.Plan)}},
		Fact{Label: "Lenses", Values: texts(c.Lenses)},
		Fact{Label: "Blind first pass", Values: []Value{yesNo(c.Blind)}},
	)}
	page.Findings = findingsTable(b, c.ID)
	parts := []NavEntry{part("Findings", "findings-of-critique"), part("Details", "details")}
	return content{head: s.head(b, d), body: page, outline: outline(parts, page.Record)}
}

// findingsTable is the table of the findings of a critique, or of every
// critique when critique is empty. Severity and confidence have their own
// columns.
func findingsTable(b *bundle, critique workflow.ConceptID) Table {
	columns := []Column{{"Finding", Key}, {"Title", Prose}, {"Severity", Status}, {"Confidence", Status}, {"Section", Plain}, {"Disposition", Status}}
	if critique == "" {
		columns = append([]Column{{"Critique", Prose}}, columns...)
	}
	t := Table{Caption: "The findings and their dispositions", Columns: columns}
	for _, f := range b.View.Trace.Findings {
		if critique != "" && f.Critique != critique {
			continue
		}
		x := f.Finding
		cells := []Cell{{Values: []Value{code(x.ID)}}, {Values: []Value{text(x.Title)}}, {Values: []Value{severity(x.Severity)}}, {Values: []Value{text(string(x.Confidence))}}, {Values: []Value{text(x.Section)}}, {Values: dispositions(b, f.Records)}}
		row := Row{ID: anchor("finding", x.ID), Cells: cells}
		if critique == "" {
			row = Row{Cells: append([]Cell{{Values: []Value{b.link(f.Critique)}}}, cells...)}
		}
		t.Rows = append(t.Rows, row)
	}
	return t
}

func (s site) logEntry(b *bundle, d document, l workflow.LogEntry) content {
	page := LogEntry{Record: s.record(b, d, nil,
		Fact{Label: "Skill", Values: []Value{code(l.Skill)}},
		Fact{Label: "Action", Values: []Value{text(string(l.Action))}},
		Fact{Label: "Authorization", Values: []Value{text(l.Authorization)}},
		Fact{Label: "Account", Values: []Value{text(l.Account)}},
		Fact{Label: "Touched", Values: b.links(l.Touched)},
	)}
	for _, x := range l.Dispositions {
		page.Dispositions = append(page.Dispositions, Entry{Main: []Value{text(x.Source + " " + x.Item), word(spoken(x.Disposition), Neutral), text(x.Rationale)}, Meta: b.links(x.Touched)})
	}
	parts := []NavEntry{part("Dispositions", "dispositions"), part("Details", "details")}
	return content{head: s.head(b, d), body: page, outline: outline(parts, page.Record)}
}

func (s site) closeOut(b *bundle, d document, c workflow.CloseOut) content {
	page := CloseOut{Record: s.record(b, d, nil,
		Fact{Label: "Plan", Values: []Value{b.link(c.Plan)}},
		Fact{Label: "Package", Values: []Value{b.link(c.Package)}},
		Fact{Label: "Source", Values: []Value{text(spoken(c.Source))}},
	)}
	page.Criteria = Table{Caption: "Each criterion of the close-out", Columns: []Column{{"Criterion", Key}, {"Success criterion", Key}, {"Status", Status}, {"Gate", Plain}, {"Owner", Plain}, {"Evidence", Prose}}}
	for _, x := range c.Criteria {
		page.Criteria.Rows = append(page.Criteria.Rows, Row{ID: anchor("criterion", x.Criterion), Cells: []Cell{{Values: []Value{code(x.Criterion)}}, {Values: []Value{code(x.SuccessCriterion)}}, {Values: []Value{criterionStatus(x.Status)}}, {Values: []Value{text(x.Gate)}}, {Values: []Value{text(x.Owner)}}, {Values: []Value{text(x.Evidence)}}}})
	}
	for _, x := range c.Blockers {
		page.Blockers = append(page.Blockers, Entry{Main: []Value{text(x.Name), word(spoken(x.Kind), Neutral)}, Meta: append([]Value{text("owner " + x.Owner)}, codes(x.Gates)...)})
	}
	for _, x := range c.Register {
		recorded := "not recorded"
		if x.Recorded {
			recorded = "recorded"
		}
		page.Register = append(page.Register, Entry{Main: []Value{text(x.Question)}, Meta: []Value{text("owner " + x.Owner), text("recommendation: " + x.Recommendation), text(recorded)}})
	}
	for _, x := range c.Seeds {
		page.Seeds = append(page.Seeds, Entry{Main: []Value{text(x.Title)}})
	}
	h := s.head(b, d)
	h.State = closeOutResult(c.Result)
	parts := []NavEntry{part("Criteria", "close-out-criteria")}
	for _, each := range []struct {
		label, id string
		n         int
	}{{"Blockers", "blockers", len(page.Blockers)}, {"Register", "register", len(page.Register)}, {"Follow-up seeds", "seeds", len(page.Seeds)}} {
		if each.n > 0 {
			parts = append(parts, part(each.label, each.id))
		}
	}
	parts = append(parts, part("Details", "details"))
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
	return content{head: s.head(b, d), body: page, outline: outline([]NavEntry{part("Details", "details")}, page.Record)}
}

func (s site) extension(b *bundle, d document, e snapshot.Extension) content {
	page := Extension{Record: s.record(b, d, nil)}
	page.Body.Frontmatter = e.Frontmatter
	h := s.head(b, d)
	h.Lead = nil
	return content{head: h, body: page, outline: outline([]NavEntry{part("Details", "details")}, page.Record)}
}
