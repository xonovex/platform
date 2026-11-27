package pages

import (
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// latestRuns is the number of runs the overview lists; the log page lists
// every run.
const latestRuns = 5

type overviewPage struct {
	Lead     string
	Phases   []phaseEntry
	Needs    []needEntry
	Activity table
	Log      value
}

// phaseEntry is one entry of the task list: the phase, its one status word
// and its one fact.
type phaseEntry struct {
	Name   value
	Status value
	Fact   string
}

type needEntry struct {
	Need  string
	Entry value
}

// phaseFacts say what Done of Total counts for each phase, as the counts of
// the Snapshot define it.
var phaseFacts = map[snapshot.PhaseName][2]string{
	snapshot.Research:   {"question answered", "questions answered"},
	snapshot.Decisions:  {"decision settled", "decisions settled"},
	snapshot.Plan:       {"note or correction with a disposition", "notes and corrections with a disposition"},
	snapshot.Critique:   {"finding with a disposition", "findings with a disposition"},
	snapshot.Work:       {"work item ready", "work items ready"},
	snapshot.Validation: {"work item passed, proven or accepted", "work items passed, proven or accepted"},
	snapshot.Delivery:   {"work item with delivery text", "work items with delivery text"},
	snapshot.CloseOut:   {"criterion met", "criteria met"},
}

func (s site) overview(b *bundle) content {
	v := b.View
	page := overviewPage{Log: link("Every run of the bundle", b.sectionURL(logSection))}
	title := b.Path
	if v.Model.Plan != nil {
		title, page.Lead = v.Model.Plan.Header.Title, v.Model.Plan.Header.Description
	}
	for _, p := range v.Phases {
		noun := phaseFacts[p.Name]
		fact := strconv.Itoa(p.Done) + " of " + count(p.Total, noun[0], noun[1])
		page.Phases = append(page.Phases, phaseEntry{Name: b.phaseLink(p.Name), Status: phaseStatus(p.Status), Fact: fact})
	}
	for _, a := range v.Attention {
		page.Needs = append(page.Needs, needEntry{Need: needs[a.Need], Entry: b.attentionLink(a)})
	}
	page.Activity = table{ID: "runs", Caption: "The latest runs, newest first", Head: []string{"When", "Skill", "Action", "By", "Log entry"}}
	for i, e := range v.Activity {
		if i == latestRuns {
			break
		}
		page.Activity.Rows = append(page.Activity.Rows, row{Cells: [][]value{{instant(e.At, s.snapshot.At)}, {code(e.Log.Skill)}, {text(string(e.Log.Action))}, {text(actor(e.By))}, {b.link(e.Log.ID)}}})
	}
	return content{title: title, template: "overview", main: page}
}

// phaseLink is the page of a phase: the section of its documents, or the
// plan or the close-out, which a bundle may not have yet.
func (b *bundle) phaseLink(name snapshot.PhaseName) value {
	label := phaseLabels[name]
	if sec, found := phaseSections[name]; found {
		return link(label, b.sectionURL(sec))
	}
	if id, found := b.single(name); found {
		return link(label, b.documentURL(id))
	}
	return text(label)
}

// single is the concept ID of the plan or the close-out record, the phases
// of one document each, when the bundle has it.
func (b *bundle) single(name snapshot.PhaseName) (workflow.ConceptID, bool) {
	m := b.View.Model
	switch {
	case name == snapshot.Plan && m.Plan != nil:
		return m.Plan.ID, true
	case name == snapshot.CloseOut && m.CloseOut != nil:
		return m.CloseOut.ID, true
	}
	return "", false
}

var phaseLabels = map[snapshot.PhaseName]string{
	snapshot.Research:   "Research",
	snapshot.Decisions:  "Decisions",
	snapshot.Plan:       "Plan",
	snapshot.Critique:   "Critique",
	snapshot.Work:       "Work",
	snapshot.Validation: "Validation",
	snapshot.Delivery:   "Delivery",
	snapshot.CloseOut:   "Close-out",
}

var phaseSections = map[snapshot.PhaseName]*section{
	snapshot.Research:   researchSection,
	snapshot.Decisions:  decisionsSection,
	snapshot.Critique:   critiquesSection,
	snapshot.Work:       workSection,
	snapshot.Validation: validationSection,
	snapshot.Delivery:   deliverySection,
}

// attentionLink leads to what needs the person: the row of the entry on the
// page of its document, or the document of a decision, a research correction
// or a note, whose file may also be a generated index or log.
func (b *bundle) attentionLink(a snapshot.Attention) value {
	target := text(a.Text)
	url, found := b.fileURL(string(a.Document) + ".md")
	if !found {
		return target
	}
	target.URL = url
	switch a.Need {
	case snapshot.CriterionFailing:
		target.URL += "#" + anchor("criterion", a.Item)
	case snapshot.FindingOpen:
		target.URL += "#" + anchor("finding", a.Item)
	case snapshot.QuestionOpen:
		target.URL += "#" + anchor("question", a.Item)
	case snapshot.PageCorrectionOpen:
		target.URL += "#" + anchor("correction", a.Item)
	case snapshot.NoteOpen:
		target.Text += " (line " + strconv.Itoa(a.Line) + ")"
	}
	return target
}

// anchor is the id of the row of an entry of a document, such as the finding
// F1 of a critique.
func anchor(kind, id string) string { return kind + "-" + slugOf(id) }

// slugOf keeps the letters, digits and hyphens of an id, so it is a valid
// fragment of a URL.
func slugOf(id string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, id)
}
