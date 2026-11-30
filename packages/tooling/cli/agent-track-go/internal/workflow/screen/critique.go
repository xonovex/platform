package screen

import (
	"cmp"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/trace"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/markdown"
)

// CritiqueFile is the page of a critique: its findings by severity and by
// disposition, and each finding below its severity. A finding that the text
// of the critique holds as a numbered entry links to that entry, and the
// entry links back to the row of the finding.
type CritiqueFile struct {
	Record
	Summary  Summary
	Findings Listing
}

// dispositionGroups are the dispositions of a finding in the order of the
// groups of a list, each with the title of its group and its place on the
// neutral scale: the further from applied, the higher. The first is a
// finding without a disposition, which waits for one.
var dispositionGroups = []struct {
	kind  workflow.DispositionKind
	title string
	level int
}{
	{"", "No disposition", 0},
	{workflow.DispositionNotApplied, "Not applied", levelHigh},
	{workflow.DispositionPartlyApplied, "Partly applied", levelMedium},
	{workflow.DispositionSentToSettlingQuestions, "Sent to settling questions", levelMedium},
	{workflow.DispositionApplied, "Applied", levelLow},
}

// disposition is the disposition of a finding now: that of the newest run
// that gave it one, and empty for a finding that no run gave one.
func disposition(f trace.Finding) workflow.DispositionKind {
	if f.Open() {
		return ""
	}
	return f.Records[len(f.Records)-1].Disposition.Disposition
}

// dispositionID is the id of the group of a disposition on a page.
func dispositionID(kind workflow.DispositionKind) string {
	if kind == "" {
		return "disposition-none"
	}
	return "disposition-" + string(kind)
}

// dispositionWord is the word of the disposition of a finding now.
func dispositionWord(kind workflow.DispositionKind) string {
	if kind == "" {
		return "no disposition"
	}
	return spoken(kind)
}

// The facets of a finding: its disposition in the order of the groups of a
// list, and its severity, the highest first.
var (
	findingDispositions = facet{label: "Disposition", order: dispositionOrder()}
	findingSeverities   = facet{label: "Severity", order: []string{string(workflow.SeverityHigh), string(workflow.SeverityMedium), string(workflow.SeverityLow)}}
)

func dispositionOrder() []string {
	order := make([]string, len(dispositionGroups))
	for i, g := range dispositionGroups {
		order[i] = dispositionWord(g.kind)
	}
	return order
}

// findingTraits are the traits of a finding: its disposition now and its
// severity.
func findingTraits(f trace.Finding) []Trait {
	return []Trait{trait(findingDispositions.label, dispositionWord(disposition(f))), trait(findingSeverities.label, string(f.Finding.Severity))}
}

// findingFilter is the filter of the findings of the lists.
func findingFilter(lists ...List) *Filter {
	return newFilter("finding", "findings", []facet{findingDispositions, findingSeverities}, traits(lists...))
}

// findingMeters are the meters of findings by severity and by disposition.
// A disposition of the legend links to its group when grouped is true. The
// disposition that sends a finding to a question shows only when a finding
// has it.
func findingMeters(findings []trace.Finding, grouped bool) []TitledMeter {
	severities := map[workflow.Severity]int{}
	kinds := map[workflow.DispositionKind]int{}
	for _, f := range findings {
		severities[f.Finding.Severity]++
		kinds[disposition(f)]++
	}
	var bySeverity, byDisposition []MeterPart
	for _, sv := range []workflow.Severity{workflow.SeverityHigh, workflow.SeverityMedium, workflow.SeverityLow} {
		bySeverity = append(bySeverity, MeterPart{Word: text(string(sv)), Count: severities[sv], Level: severityLevel(sv)})
	}
	for _, g := range dispositionGroups {
		n := kinds[g.kind]
		if n == 0 && g.kind == workflow.DispositionSentToSettlingQuestions {
			continue
		}
		p := MeterPart{Word: text(dispositionWord(g.kind)), Count: n, Level: g.level}
		if g.kind == "" {
			p.Word.Tone = Attention
		}
		if grouped {
			p.URL = target(n, dispositionID(g.kind))
		}
		byDisposition = append(byDisposition, p)
	}
	return []TitledMeter{
		{Title: count(len(findings), "finding", "findings") + " by severity", Meter: NewMeter("Findings by severity", bySeverity)},
		{Title: "Dispositions", Meter: NewMeter("Findings by disposition", byDisposition)},
	}
}

// severityCell is the cell of a severity: its word with its level.
func severityCell(s workflow.Severity) ListCell {
	return ListCell{Values: one(text(string(s))), Level: severityLevel(s)}
}

