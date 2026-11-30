package screen

import (
	"slices"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// Pipeline is the eight phases of a change in the order of the workflow. The
// overview of a change shows it as a map of connected phase panels with the
// facts of each phase and what waits in it. Where the room is small it shows
// as the marks alone; then the name and the status of each step are in the
// page for assistive technology.
type Pipeline struct {
	Steps []PipelineStep
}

// PipelineStep is one phase of a pipeline: its name, which is a link when
// the phase has a page, and the mark and the word of its status. A step of
// the map of an overview has its facts too: what the phase counts, as "11 of
// 11" and "questions", with Bar as the share of it that is done, the number
// of documents of its page in words, whether the next action of the change
// waits in it, and the actions that wait in it. A step that counts nothing
// has an empty figure and unit and no bar.
type PipelineStep struct {
	Name      Value
	Mark      Mark
	Status    Value
	Figure    string
	Unit      string
	Bar       []MeterSegment
	Documents string
	Next      bool
	Waits     []PhaseWait
}

// PhaseWait is one action that waits in a phase: its words, which link to
// what the action is about, the skill that takes it, empty when no skill
// does, and the mark and the tone of the action: due, or failing for the fix
// of what fails.
type PhaseWait struct {
	Words []Value
	Skill string
	Mark  Mark
	Tone  Tone
}

// phaseNouns name what Done of Total counts for each phase, as the counts of
// the Snapshot define it: the noun in the singular and the plural, and the
// words that say when one of them counts as done.
var phaseNouns = map[snapshot.PhaseName]struct {
	singular, plural string
	done             string
}{
	snapshot.Research:   {"question", "questions", "answered"},
	snapshot.Decisions:  {"decision", "decisions", "settled"},
	snapshot.Plan:       {"note or correction", "notes and corrections", "with a disposition"},
	snapshot.Critique:   {"finding", "findings", "with a disposition"},
	snapshot.Work:       {"work item", "work items", "ready"},
	snapshot.Validation: {"work item", "work items", "passed, proven or accepted"},
	snapshot.Delivery:   {"work item", "work items", "with delivery text"},
	snapshot.CloseOut:   {"criterion", "criteria", "met"},
}

// PhaseCount says what the figure of one phase counts, as "11 of 11
// questions answered". Three phases count work items, each by its own rule,
// so the step shows the noun alone and this sentence tells them apart.
type PhaseCount struct {
	Phase string
	Fact  string
}

// phaseMark is the mark of the status of a phase.
func phaseMark(s snapshot.PhaseStatus) Mark {
	switch s {
	case snapshot.Done:
		return MarkDone
	case snapshot.NeedsYou:
		return MarkDue
	case snapshot.InProgress:
		return MarkInProgress
	}
	return MarkPending
}

// pipeline is the phases of a bundle as steps with the name, the mark and
// the status word of each.
func (b *bundle) pipeline() Pipeline {
	var out Pipeline
	for _, p := range b.View.Phases {
		out.Steps = append(out.Steps, PipelineStep{Name: b.phaseLink(p.Name), Mark: phaseMark(p.Status), Status: phaseStatus(p.Status)})
	}
	return out
}

// phaseMap is the pipeline of a bundle with the facts of each phase and the
// actions that wait in it: one for each group of the "needs you" list, as a
// link to the group, or the next action of the change when the list is
// empty. The step of the phase of the next action has Next set. A phase with
// nothing to count has no figure and no bar.
func (b *bundle) phaseMap(groups []NeedGroup, a action, due bool) Pipeline {
	out := b.pipeline()
	for i, p := range b.View.Phases {
		step := &out.Steps[i]
		step.Documents = count(b.phaseDocuments(p.Name), "document", "documents")
		if p.Total > 0 {
			noun := phaseNouns[p.Name]
			step.Figure, step.Unit = itoa(p.Done)+" of "+itoa(p.Total), plural(p.Total, noun.singular, noun.plural)
			step.Bar = segments([]MeterPart{{Word: word(noun.done, Positive), Count: p.Done}, {Word: text("the rest"), Count: p.Total - p.Done, Rest: true}})
		}
		for _, g := range groups {
			if g.need.Phase() == p.Name {
				step.Waits = append(step.Waits, phaseWait(one(link(g.Heading, "#"+g.ID)), g.Skill, g.need == snapshot.CriterionFailing))
			}
		}
		if due && a.phase == p.Name {
			step.Next = true
			if len(groups) == 0 {
				step.Waits = []PhaseWait{phaseWait(sentenceCase(a.words), a.skill, a.failing)}
			}
		}
	}
	return out
}

// phaseWait is an action that waits in a phase, with the mark and the tone
// of a fix when it is one.
func phaseWait(words []Value, skill string, failing bool) PhaseWait {
	if failing {
		return PhaseWait{Words: words, Skill: skill, Mark: MarkFailing, Tone: Risk}
	}
	return PhaseWait{Words: words, Skill: skill, Mark: MarkDue, Tone: Attention}
}

// sentenceCase is the words of an action with a capital letter at the start
// of the first one, so the words stand alone.
func sentenceCase(words []Value) []Value {
	out := slices.Clone(words)
	out[0].Text = capital(out[0].Text)
	return out
}

// phaseDocuments is the number of documents of the page of a phase: the
// documents that its section lists, or the one document of the plan or the
// close-out when the change has it.
func (b *bundle) phaseDocuments(name snapshot.PhaseName) int {
	m := b.View.Model
	switch {
	case name == snapshot.Plan && m.Plan != nil, name == snapshot.CloseOut && m.CloseOut != nil:
		return 1
	}
	return b.listed()[phaseSections[name]]
}

// phaseCounts is the sentence of each phase that counts something.
func phaseCounts(phases []snapshot.Phase) []PhaseCount {
	var out []PhaseCount
	for _, p := range phases {
		if p.Total > 0 {
			noun := phaseNouns[p.Name]
			out = append(out, PhaseCount{Phase: phaseLabels[p.Name], Fact: numbered(p.Done, p.Total, noun.singular, noun.plural) + " " + noun.done})
		}
	}
	return out
}

// donePhases is the number of phases that are done.
func donePhases(phases []snapshot.Phase) int {
	n := 0
	for _, p := range phases {
		if p.Status == snapshot.Done {
			n++
		}
	}
	return n
}

// phasesDone says how many of the phases are done, as "7 of 8 phases done".
func phasesDone(phases []snapshot.Phase) string {
	return numbered(donePhases(phases), len(phases), "phase", "phases") + " done"
}
