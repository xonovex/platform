// Package trace links the items of a bundle that wait on a person to what
// answers them: each research question to the decisions that answer it, and
// each FIXME note, critique finding, page correction and research correction,
// the four inputs of revising-plan, to the typed dispositions of its runs. It
// also links each success criterion of the plan to the close-out and each
// decision to the work, code notes and comments that cite it. An item without
// an answer or a disposition is open; that is a fact for the viewer, never a
// finding. It reads the typed model and the notes it is given only.
package trace

import (
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/body"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// revisingPlan is the skill whose log entries record dispositions.
const revisingPlan = "revising-plan"

// Waiter is a traced item that can wait on a person.
type Waiter interface{ Open() bool }

// Waiting keeps the items of a list that are open, in their order.
func Waiting[T Waiter](list []T) []T {
	var out []T
	for _, item := range list {
		if item.Open() {
			out = append(out, item)
		}
	}
	return out
}

// Record is one typed disposition with the run of revising-plan that wrote it.
type Record struct {
	Log         workflow.ConceptID
	At          time.Time
	Disposition workflow.Disposition
}

// records lists the dispositions of the runs of revising-plan, oldest first,
// with the concept ID in ascending order between runs of the same instant.
func records(m workflow.Model) []Record {
	var out []Record
	for _, log := range m.LogEntries {
		if log.Skill != revisingPlan {
			continue
		}
		for _, d := range log.Dispositions {
			out = append(out, Record{Log: log.ID, At: log.Header.Generated.At, Disposition: d})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].At.Equal(out[j].At) {
			return out[i].At.Before(out[j].At)
		}
		return ecma.Less(string(out[i].Log), string(out[j].Log))
	})
	return out
}

func matching(all []Record, keep func(workflow.Disposition) bool) []Record {
	var out []Record
	for _, r := range all {
		if keep(r.Disposition) {
			out = append(out, r)
		}
	}
	return out
}

// Question is one research question with the current decisions whose answers
// name it.
type Question struct {
	Research   workflow.ConceptID
	Question   workflow.Question
	AnsweredBy []workflow.ConceptID
}

// Open reports a question that no current decision answers.
func (q Question) Open() bool { return len(q.AnsweredBy) == 0 }

// Questions lists every question of every current research file, one that is
// neither deprecated nor corrected by another research file, in research and
// question order. Only a decision that is not deprecated answers.
func Questions(m workflow.Model) []Question {
	corrected := map[workflow.ConceptID]bool{}
	for _, r := range m.Research {
		for _, id := range r.Corrects {
			corrected[id] = true
		}
	}
	var out []Question
	for _, r := range m.Research {
		if r.Header.Status == workflow.Deprecated || corrected[r.ID] {
			continue
		}
		for _, q := range r.Questions {
			question := Question{Research: r.ID, Question: q}
			for _, d := range m.Decisions {
				if d.Header.Status != workflow.Deprecated && answers(d, r.ID, q.ID) {
					question.AnsweredBy = append(question.AnsweredBy, d.ID)
				}
			}
			out = append(out, question)
		}
	}
	return out
}

func answers(d workflow.Decision, research workflow.ConceptID, question string) bool {
	for _, a := range d.Answers {
		if a.Research == research && a.Question == question {
			return true
		}
	}
	return false
}

// PageCorrection is one page correction of a research file with the
// dispositions that name it.
type PageCorrection struct {
	Research   workflow.ConceptID
	Correction workflow.PageCorrection
	Records    []Record
}

// Open reports a page correction without a disposition.
func (c PageCorrection) Open() bool { return len(c.Records) == 0 }

// PageCorrections lists every page correction of every research file, in
// research and entry order. A disposition names one when its source is the
// research file and its item the correction id.
func PageCorrections(m workflow.Model) []PageCorrection {
	all := records(m)
	var out []PageCorrection
	for _, r := range m.Research {
		for _, c := range r.PageCorrections {
			out = append(out, PageCorrection{Research: r.ID, Correction: c, Records: matching(all, func(d workflow.Disposition) bool {
				return d.Source == string(r.ID) && d.Item == c.ID
			})})
		}
	}
	return out
}

// Finding is one finding of a critique with the dispositions that name it.
type Finding struct {
	Critique workflow.ConceptID
	Finding  workflow.Finding
	Records  []Record
}

// Open reports a finding without a disposition.
func (f Finding) Open() bool { return len(f.Records) == 0 }

// Findings lists every finding of every critique, in critique and entry
// order. A disposition names one when its source is the critique and its item
// the finding id.
func Findings(m workflow.Model) []Finding {
	all := records(m)
	var out []Finding
	for _, c := range m.Critiques {
		for _, f := range c.Findings {
			out = append(out, Finding{Critique: c.ID, Finding: f, Records: matching(all, func(d workflow.Disposition) bool {
				return d.Source == string(c.ID) && d.Item == f.ID
			})})
		}
	}
	return out
}