func (s site) critiqueSection(b *bundle) content {
	critiques := b.View.Model.Critiques
	if len(critiques) == 0 {
		return content{body: CritiqueSection{Empty: &Empty{Title: "No critique", Text: one(text("A critique is an independent review of the plan with its findings. The bundle has none yet."))}}}
	}
	findings := b.View.Trace.Findings
	type tally struct{ findings, high, left int }
	tallies := map[workflow.ConceptID]*tally{}
	metas := make([]workflow.Meta, len(critiques))
	for i, c := range critiques {
		tallies[c.ID] = &tally{}
		metas[i] = c.Meta
	}
	open, top := 0, 0
	for _, f := range findings {
		t := tallies[f.Critique]
		t.findings++
		top = max(top, t.findings)
		if f.Finding.Severity == workflow.SeverityHigh {
			t.high++
		}
		if disposition(f) != workflow.DispositionApplied {
			t.left++
		}
		if f.Open() {
			open++
		}
	}
	origin := sayOnce("critique", metas, false)
	var files []ListRow
	for i, c := range critiques {
		t := tallies[c.ID]
		files = append(files, ListRow{Cells: []ListCell{{Values: append(one(b.link(c.ID)), origin.Differs[i]...)}, measure(t.findings, top, "findings", ""), number(t.high), number(t.left), {Values: one(s.changed(b, c.Meta))}}})
	}
	page := CritiqueSection{
		Summary: Summary{Meters: findingMeters(findings, true), Note: one(text(origin.Sentence))},
		Critiques: Listing{
			Section: Section{ID: "critiques", Title: "Critiques", Count: itoa(len(files))},
			List:    List{Caption: "The critiques and their findings", Columns: []Column{{"Critique", Title}, {"Findings", Measure}, {"High", Number}, {"Not applied in full", Number}, {"Changed", Age}}, Groups: ungrouped(files)},
		},
	}
	switch {
	case len(findings) == 0:
	case open == 0:
		page.Summary.Note = append(one(text("Each finding has a disposition. ")), page.Summary.Note...)
	default:
		page.Summary.Note = append(one(text(count(open, "finding has", "findings have")+" no disposition. ")), page.Summary.Note...)
	}
	parts := []NavEntry{page.Critiques.Section.entry()}
	if len(findings) == 0 {
		return content{body: page, outline: parts}
	}
	// The most severe finding of a group comes first; the order of the
	// critiques and of their findings orders the rest.
	sorted := slices.Clone(findings)
	slices.SortStableFunc(sorted, func(x, y trace.Finding) int {
		return cmp.Compare(severityLevel(y.Finding.Severity), severityLevel(x.Finding.Severity))
	})
	columns := []Column{{"Finding", Title}, {"Severity", Note}, {"Critique", Plain}}
	left := List{Caption: "The findings that were not applied in full, by disposition, the most severe first", Columns: columns}
	for _, g := range dispositionGroups {
		var rows []ListRow
		for _, f := range sorted {
			if disposition(f) == g.kind {
				rows = append(rows, ListRow{Traits: findingTraits(f), Cells: []ListCell{{Values: one(link(f.Finding.Title, b.documentURL(f.Critique)+"#"+anchor("finding", f.Finding.ID)))}, severityCell(f.Finding.Severity), {Values: one(text(b.link(f.Critique).Text))}}})
			}
		}
		switch {
		case len(rows) == 0:
		case g.kind == workflow.DispositionApplied:
			page.Applied = Folded{
				Fold: Fold{ID: dispositionID(g.kind), Title: g.title, Count: count(len(rows), "finding", "findings")},
				List: List{Caption: "The applied findings, the most severe first", Columns: columns, Groups: ungrouped(rows), Headless: true},
			}
		default:
			left.Groups = append(left.Groups, ListGroup{ID: dispositionID(g.kind), Title: one(text(g.title)), Count: count(len(rows), "finding", "findings"), Rows: rows})
		}
	}
	page.Findings = Listing{
		Section: Section{ID: "findings-of-critiques", Title: "Findings", Count: itoa(len(findings)), Note: one(text("By disposition, the most severe first. The page of a critique shows the confidence and the section of each finding."))},
		Filter:  findingFilter(left, page.Applied.List),
		List:    left,
	}
	return content{body: page, outline: append(parts, page.Findings.Section.entry())}
}

