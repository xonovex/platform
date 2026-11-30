package screen

import (
	"slices"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// ResearchFile is the page of a research file: its questions by state, its
// questions and the corrections it asks of pages.
type ResearchFile struct {
	Record
	Summary     Summary
	Questions   Listing
	Corrections Listing
}

func (s site) researchSection(b *bundle) content {
	m := b.View.Model
	if len(m.Research) == 0 {
		return content{body: ResearchSection{Empty: &Empty{Title: "No research file", Text: one(text("A research file holds the checked facts of the change and the questions that the facts leave open. The bundle has none yet."))}}}
	}
	corrected := map[workflow.ConceptID]bool{}
	for _, r := range m.Research {
		for _, id := range r.Corrects {
			corrected[id] = true
		}
	}
	// The open questions of a file stand before its answered ones.
	type asked struct{ open, answered []ListRow }
	byFile := map[workflow.ConceptID]*asked{}
	for _, r := range m.Research {
		byFile[r.ID] = &asked{}
	}
	for _, q := range b.View.Trace.Questions {
		of := byFile[q.Research]
		if q.Open() {
			of.open = append(of.open, questionRow(b, q, false))
		} else {
			of.answered = append(of.answered, questionRow(b, q, false))
		}
	}
	top := 0
	metas := make([]workflow.Meta, len(m.Research))
	for i, r := range m.Research {
		top = max(top, len(r.Questions))
		metas[i] = r.Meta
	}
	origin := sayOnce("research file", metas, false)
	var files []ListRow
	var questions []ListGroup
	for i, r := range m.Research {
		title := append(one(b.link(r.ID)), origin.Differs[i]...)
		if corrected[r.ID] {
			title = append(title, word("corrected", Neutral))
		}
		changed := s.changed(b, r.Meta)
		of := byFile[r.ID]
		files = append(files, ListRow{Cells: []ListCell{{Values: title}, measure(len(of.answered), top, "questions answered", "of "+itoa(len(r.Questions))), {Values: one(changed)}}})
		if rows := append(of.open, of.answered...); len(rows) > 0 {
			questions = append(questions, ListGroup{Title: one(b.link(r.ID)), Count: count(len(rows), "question", "questions"), Rows: rows})
		}
	}
	var corrections []ListRow
	revised := 0
	for _, c := range b.View.Trace.PageCorrections {
		corrections = append(corrections, ListRow{ID: anchor("correction", c.Correction.ID), Cells: cells([]Value{code(c.Correction.ID), text(c.Correction.Text)}, one(text(c.Correction.Page)), one(b.link(c.Research)), dispositions(b, c.Records))})
		if !c.Open() {
			revised++
		}
	}
	for _, c := range b.View.Trace.ResearchCorrections {
		corrections = append(corrections, ListRow{Cells: cells(append([]Value{b.link(c.Research), text("corrects")}, joined(b.links(c.Corrects))...), nil, nil, dispositions(b, c.Records))})
		if !c.Open() {
			revised++
		}
	}
	c := b.View.Counts
	page := ResearchSection{
		Summary: Summary{
			Meters: []TitledMeter{questionMeter(c.Questions-c.Answered, c.Answered)},
			Stats:  []Stat{{Label: "Research files", Count: len(m.Research)}, {Label: "Corrections", Count: len(corrections), Note: note(withDisposition(revised, len(corrections)))}},
			Note:   one(text(origin.Sentence)),
		},
		Files: Listing{
			Section: Section{ID: "research", Title: "Research files", Count: itoa(len(files))},
			List:    List{Caption: "The research files", Columns: []Column{{"Research file", Title}, {"Questions answered", Measure}, {"Changed", Age}}, Groups: ungrouped(files)},
		},
	}
	parts := []NavEntry{page.Files.Section.entry()}
	if len(questions) > 0 {
		page.Questions = questionListing(itoa(c.Questions), List{Caption: "The questions of each research file and the decisions that answer each", Columns: []Column{{"Question", Title}, {"Answered by", Wide}}, Groups: questions})
		parts = append(parts, page.Questions.Section.entry())
	}
	if len(corrections) > 0 {
		page.Corrections = Folded{
			Fold: Fold{ID: "corrections", Title: "Corrections", Count: itoa(len(corrections))},
			List: List{Caption: "The corrections that research asks of pages and of earlier research", Columns: []Column{{"Correction", Title}, {"Page", Note}, {"Research file", Plain}, {"Disposition", Wide}}, Groups: ungrouped(corrections), Quiet: true},
		}
		parts = append(parts, part(page.Corrections.Fold.Title, page.Corrections.Fold.ID))
	}
	return content{body: page, outline: parts}
}

// questionStates is the facet of the state of a question, in the order of
// the meter of the questions.
var questionStates = facet{label: "State", order: []string{"open", "answered"}}

// questionListing is the part of a page with the questions of research, of
// the count, as the list.
func questionListing(count string, list List) Listing {
	return Listing{
		Section: Section{ID: "questions", Title: "Questions", Count: count},
		Filter:  newFilter("question", "questions", []facet{questionStates}, traits(list)),
		List:    list,
	}
}

// questionMeter is the meter of the questions by state.
func questionMeter(open, answered int) TitledMeter {
	return TitledMeter{
		Title: count(open+answered, "question", "questions"),
		Meter: NewMeter("Questions by state", []MeterPart{{Word: word("open", Attention), Count: open}, {Word: word("answered", Positive), Count: answered}}),
	}
}

// withDisposition says how many entries of a list have a disposition, and
// nothing for an empty list.
func withDisposition(n, total int) string {
	if total == 0 {
		return ""
	}
	return itoa(n) + " with a disposition"
}

// questionRow is one question of research: its text, and the decisions that
// answer it or the word open. withID starts the row with the ID of the
// question.
func questionRow(b *bundle, q trace.Question, withID bool) ListRow {
	answer, state := one(word("open", Attention)), "open"
	if !q.Open() {
		answer, state = joined(b.links(q.AnsweredBy)), "answered"
	}
	row := ListRow{ID: anchor("question", q.Question.ID), Traits: []Trait{trait(questionStates.label, state)}, Cells: cells(one(text(q.Question.Text)), answer)}
	if withID {
		row.Cells = append(cells(one(code(q.Question.ID))), row.Cells...)
	}
	return row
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

func (s site) researchFile(b *bundle, d document, r workflow.Research) content {
	var notices []Notice
	for _, other := range b.View.Model.Research {
		if slices.Contains(other.Corrects, r.ID) {
			notices = append(notices, Notice{Tone: Attention, Text: []Value{text("Later research corrects this research: "), b.link(other.ID), text(".")}})
		}
	}
	page := ResearchFile{Record: s.record(b, d, notices,
		Fact{Label: "Subject", Values: []Value{text(r.Subject)}},
		Fact{Label: "Roles", Values: texts(r.Roles)},
		Fact{Label: "Skills to consult", Values: codes(r.SkillsToConsult)},
	)}
	var questions, corrections []ListRow
	open := 0
	for _, q := range b.View.Trace.Questions {
		if q.Research == r.ID {
			questions = append(questions, questionRow(b, q, true))
			if q.Open() {
				open++
			}
		}
	}
	revised := 0
	for _, c := range b.View.Trace.PageCorrections {
		if c.Research == r.ID {
			corrections = append(corrections, ListRow{ID: anchor("correction", c.Correction.ID), Cells: cells(one(code(c.Correction.ID)), one(text(c.Correction.Text)), one(text(c.Correction.Page)), dispositions(b, c.Records))})
			if !c.Open() {
				revised++
			}
		}
	}
	page.Summary.Stats = []Stat{{Label: "Kind", Words: one(text(r.Kind))}, {Label: "Roles", Count: len(r.Roles)}, {Label: "Page corrections", Count: len(corrections), Note: note(withDisposition(revised, len(corrections)))}}
	var parts []NavEntry
	if len(questions) > 0 {
		page.Summary.Meters = []TitledMeter{questionMeter(open, len(questions)-open)}
		page.Questions = questionListing(itoa(len(questions)), List{Caption: "The questions and the decisions that answer each", Columns: []Column{{"ID", Key}, {"Question", Title}, {"Answered by", Wide}}, Groups: ungrouped(questions)})
		parts = append(parts, page.Questions.Section.entry())
	}
	if len(corrections) > 0 {
		page.Corrections = Listing{
			Section: Section{ID: "page-corrections", Title: "Page corrections", Count: itoa(len(corrections))},
			List:    List{Caption: "The corrections that the research asks of pages", Columns: []Column{{"ID", Key}, {"Correction", Title}, {"Page", Note}, {"Disposition", Wide}}, Groups: ungrouped(corrections), Quiet: true},
		}
		parts = append(parts, page.Corrections.Section.entry())
	}
	return content{head: s.head(b, d), body: page, outline: outline(parts, page.Record)}
}
