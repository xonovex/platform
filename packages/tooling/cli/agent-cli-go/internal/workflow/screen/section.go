package screen

import (
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// ResearchSection lists the research files, the corrected ones apart, every
// question and every correction.
type ResearchSection struct {
	Files       []Entry
	Corrected   []Entry
	Questions   []Entry
	Corrections []Entry
}

// DecisionsSection lists the decisions that need the reader, the settled
// ones and the deprecated ones.
type DecisionsSection struct {
	Open       []Entry
	Settled    []Entry
	Deprecated []Entry
}

// CritiqueSection lists the critiques and every finding.
type CritiqueSection struct {
	Critiques []Entry
	Findings  Table
}

// ValidationSection is the proof of each current work item with its last
// tree check, and the verdicts.
type ValidationSection struct {
	Items    Table
	Verdicts []Entry
}

// DeliverySection is the delivery state of each current work item with its
// delivery documents.
type DeliverySection struct {
	Items []Entry
}

// LogSection lists every run, newest first, by day.
type LogSection struct {
	Days []Day
}

// Day is the runs of one day.
type Day struct {
	Date string
	Runs []Run
}

// DiagramsSection lists the diagram files and the extension documents.
type DiagramsSection struct {
	Diagrams   []Diagram
	Extensions []Entry
}

// Diagram is one file of the diagrams directory: an image, the hint to fetch
// a file that Git LFS has not fetched, or a file to download.
type Diagram struct {
	Name    string
	URL     string
	Image   bool
	Pointer bool
	Hint    string
}

// sectionPage builds the page of one section.
func (s site) sectionPage(b *bundle, sec *section) content {
	var c content
	switch sec {
	case workSection:
		return s.workPage(b)
	case researchSection:
		c = s.researchSection(b)
	case decisionsSection:
		c = s.decisionsSection(b)
	case critiquesSection:
		c = s.critiqueSection(b)
	case validationSection:
		c = s.validationSection(b)
	case deliverySection:
		c = s.deliverySection(b)
	case logSection:
		c = s.logSection(b)
	default:
		c = s.diagramsSection(b)
	}
	c.head.Eyebrow, c.head.Title = []Value{text("Change: " + b.title())}, sec.label
	return c
}

// entry is a document in a list: its link and main values, and the meta
// line of its origin and last change.
func (s site) entry(b *bundle, meta workflow.Meta, main ...Value) Entry {
	changed := s.changed(b, meta)
	changed.Text = "changed"
	return Entry{Main: append([]Value{b.link(meta.ID)}, main...), Meta: []Value{text("written by " + origin(provenance.Of(meta).Written)), changed}}
}

func (s site) researchSection(b *bundle) content {
	m := b.View.Model
	corrected := map[workflow.ConceptID]bool{}
	for _, r := range m.Research {
		for _, id := range r.Corrects {
			corrected[id] = true
		}
	}
	answered := map[workflow.ConceptID]int{}
	for _, q := range b.View.Trace.Questions {
		if !q.Open() {
			answered[q.Research]++
		}
	}
	var page ResearchSection
	for _, r := range m.Research {
		e := s.entry(b, r.Meta, text(numbered(answered[r.ID], len(r.Questions), "question", "questions")+" answered"))
		if corrected[r.ID] {
			page.Corrected = append(page.Corrected, e)
		} else {
			page.Files = append(page.Files, e)
		}
	}
	for _, q := range b.View.Trace.Questions {
		page.Questions = append(page.Questions, question(b, q, true))
	}
	for _, c := range b.View.Trace.PageCorrections {
		page.Corrections = append(page.Corrections, pageCorrection(b, c, true))
	}
	for _, c := range b.View.Trace.ResearchCorrections {
		page.Corrections = append(page.Corrections, Entry{Main: append(append([]Value{b.link(c.Research), text("corrects")}, b.links(c.Corrects)...), dispositions(b, c.Records)...)})
	}
	c := b.View.Counts
	lead := count(len(m.Research), "research file", "research files") + ": " + numbered(c.Answered, c.Questions, "question", "questions") + " answered."
	return content{head: Head{Lead: []Value{text(lead)}}, body: page, outline: []NavEntry{part("Research files", "research"), part("Questions", "questions"), part("Corrections", "corrections")}}
}

func (s site) decisionsSection(b *bundle) content {
	var page DecisionsSection
	open := 0
	for _, d := range b.View.Model.Decisions {
		state := decisionState(d)
		main := []Value{state}
		if n := len(d.Accepts); n > 0 {
			main = append(main, text("accepts "+count(n, "criterion", "criteria")))
		}
		e := s.entry(b, d.Meta, main...)
		e.Meta = append([]Value{text(verification(provenance.Of(d.Meta)).Text)}, e.Meta...)
		switch state.Text {
		case "deprecated":
			page.Deprecated = append(page.Deprecated, e)
		case "settled":
			page.Settled = append(page.Settled, e)
		default:
			page.Open = append(page.Open, e)
			open++
		}
	}
	lead := count(len(b.View.Model.Decisions), "decision", "decisions") + ": " + itoa(len(page.Settled)) + " settled, " + itoa(open) + " not settled, " + itoa(len(page.Deprecated)) + " deprecated."
	var parts []NavEntry
	if open > 0 {
		parts = append(parts, part("Needs you", "needs-you"))
	}
	parts = append(parts, part("Settled", "settled"))
	if len(page.Deprecated) > 0 {
		parts = append(parts, part("Deprecated", "deprecated"))
	}
	return content{head: Head{Lead: []Value{text(lead)}}, body: page, outline: parts}
}

func (s site) critiqueSection(b *bundle) content {
	var page CritiqueSection
	for _, c := range b.View.Model.Critiques {
		page.Critiques = append(page.Critiques, s.entry(b, c.Meta, text(count(len(c.Findings), "finding", "findings"))))
	}
	page.Findings = findingsTable(b, "")
	c := b.View.Counts
	lead := count(len(page.Critiques), "critique", "critiques") + ": " + numbered(c.Dispositioned, c.Findings, "finding", "findings") + " with a disposition."
	return content{head: Head{Lead: []Value{text(lead)}}, body: page, outline: []NavEntry{part("Critiques", "critiques"), part("Findings", "findings-of-critiques")}}
}

func (s site) validationSection(b *bundle) content {
	back := b.sectionURL(validationSection)
	var page ValidationSection
	page.Items = Table{Caption: "The proof of each current work item and its last tree check", Columns: []Column{{"Work item", Prose}, {"Proof", Status}, {"Verdict", Plain}, {"Tree check", Status}, {"Checked", Plain}, {"Check", Plain}}}
	for _, item := range b.View.Items {
		c := s.check(b, item, back)
		verdict := []Value{text("no verdict")}
		if v := item.Progress.Verdict; v != nil {
			verdict = []Value{link("Verdict, "+spoken(v.Source), b.documentURL(v.ID))}
		}
		page.Items.Rows = append(page.Items.Rows, Row{Cells: []Cell{{Values: []Value{b.link(item.Work)}}, {Values: []Value{proofClass(item.Class)}}, {Values: verdict}, {Values: []Value{c.State}}, {Values: []Value{c.At}}, {Values: []Value{link("Check "+string(item.Work), c.Action)}}}})
	}
	for _, v := range b.View.Model.Verdicts {
		passed := 0
		for _, r := range v.Results {
			if r.Outcome == workflow.Pass {
				passed++
			}
		}
		page.Verdicts = append(page.Verdicts, s.entry(b, v.Meta, text(spoken(v.Source)), text(numbered(passed, len(v.Results), "criterion passes", "criteria pass"))))
	}
	h := Head{Lead: []Value{text(classLead(b.View))}, Action: link("Check every work item now", route.CheckURL(b.Name, "", back))}
	return content{head: h, body: page, outline: []NavEntry{part("Proof", "proof"), part("Verdicts", "verdicts")}}
}

// classLead counts the current items by the word of their proof.
func classLead(v *snapshot.View) string {
	var parts []string
	for _, each := range proofWords {
		if n := v.Counts.Classes[each.class]; n > 0 {
			parts = append(parts, itoa(n)+" "+each.word.Text)
		}
	}
	if len(parts) == 0 {
		return "The change has no current work item."
	}
	return count(len(v.Items), "work item", "work items") + ": " + joinAnd(parts) + "."
}

func (s site) deliverySection(b *bundle) content {
	var page DeliverySection
	states := map[string]int{}
	var order []string
	for _, item := range b.View.Items {
		w := deliveryWord(item)
		if states[w.Text] == 0 {
			order = append(order, w.Text)
		}
		states[w.Text]++
		e := Entry{Main: []Value{b.link(item.Work), w}}
		p := item.Progress
		if p.CommitMessage != nil {
			e.Meta = append(e.Meta, b.link(p.CommitMessage.ID))
		}
		if p.PullRequest != nil {
			e.Meta = append(e.Meta, b.link(p.PullRequest.ID))
		}
		for _, c := range p.Comments {
			e.Meta = append(e.Meta, b.link(c.ID))
		}
		page.Items = append(page.Items, e)
	}
	var parts []string
	for _, w := range order {
		parts = append(parts, itoa(states[w])+" "+w)
	}
	lead := "The change has no current work item."
	if len(parts) > 0 {
		lead = count(len(b.View.Items), "work item", "work items") + ": " + joinAnd(parts) + "."
	}
	return content{head: Head{Lead: []Value{text(lead)}}, body: page, outline: []NavEntry{part("Work items", "delivery-items")}}
}

func (s site) logSection(b *bundle) content {
	var page LogSection
	var parts []NavEntry
	for _, e := range b.View.Activity {
		date := e.At.UTC().Format("2006-01-02")
		if len(page.Days) == 0 || page.Days[len(page.Days)-1].Date != date {
			page.Days = append(page.Days, Day{Date: date})
			parts = append(parts, part(date, "day-"+date))
		}
		day := &page.Days[len(page.Days)-1]
		day.Runs = append(day.Runs, s.run(b, e.At, e.Log, e.By))
	}
	lead := count(len(b.View.Activity), "run", "runs") + ", newest first."
	return content{head: Head{Lead: []Value{text(lead)}}, body: page, outline: parts}
}

func (s site) diagramsSection(b *bundle) content {
	var page DiagramsSection
	for _, d := range b.View.Diagrams {
		shown := b.image(d)
		page.Diagrams = append(page.Diagrams, Diagram{Name: d.Name, URL: route.FileURL(b.Name, d.Name), Image: shown.Kind == markdown.Shown, Pointer: d.Pointer, Hint: d.Name + ": " + markdown.PointerHint})
	}
	for _, e := range b.View.Extensions {
		page.Extensions = append(page.Extensions, Entry{Main: []Value{b.link(e.ID)}, Meta: []Value{code(e.Path)}})
	}
	lead := count(len(page.Diagrams), "diagram file", "diagram files") + " and " + count(len(page.Extensions), "extension document", "extension documents") + "."
	return content{head: Head{Lead: []Value{text(lead)}}, body: page, outline: []NavEntry{part("Diagram files", "diagram-files"), part("Extension documents", "extensions")}}
}
