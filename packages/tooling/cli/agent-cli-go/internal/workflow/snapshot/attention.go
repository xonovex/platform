package snapshot

import (
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Need is what an entry of the attention list waits for the person to do.
type Need string

const (
	// DecisionOpen is a current decision that is not settled: open, paused or
	// partly settled.
	DecisionOpen Need = "decision"
	// CriterionFailing is an acceptance criterion of a current work item that
	// the latest verdict fails or blocks and that no decision accepts.
	CriterionFailing Need = "criterion"
	// FindingOpen is a critique finding without a disposition.
	FindingOpen Need = "finding"
	// QuestionOpen is a research question that no current decision answers.
	QuestionOpen Need = "question"
	// PageCorrectionOpen is a page correction without a disposition.
	PageCorrectionOpen Need = "page-correction"
	// ResearchCorrectionOpen is a research file that corrects earlier
	// research, without a disposition.
	ResearchCorrectionOpen Need = "research-correction"
	// NoteOpen is a FIXME note without a disposition.
	NoteOpen Need = "note"
)

// Attention is one entry of the "needs you" list. Document is the concept ID
// of the file that holds it, Item the id of the entry inside that file, empty
// for a decision, a research correction and a note, and Line the line of a
// note, zero otherwise. Text is the title or the text of the entry.
type Attention struct {
	Need     Need
	Document workflow.ConceptID
	Item     string
	Line     int
	Text     string
}

// attention lists what needs the person, grouped by need in the order of the
// Need constants, and in the order of the library within one need.
func attention(m workflow.Model, v View) []Attention {
	var out []Attention
	for _, d := range decisions(m) {
		if d.State != workflow.Settled {
			out = append(out, Attention{Need: DecisionOpen, Document: d.ID, Text: d.Header.Title})
		}
	}
	for _, work := range current(m) {
		for _, c := range progress.Of(m, work).Criteria {
			if (c.Outcome == workflow.Fail || c.Outcome == workflow.Blocked) && !c.Accepted() {
				out = append(out, Attention{Need: CriterionFailing, Document: work.ID, Item: c.Criterion.ID, Text: c.Criterion.Text})
			}
		}
	}
	for _, f := range trace.Waiting(v.Trace.Findings) {
		out = append(out, Attention{Need: FindingOpen, Document: f.Critique, Item: f.Finding.ID, Text: f.Finding.Title})
	}
	for _, q := range trace.Waiting(v.Trace.Questions) {
		out = append(out, Attention{Need: QuestionOpen, Document: q.Research, Item: q.Question.ID, Text: q.Question.Text})
	}
	for _, c := range trace.Waiting(v.Trace.PageCorrections) {
		out = append(out, Attention{Need: PageCorrectionOpen, Document: c.Research, Item: c.Correction.ID, Text: c.Correction.Text})
	}
	titles := map[workflow.ConceptID]string{}
	for _, r := range m.Research {
		titles[r.ID] = r.Header.Title
	}
	for _, c := range trace.Waiting(v.Trace.ResearchCorrections) {
		out = append(out, Attention{Need: ResearchCorrectionOpen, Document: c.Research, Text: titles[c.Research]})
	}
	for _, n := range trace.Waiting(v.Trace.Notes) {
		out = append(out, Attention{Need: NoteOpen, Document: workflow.ConceptID(strings.TrimSuffix(n.Note.Path, ".md")), Line: n.Note.Line, Text: n.Note.Quote()})
	}
	return out
}
