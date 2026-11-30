package screen

import (
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// ResearchSection is the page of the research: the questions by state, the
// research files, every question below its file, and the corrections.
type ResearchSection struct {
	Empty       *Empty
	Summary     Summary
	Files       Listing
	Questions   Listing
	Corrections Folded
}

// DecisionsSection is the page of the decisions: the decisions by state, a
// card for each that needs the reader, the settled ones by the day of
// settling, and the deprecated ones. The filter of a long page finds a
// decision in all three.
type DecisionsSection struct {
	Empty      *Empty
	Summary    Summary
	Filter     *Filter
	Open       OpenDecisions
	Settled    Listing
	Deprecated Folded
}

// OpenDecisions are the decisions that need the reader.
type OpenDecisions struct {
	Section Section
	Cards   []OpenDecision
}

// OpenDecision is a decision that is not settled: its question, and who
// owns it, what waits on it and its last change as facts, with the traits
// that a filter matches.
type OpenDecision struct {
	Title  Value
	State  Value
	Text   string
	Facts  []Fact
	Traits []Trait
}

// CritiqueSection is the page of the critiques: the findings by severity and
// by disposition, the critiques, the findings that were not applied in full
// by disposition, and the applied ones.
type CritiqueSection struct {
	Empty     *Empty
	Summary   Summary
	Critiques Listing
	Findings  Listing
	Applied   Folded
}

// ValidationSection is the proof of each current work item: the items by
// the word of their proof, what a tree check is, what the tree checks found,
// the link that checks every item, one row for each item, what all verdicts
// share, and the verdicts that are not the latest of a current item. Checked
// is whether a tree check ran for any item; the rows show their tree checks
// only then. The filter of a long list finds an item in the rows.
type ValidationSection struct {
	Summary Meter
	About   string
	Tree    string
	Action  Value
	Checked bool
	Filter  *Filter
	Rows    []ProofRow
	Shared  string
	Earlier []Entry
}

// ProofRow is the proof of one work item: the word, the item, the note of
// an accepted failure, the result of each criterion as a pip, how many of
// them pass with the words that complete the count, its latest verdict with
// its age and the facts that not every verdict shares, and its last tree
// check, with the traits that a filter matches.
type ProofRow struct {
	Traits  []Trait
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

// LogSection is the page of the log: the last run, the runs by day and by
// skill, the time zone of the times of day, said one time, and the runs of
// each day, the newest day open. The filter of a long log finds a run in
// every day.
type LogSection struct {
	Empty   *Empty
	Summary Summary
	Filter  *Filter
	Zone    string
	Days    []Folded
}

// DiagramsSection is the page of the diagram files and the extension
// documents.
type DiagramsSection struct {
	Empty      *Empty
	Diagrams   DiagramList
	Extensions Listing
}

// DiagramList is the part of the page with the diagram files.
type DiagramList struct {
	Section Section
	Files   []Diagram
}

// Diagram is one file of the diagrams directory: an image, or the hint that
// stands in its place for a file that Git LFS has not fetched and for a file
// that is not an image. Only a file that is in the bundle has a download.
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
	c.head.Title = sec.label
	return c
}

// entry is a document in a list: its link and main values, and the meta
// line of its origin and last change.
func (s site) entry(b *bundle, meta workflow.Meta, main ...Value) Entry {
	changed := s.changed(b, meta)
	changed.Text = "changed"
	return Entry{Main: append([]Value{b.link(meta.ID)}, main...), Meta: []Value{text("written by " + origin(provenance.Of(meta).Written)), changed}}
}

func (s site) validationSection(b *bundle) content {
	back := b.sectionURL(validationSection)
	page := ValidationSection{About: treeCheck, Action: link("Check every work item now", route.CheckURL(b.Name, "", back))}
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
	var checks []string
	var found [][]Trait
	for i, item := range b.View.Items {
		row := ProofRow{Proof: proofClass(item.Class), Item: b.link(item.Work), Check: s.check(b, item, back)}
		row.Traits = []Trait{trait(proofFacet, row.Proof.Text)}
		found = append(found, row.Traits)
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
		checks = append(checks, row.Check.State.Text)
		page.Rows = append(page.Rows, row)
	}
	same, rest := shared(facts)
	if len(same) > 0 {
		page.Shared = "The same for all " + itoa(len(facts)) + " verdicts: " + strings.Join(same, ", ") + "."
	}
	for i, at := range with {
		page.Rows[at].Meta = texts(rest[i])
	}
	page.Tree = treeLead(checks, page.Checked)
	page.Filter = newFilter("work item", "work items", []facet{proofs()}, found)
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

// proofFacet is the label of the facet of the proof of a work item.
const proofFacet = "Proof"

// proofs is the facet of the proof of a work item, in the order of the
// legend.
func proofs() facet {
	f := facet{label: proofFacet}
	for _, each := range proofWords {
		f.order = append(f.order, each.word.Text)
	}
	return f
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

func (s site) diagramsSection(b *bundle) content {
	var page DiagramsSection
	for _, d := range b.View.Diagrams {
		file := Diagram{Name: d.Name, URL: route.FileURL(b.Name, d.Name), Image: b.image(d).Kind == markdown.Shown, Pointer: d.Pointer}
		switch {
		case d.Pointer:
			file.Hint = markdown.PointerHint
		case !file.Image:
			file.Hint = "not an image; download the file to read it"
		}
		page.Diagrams.Files = append(page.Diagrams.Files, file)
	}
	var rows []ListRow
	for _, e := range b.View.Extensions {
		rows = append(rows, ListRow{Cells: cells(one(b.link(e.ID)), one(code(e.Path)))})
	}
	if len(page.Diagrams.Files)+len(rows) == 0 {
		return content{body: DiagramsSection{Empty: &Empty{Title: "No diagram and no extension document", Text: []Value{text("A diagram is a file in the directory "), code("diagrams/"), text(" of the bundle. An extension document is a document of a type that the workflow does not define.")}}}}
	}
	var parts []NavEntry
	if n := len(page.Diagrams.Files); n > 0 {
		page.Diagrams.Section = Section{ID: "diagram-files", Title: "Diagram files", Count: itoa(n)}
		parts = append(parts, page.Diagrams.Section.entry())
	}
	if len(rows) > 0 {
		page.Extensions = Listing{
			Section: Section{ID: "extensions", Title: "Extension documents", Count: itoa(len(rows))},
			List:    List{Caption: "The extension documents and their files", Columns: []Column{{"Document", Title}, {"File", Plain}}, Groups: ungrouped(rows)},
		}
		parts = append(parts, page.Extensions.Section.entry())
	}
	return content{body: page, outline: parts}
}
