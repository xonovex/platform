package screen

import (
	"path"
	"strconv"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// Frame is what every page shows around its head and body: the title of the
// browser tab, the name of the change or family in the header, the
// breadcrumb, the pages of the change, the parts of this page, the banners
// and the instant of the read. Wide gives the main column the whole width, so
// the pages of the change stay a disclosure at every width.
type Frame struct {
	Title     string
	Site      string
	Home      string
	Crumbs    []Value
	Nav       []NavEntry
	Outline   []NavEntry
	OutOfDate *OutOfDate
	Running   bool
	Read      Value
	Wide      bool
}

// NavEntry is one entry of the side navigation: a page of the change with the
// count of what it lists and a note when something on it needs the reader,
// or a part of this page at its level. Current marks the page shown, and
// Within the section of the document shown.
type NavEntry struct {
	Text    string
	URL     string
	Count   string
	Note    string
	Current bool
	Within  bool
	Level   int
}

// OutOfDate is the banner of a bundle whose latest read failed: since when,
// how many findings the latest read has, and the page of the findings.
type OutOfDate struct {
	Since    Value
	Findings string
	URL      string
}

// place is where a page sits in its bundle: the section that lists it and
// the document it shows, both nil for the overview and the flow page, and
// whether it is the flow page.
type place struct {
	section  *section
	document *document
	flow     bool
}

// within puts the content of a page of the bundle in its frame.
func (s site) within(b *bundle, at place, c content) Page {
	f := Frame{Site: b.title(), Home: b.overviewURL(), Read: instant(s.snapshot.At, s.snapshot.At), Running: b.RunInProgress(), Outline: c.outline, Wide: at.flow}
	f.Title = c.head.Title
	if c.head.Title != f.Site {
		f.Title += ": " + f.Site
	}
	f.Crumbs = s.crumbs(b, at, c.head.Title)
	f.Nav = b.navigation(at)
	if b.State() == snapshot.OutOfDate {
		f.OutOfDate = &OutOfDate{Since: instant(b.OutOfDateSince, s.snapshot.At), Findings: count(len(b.Findings), "finding", "findings"), URL: b.sectionURL(findingsSection)}
	}
	return Page{Frame: f, Head: c.head, Body: c.body}
}

// crumbs leads from the family, when there is one, and the overview down to
// the page itself, each step named by its title. In a family the change
// title stands for the overview of the change.
func (s site) crumbs(b *bundle, at place, title string) []Value {
	var out []Value
	overview := "Overview"
	if s.snapshot.Family != nil {
		out = append(out, link(s.familyTitle(), "/"))
		overview = b.title()
	}
	if at.flow {
		return append(out, link(overview, b.overviewURL()), text(title))
	}
	if at.section == nil && at.document == nil {
		return append(out, text(overview))
	}
	if b.View != nil {
		out = append(out, link(overview, b.overviewURL()))
	}
	if at.document == nil {
		return append(out, text(at.section.label))
	}
	if at.section != nil {
		out = append(out, link(at.section.label, b.sectionURL(at.section)))
	}
	if w, isWork := at.document.typed.(workflow.WorkItem); isWork && w.Parent != "" {
		out = append(out, b.link(w.Parent))
	}
	return append(out, text(title))
}

// familyTitle is the name of the family: the title of its roadmap, or the
// name of its directory while no read of the roadmap is valid.
func (s site) familyTitle() string {
	if r := s.snapshot.Family.Roadmap; r != nil {
		return r.Header.Title
	}
	return path.Base(s.snapshot.Path)
}

// navigation lists the pages of a bundle: its overview, its flow with the
// count of its current documents, its sections, and its plan and close-out
// where it has them, each section with the count of what it lists and a note
// of what needs the reader; only the findings while no read has been valid.
func (b *bundle) navigation(at place) []NavEntry {
	findings := NavEntry{Text: findingsSection.label, URL: b.sectionURL(findingsSection), Count: strconv.Itoa(len(b.Findings)), Current: at.section == findingsSection}
	if b.View == nil {
		return []NavEntry{findings}
	}
	v := b.View
	open := map[snapshot.Need]int{}
	for _, a := range v.Attention {
		open[a.Need]++
	}
	note := func(n int, word string) string {
		if n == 0 {
			return ""
		}
		return strconv.Itoa(n) + " " + word
	}
	m := v.Model
	notes := map[*section]string{
		researchSection:  note(open[snapshot.QuestionOpen]+open[snapshot.PageCorrectionOpen]+open[snapshot.ResearchCorrectionOpen], "open"),
		decisionsSection: note(open[snapshot.DecisionOpen], "open"),
		critiquesSection: note(open[snapshot.FindingOpen], "open"),
		workSection:      note(v.Counts.States[snapshot.ItemFailing], "failing"),
	}
	counts := map[*section]int{
		researchSection:   len(m.Research),
		decisionsSection:  len(m.Decisions),
		critiquesSection:  len(m.Critiques),
		workSection:       len(v.Items),
		validationSection: len(m.Verdicts),
		deliverySection:   len(m.CommitMessages) + len(m.PullRequests) + len(m.InlineComments),
		logSection:        len(v.Activity),
		diagramsSection:   len(v.Diagrams) + len(v.Extensions),
	}
	current := 0
	for _, d := range v.Flow.Documents {
		if !d.Old {
			current++
		}
	}
	out := []NavEntry{
		{Text: "Overview", URL: b.overviewURL(), Current: at.section == nil && at.document == nil && !at.flow},
		{Text: "Flow", URL: b.flowURL(route.FlowView{}, ""), Count: strconv.Itoa(current), Current: at.flow},
	}
	single := func(label string, id workflow.ConceptID, n string) {
		out = append(out, NavEntry{Text: label, URL: b.documentURL(id), Note: n, Current: at.document != nil && at.document.meta.ID == id})
	}
	for _, sec := range sections[:len(sections)-1] {
		switch {
		case sec == critiquesSection && m.Plan != nil:
			single("Plan", m.Plan.ID, note(open[snapshot.NoteOpen], "open"))
		case sec == logSection && m.CloseOut != nil:
			single("Close-out", m.CloseOut.ID, "")
		}
		out = append(out, NavEntry{Text: sec.label, URL: b.sectionURL(sec), Count: strconv.Itoa(counts[sec]), Note: notes[sec], Current: at.section == sec && at.document == nil, Within: at.section == sec && at.document != nil})
	}
	if len(b.Findings) > 0 || at.section == findingsSection {
		out = append(out, findings)
	}
	return out
}