func (s site) critiqueFile(b *bundle, d document, c workflow.Critique) content {
	page := CritiqueFile{Record: s.record(b, d, nil,
		Fact{Label: "Reviews", Values: []Value{b.link(c.Plan)}},
		Fact{Label: "Lenses", Values: texts(c.Lenses)},
		Fact{Label: "Blind first pass", Values: []Value{yesNo(c.Blind)}},
	)}
	var findings []trace.Finding
	for _, f := range b.View.Trace.Findings {
		if f.Critique == c.ID {
			findings = append(findings, f)
		}
	}
	var parts []NavEntry
	if len(findings) > 0 {
		run, shared := sharedRun(findings)
		page.Summary.Meters = findingMeters(findings, false)
		if shared {
			page.Summary.Note = []Value{text("The run "), b.link(run), text(" gave each disposition.")}
		}
		// A disposition without its run is one short word.
		disposition := Column{"Disposition", Wide}
		if shared {
			disposition.Kind = Note
		}
		entries := map[int]markdown.Entry{}
		for _, f := range findings {
			if n, numbered := findingNumber(f.Finding.ID); numbered {
				entries[n] = markdown.Entry{ID: anchor("finding-text", f.Finding.ID), Back: "#" + anchor("finding", f.Finding.ID), Text: f.Finding.ID + " in the list of findings"}
			}
		}
		r := resolver{site: s, at: b, dir: path.Dir(d.meta.Path), entries: entries}
		page.Body.Resolver = r
		inText := map[string]bool{}
		for _, e := range markdown.Entries(page.Body.Markdown, r) {
			inText[e.ID] = true
		}
		list := List{Caption: "The findings by severity", Columns: []Column{{"ID", Key}, {"Finding", Title}, {"Confidence", Note}, {"Section of the plan", Plain}, disposition}}
		parts = append(parts, part("Findings", findingsID))
		for _, sv := range []workflow.Severity{workflow.SeverityHigh, workflow.SeverityMedium, workflow.SeverityLow} {
			var rows []ListRow
			group := NavEntry{Text: string(sv), Level: 2, FoldID: "outline-findings-" + string(sv), Open: len(findings) <= scannable}
			for _, f := range findings {
				x := f.Finding
				if x.Severity != sv {
					continue
				}
				row, title := anchor("finding", x.ID), text(x.Title)
				at := "#" + row
				if inText[anchor("finding-text", x.ID)] {
					at = "#" + anchor("finding-text", x.ID)
					title = link(x.Title, at)
				}
				rows = append(rows, ListRow{ID: row, Traits: findingTraits(f), Cells: cells(one(code(x.ID)), one(title), one(text(string(x.Confidence))), one(text(x.Section)), findingDisposition(b, f, shared))})
				group.Folded = append(group.Folded, NavEntry{Text: x.Title, URL: at, Key: x.ID, Level: 3})
			}
			if len(rows) > 0 {
				list.Groups = append(list.Groups, ListGroup{Title: one(text(string(sv))), Level: severityLevel(sv), Count: count(len(rows), "finding", "findings"), Rows: rows})
				group.Count = itoa(len(rows))
				parts = append(parts, group)
			}
		}
		page.Findings = Listing{Section: Section{ID: findingsID, Title: "Findings", Count: itoa(len(findings))}, Filter: findingFilter(list), List: list}
	}
	return content{head: s.head(b, d), body: page, outline: outline(parts, page.Record)}
}

// findingsID is the id of the part of the page of a critique that lists its
// findings.
const findingsID = "findings-of-critique"

// scannable is the number of findings up to which the outline of a critique
// shows each finding at once; a critique with more shows the groups, and the
// findings of a group when the reader opens it.
const scannable = 9

// findingNumber is the number of the entry of a finding in the text of its
// critique: the ID of a finding is the letter f and that number.
func findingNumber(id string) (int, bool) {
	digits, found := strings.CutPrefix(id, "f")
	n, err := strconv.Atoi(digits)
	return n, found && err == nil && n > 0
}

// sharedRun is the run that gave every disposition of the findings, and
// false when a finding has none or two runs gave dispositions. The page says
// a shared run one time.
func sharedRun(findings []trace.Finding) (workflow.ConceptID, bool) {
	var run workflow.ConceptID
	for _, f := range findings {
		if f.Open() {
			return "", false
		}
		for _, r := range f.Records {
			if run != "" && r.Log != run {
				return "", false
			}
			run = r.Log
		}
	}
	return run, run != ""
}

// findingDisposition is the disposition cell of a finding: each disposition
// as its word, with its run unless the page says the run one time.
func findingDisposition(b *bundle, f trace.Finding, shared bool) []Value {
	if !shared {
		return dispositions(b, f.Records)
	}
	words := make([]string, len(f.Records))
	for i, r := range f.Records {
		words[i] = spoken(r.Disposition.Disposition)
	}
	return one(text(strings.Join(words, ", ")))
}
