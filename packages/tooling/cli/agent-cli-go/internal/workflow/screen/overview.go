package screen

import (
	"path"
	"strconv"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// latestRuns is the number of runs the overview lists; the log page lists
// every run.
const latestRuns = 5

// Overview is the overview of a change: what needs the reader, the state of
// the work, the phases with the link to the flow of the documents, and the
// latest runs.
type Overview struct {
	Needs    []NeedGroup
	States   []StateCount
	Packages []PackageLine
	All      Value
	Legend   Legend
	Phases   []PhaseEntry
	Flow     Value
	Activity []Run
	Log      Value
}

// NeedGroup is what needs the reader for one action: the action with its
// count, the skill that takes it and each entry.
type NeedGroup struct {
	Heading string
	Skill   string
	Entries []NeedEntry
}

// NeedEntry is one thing that needs the reader: the link to it, its word and
// the age of its document.
type NeedEntry struct {
	Link Value
	Word Value
	Age  Value
}

// PackageLine is one work package in the work summary: its title, its state
// and how many of its items are delivered.
type PackageLine struct {
	Title Value
	State Value
	Fact  string
}

// PhaseEntry is one entry of the phase list: the phase, its one status word
// and its one fact, empty for a phase with nothing to count.
type PhaseEntry struct {
	Name   Value
	Key    snapshot.PhaseStatus
	Status Value
	Fact   string
}

// needs are the actions of the "needs you" list in their order, each with
// its noun and its skill. The findings of the read come last.
var needs = []struct {
	need             snapshot.Need
	verb             string
	singular, plural string
	skill            string
}{
	{snapshot.DecisionOpen, "Settle", "decision", "decisions", "settling-questions"},
	{snapshot.CriterionFailing, "Fix", "failing criterion", "failing criteria", "implementing-work-item"},
	{snapshot.QuestionOpen, "Answer", "research question", "research questions", "settling-questions"},
	{snapshot.FindingOpen, "Resolve", "critique finding", "critique findings", "revising-plan"},
	{snapshot.NoteOpen, "Apply", "FIXME note", "FIXME notes", "revising-plan"},
	{snapshot.PageCorrectionOpen, "Apply", "page correction", "page corrections", "revising-plan"},
	{snapshot.ResearchCorrectionOpen, "Apply", "research correction", "research corrections", "revising-plan"},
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

func (s site) overview(b *bundle) content {
	v := b.View
	page := Overview{States: stateCounts(v.Counts), All: link("All work", b.sectionURL(workSection)), Legend: legend(), Flow: link("Flow of the documents", b.flowURL(route.FlowView{}, "")), Log: link("Full log", b.sectionURL(logSection))}
	page.Needs = s.needGroups(b)
	for _, p := range s.packages(b) {
		line := PackageLine{Title: link(p.Title, b.sectionURL(workSection)+"#"+p.ID), State: p.State, Fact: count(len(p.Rows), "work item", "work items")}
		switch {
		case len(p.Rows) == 0:
			line.Fact = "no current work item"
		case p.State.Text != "":
			delivered := 0
			for _, r := range p.Rows {
				if r.State.Text == itemState(snapshot.ItemDelivered).Text {
					delivered++
				}
			}
			line.Fact = numbered(delivered, len(p.Rows), "work item", "work items") + " delivered"
		}
		page.Packages = append(page.Packages, line)
	}
	for _, p := range v.Phases {
		entry := PhaseEntry{Name: b.phaseLink(p.Name), Key: p.Status, Status: phaseStatus(p.Status)}
		if p.Total > 0 {
			noun := phaseFacts[p.Name]
			entry.Fact = numbered(p.Done, p.Total, noun[0], noun[1])
		}
		page.Phases = append(page.Phases, entry)
	}
	for i, e := range v.Activity {
		if i == latestRuns {
			break
		}
		page.Activity = append(page.Activity, s.run(b, e.At, e.Log, e.By))
	}
	needing := 0
	for _, g := range page.Needs {
		needing += len(g.Entries)
	}
	lead := []Value{text(progressSentence(v.Phases) + " " + needSentence(needing))}
	h := Head{Eyebrow: []Value{text("Change"), code(path.Base(b.Path))}, Title: b.title(), Lead: lead}
	parts := []NavEntry{part("Needs you", "needs-you"), part("Work", "work-summary"), part("Phases", "phases"), part("Latest activity", "activity")}
	return content{head: h, body: page, outline: parts}
}

// progressSentence names the furthest phase that has started and its status.
func progressSentence(phases []snapshot.Phase) string {
	var last snapshot.Phase
	for _, p := range phases {
		if p.Status != snapshot.NotStarted {
			last = p
		}
	}
	switch last.Status {
	case "":
		return "No phase has started."
	case snapshot.Done:
		return phaseLabels[last.Name] + " is done."
	case snapshot.NeedsYou:
		return phaseLabels[last.Name] + " needs you."
	}
	return phaseLabels[last.Name] + " is in progress."
}

func needSentence(n int) string {
	switch n {
	case 0:
		return "Nothing needs you now."
	case 1:
		return "1 thing needs you."
	}
	return strconv.Itoa(n) + " things need you."
}

// needGroups groups what needs the reader by the action it asks for, and
// adds the findings of the latest read last.
func (s site) needGroups(b *bundle) []NeedGroup {
	var out []NeedGroup
	for _, n := range needs {
		var entries []NeedEntry
		for _, a := range b.View.Attention {
			if a.Need == n.need {
				entries = append(entries, s.needEntry(b, a))
			}
		}
		if len(entries) > 0 {
			out = append(out, NeedGroup{Heading: n.verb + " " + count(len(entries), n.singular, n.plural), Skill: n.skill, Entries: entries})
		}
	}
	if n := len(b.Findings); n > 0 {
		out = append(out, NeedGroup{Heading: "Fix " + count(n, "finding", "findings") + " of the bundle", Entries: []NeedEntry{{Link: link("Findings of the latest read", b.sectionURL(findingsSection))}}})
	}
	return out
}

// needEntry is one entry of the "needs you" list: the link to the row of the
// entry on the page of its document, or the document itself, with the word
// of the entry and the age of the document.
func (s site) needEntry(b *bundle, a snapshot.Attention) NeedEntry {
	e := NeedEntry{Link: text(a.Text)}
	d, known := b.documents[a.Document]
	if known {
		e.Age = s.changed(b, d.meta)
		e.Age.Text = "changed"
	}
	if url, found := b.fileURL(string(a.Document) + ".md"); found {
		e.Link.URL = url
		switch a.Need {
		case snapshot.CriterionFailing:
			e.Link.URL += "#" + anchor("criterion", a.Item)
		case snapshot.FindingOpen:
			e.Link.URL += "#" + anchor("finding", a.Item)
		case snapshot.QuestionOpen:
			e.Link.URL += "#" + anchor("question", a.Item)
		case snapshot.PageCorrectionOpen:
			e.Link.URL += "#" + anchor("correction", a.Item)
		case snapshot.NoteOpen:
			e.Link.Text += " (line " + strconv.Itoa(a.Line) + ")"
		}
	}
	switch x := d.typed.(type) {
	case workflow.Decision:
		e.Word = decisionState(x)
	case workflow.WorkItem:
		item, _ := b.item(x.ID)
		for _, c := range item.Progress.Criteria {
			if c.Criterion.ID == a.Item {
				e.Word = outcome(c.Outcome)
			}
		}
	case workflow.Critique:
		for _, f := range b.View.Trace.Findings {
			if f.Critique == x.ID && f.Finding.ID == a.Item {
				e.Word = severity(f.Finding.Severity)
			}
		}
	case workflow.Research:
		e.Word = word("open", Attention)
	}
	return e
}

// phaseLink is the page of a phase: the section of its documents, or the
// plan or the close-out, which a bundle may not have yet.
func (b *bundle) phaseLink(name snapshot.PhaseName) Value {
	label := phaseLabels[name]
	if sec, found := phaseSections[name]; found {
		return link(label, b.sectionURL(sec))
	}
	m := b.View.Model
	switch {
	case name == snapshot.Plan && m.Plan != nil:
		return link(label, b.documentURL(m.Plan.ID))
	case name == snapshot.CloseOut && m.CloseOut != nil:
		return link(label, b.documentURL(m.CloseOut.ID))
	}
	return text(label)
}
