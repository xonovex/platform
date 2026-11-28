package screen

import (
	"strings"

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

// ValidationSection is the proof of each current work item: the items by
// the word of their proof, what the tree checks found, the link that checks
// every item, one row for each item, what all verdicts share, and the
// verdicts that are not the latest of a current item. Checked is whether a
// tree check ran for any item.
type ValidationSection struct {
	Summary Meter
	Tree    string
	Action  Value
	Checked bool
	Rows    []ProofRow
	Shared  string
	Earlier []Entry
}

// ProofRow is the proof of one work item: the word, the item, the note of
// an accepted failure, the result of each criterion as a pip, how many of
// them pass with the words that complete the count, its latest verdict with
// its age and the facts that not every verdict shares, and its last tree
// check.
type ProofRow struct {
	Proof   Value
	Item    Value
	Note    []Value
	Pips    []Value
	Count   string
	Unit    string
	Verdict Value
	Meta    []Value
	Age     Value
	Check   Check
}

// DeliverySection is the delivery of the current work items: the items by
// the word of their delivery, and one group for each word.
type DeliverySection struct {
	Summary Meter
	Groups  []DeliveryGroup
}

// DeliveryGroup is the work items with one word of the Deliver step: the
// word, the number of items and its unit. A group with delivery documents
// has a row for each item; a group without them lists the titles.
type DeliveryGroup struct {
	ID     string
	Word   Value
	Count  int
	Unit   string
	Rows   []DeliveryRow
	Titles []Value
}

// DeliveryRow is one work item with its delivery documents by kind.
type DeliveryRow struct {
	Item        Value
	Commits     []Value
	PullRequest []Value
	Comments    []Value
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
	page := ValidationSection{Action: link("Check every work item now", route.CheckURL(b.Name, "", back))}
	var parts []MeterPart
	for _, each := range proofWords {
		if n := b.View.Counts.Classes[each.class]; n > 0 {
			parts = append(parts, MeterPart{Word: each.word, Count: n, Note: each.meaning})
		}
	}
	page.Summary = NewMeter("Work items by proof", parts)
	latest := map[workflow.ConceptID]bool{}
	var facts [][]string
	var with []int
	var found []string
	for i, item := range b.View.Items {
		row := ProofRow{Proof: proofClass(item.Class), Item: b.link(item.Work), Check: s.check(b, item, back)}
		if item.Class == snapshot.Accepted {
			row.Note = b.acceptances(item.Progress)
		}
		if v := item.Progress.Verdict; v != nil {
			latest[v.ID] = true
			row.Verdict, row.Age = link("Verdict", b.documentURL(v.ID)), s.changed(b, v.Meta)
			passed := 0
			for _, c := range item.Progress.Criteria {
				w := resultWord(c.Outcome, c)
				row.Pips = append(row.Pips, w)
				if w.Tone == Positive && !c.Accepted() {
					passed++
				}
			}
			row.Count = itoa(passed) + " of " + itoa(len(row.Pips))
			row.Unit = plural(len(row.Pips), "criterion passes", "criteria pass")
			facts = append(facts, []string{spoken(v.Source), "written by " + origin(provenance.Of(v.Meta).Written)})
			with = append(with, i)
		}
		page.Checked = page.Checked || !item.Check.At.IsZero()
		found = append(found, row.Check.State.Text)
		page.Rows = append(page.Rows, row)
	}
	same, rest := shared(facts)
	if len(same) > 0 {
		page.Shared = "The same for all " + itoa(len(facts)) + " verdicts: " + strings.Join(same, ", ") + "."
	}
	for i, at := range with {
		page.Rows[at].Meta = texts(rest[i])
	}
	page.Tree = treeLead(found, page.Checked)
	for _, v := range b.View.Model.Verdicts {
		if !latest[v.ID] {
			page.Earlier = append(page.Earlier, s.entry(b, v.Meta, text(spoken(v.Source))))
		}
	}
	c := content{head: Head{Lead: []Value{text(classLead(b.View))}}, body: page}
	if len(page.Rows) > 0 {
		c.outline = []NavEntry{part("Summary", "summary"), part("Proof", "proof")}
	}
	if len(page.Earlier) > 0 {
		c.outline = append(c.outline, part("Earlier verdicts", "earlier-verdicts"))
	}
	return c
}

// treeLead says what the tree checks of the items found: that none ran, or
// how many items have each result, in the order the results first occur.
func treeLead(found []string, checked bool) string {
	switch {
	case len(found) == 0:
		return ""
	case !checked:
		return "No tree check ran for " + plural(len(found), "the work item", "any of the "+itoa(len(found))+" work items") + "."
	}
	counts := map[string]int{}
	var order []string
	for _, f := range found {
		if counts[f] == 0 {
			order = append(order, f)
		}
		counts[f]++
	}
	parts := make([]string, len(order))
	for i, f := range order {
		parts[i] = itoa(counts[f]) + " " + f
	}
	return "Tree check: " + joinAnd(parts) + "."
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
	var parts []MeterPart
	var leads []string
	var outline []NavEntry
	for _, each := range deliveryWords {
		g := DeliveryGroup{ID: anchor("delivery", each.word.Text), Word: each.word}
		documents := false
		for _, item := range b.View.Items {
			if deliveryWord(item) != each.word {
				continue
			}
			p := item.Progress
			row := DeliveryRow{Item: b.link(item.Work)}
			for _, c := range p.CommitMessages {
				row.Commits = append(row.Commits, b.link(c.ID))
			}
			if p.PullRequest != nil {
				row.PullRequest = []Value{b.link(p.PullRequest.ID)}
			}
			for _, c := range p.Comments {
				row.Comments = append(row.Comments, b.link(c.ID))
			}
			documents = documents || len(row.Commits)+len(row.PullRequest)+len(row.Comments) > 0
			g.Rows = append(g.Rows, row)
		}
		n := len(g.Rows)
		if n == 0 {
			continue
		}
		g.Count, g.Unit = n, plural(n, "work item", "work items")
		if !documents {
			for _, row := range g.Rows {
				g.Titles = append(g.Titles, row.Item)
			}
			g.Rows = nil
		}
		parts = append(parts, MeterPart{Word: each.word, Count: n, Note: each.meaning})
		leads = append(leads, itoa(n)+" "+each.word.Text)
		outline = append(outline, part(capital(each.word.Text), g.ID))
		page.Groups = append(page.Groups, g)
	}
	page.Summary = NewMeter("Work items by delivery", parts)
	lead := "The change has no current work item."
	if len(leads) > 0 {
		lead = count(len(b.View.Items), "work item", "work items") + ": " + joinAnd(leads) + "."
		outline = append([]NavEntry{part("Summary", "summary")}, outline...)
	}
	return content{head: Head{Lead: []Value{text(lead)}}, body: page, outline: outline}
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