// ResearchCorrection is a research file that corrects earlier research, with
// the dispositions of the correction.
type ResearchCorrection struct {
	Research workflow.ConceptID
	Corrects []workflow.ConceptID
	Records  []Record
}

// Open reports a research correction without a disposition.
func (c ResearchCorrection) Open() bool { return len(c.Records) == 0 }

// ResearchCorrections lists every research file whose corrects is not empty,
// in research order. A disposition belongs to the correction when its source
// is the research file and its item is not one of its page correction ids.
func ResearchCorrections(m workflow.Model) []ResearchCorrection {
	all := records(m)
	var out []ResearchCorrection
	for _, r := range m.Research {
		if len(r.Corrects) == 0 {
			continue
		}
		pages := map[string]bool{}
		for _, c := range r.PageCorrections {
			pages[c.ID] = true
		}
		out = append(out, ResearchCorrection{Research: r.ID, Corrects: r.Corrects, Records: matching(all, func(d workflow.Disposition) bool {
			return d.Source == string(r.ID) && !pages[d.Item]
		})})
	}
	return out
}

// Note is one FIXME note with the dispositions that quote it. Stays is true
// for a note in an append-only file, a decision, research or critique, which
// keeps the note after its disposition.
type Note struct {
	Note    body.Note
	Stays   bool
	Records []Record
}

// Open reports a note without a disposition.
func (n Note) Open() bool { return len(n.Records) == 0 }

// Notes links the FIXME notes of a bundle, as pkg/body finds them, to the
// dispositions whose item quotes the note as plan-bundle.py fixme prints it.
func Notes(m workflow.Model, notes []body.Note) []Note {
	appendOnly := map[workflow.ConceptID]bool{}
	for _, d := range m.Decisions {
		appendOnly[d.ID] = true
	}
	for _, r := range m.Research {
		appendOnly[r.ID] = true
	}
	for _, c := range m.Critiques {
		appendOnly[c.ID] = true
	}
	all := records(m)
	var out []Note
	for _, n := range notes {
		quote := n.Quote()
		out = append(out, Note{Note: n, Stays: appendOnly[workflow.ConceptID(strings.TrimSuffix(n.Path, ".md"))], Records: matching(all, func(d workflow.Disposition) bool {
			return d.Item == quote
		})})
	}
	return out
}

// Criterion is one success criterion of the plan with the close-out criteria
// that check it.
type Criterion struct {
	Criterion workflow.SuccessCriterion
	CloseOut  []workflow.CloseOutCriterion
}

// Criteria lists the success criteria of the plan in their order, each with
// the close-out criteria whose success_criterion names it.
func Criteria(m workflow.Model) []Criterion {
	if m.Plan == nil {
		return nil
	}
	var out []Criterion
	for _, c := range m.Plan.SuccessCriteria {
		criterion := Criterion{Criterion: c}
		if m.CloseOut != nil {
			for _, checked := range m.CloseOut.Criteria {
				if checked.SuccessCriterion == c.ID {
					criterion.CloseOut = append(criterion.CloseOut, checked)
				}
			}
		}
		out = append(out, criterion)
	}
	return out
}

// Decision is one decision with what cites it: the work items that apply it,
// the work items that wait on it, the decisions that depend on it, the
// implementation notes that tie it to code and the inline comments that
// explain it.
type Decision struct {
	Decision   workflow.ConceptID
	Applied    []workflow.ConceptID
	Awaited    []workflow.ConceptID
	Dependents []workflow.ConceptID
	Notes      []workflow.ConceptID
	Comments   []workflow.ConceptID
}

// Decisions lists every decision in concept ID order with what cites it, each
// list in concept ID order.
func Decisions(m workflow.Model) []Decision {
	var out []Decision
	for _, d := range m.Decisions {
		t := Decision{Decision: d.ID}
		for _, w := range m.WorkItems {
			if slices.Contains(w.Decisions, d.ID) {
				t.Applied = append(t.Applied, w.ID)
			}
			if slices.Contains(w.WaitsOn, d.ID) {
				t.Awaited = append(t.Awaited, w.ID)
			}
		}
		for _, other := range m.Decisions {
			if slices.Contains(other.DependsOn, d.ID) {
				t.Dependents = append(t.Dependents, other.ID)
			}
		}
		for _, n := range m.ImplementationNotes {
			for _, note := range n.DecisionNotes {
				if note.Decision == d.ID {
					t.Notes = append(t.Notes, n.ID)
					break
				}
			}
		}
		for _, c := range m.InlineComments {
			if c.Decision == d.ID {
				t.Comments = append(t.Comments, c.ID)
			}
		}
		out = append(out, t)
	}
	return out
}
