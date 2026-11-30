package screen

import (
	"path"
	"strconv"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// Frame is what every page shows around its head and body: the title of the
// browser tab, the name of the change or family in the header, the
// breadcrumb, the pages of the change, the parts of this page, the place of
// a document among the records of its list, the banners and the instant of
// the read. Nav holds the views of the whole change, and Phases the eight
// phases in the order of the workflow with Progress, the words that count
// the phases that are done; both are empty while no read of the change has
// been valid. Wide gives the main column the whole width, so the navigation
// stays behind its button at every width. Reading holds the main column of
// a document page to the measure of a text, so its text, its lists and its
// tables end at one edge.
type Frame struct {
	Title     string
	Site      string
	Home      string
	Crumbs    []Value
	Nav       []NavEntry
	Phases    []NavEntry
	Progress  string
	Outline   []NavEntry
	Sequence  *Sequence
	OutOfDate *OutOfDate
	Running   bool
	Read      Value
	Wide      bool
	Reading   bool
}

// NavEntry is one entry of the side navigation: a page of the change with the
// count of what it lists, or a part of this page at its level. An entry of a
// phase has the mark and the word of the status of the phase, a note when
// something on its page needs the reader, and no URL while the change has no
// page for the phase. Current marks the page shown, and Within the section
// of the document shown. An entry of the outline with Folded entries is a
// group of records of the page: it shows them, each with the Key of its
// record, in a disclosure with the id FoldID, which Open shows at once.
type NavEntry struct {
	Text    string
	URL     string
	Count   string
	Note    Value
	Mark    Mark
	Status  string
	Current bool
	Within  bool
	Level   int
	Key     string
	Folded  []NavEntry
	FoldID  string
	Open    bool
}

// OutOfDate is the banner of a bundle whose latest read failed: since when,
// how many findings the latest read has, and the page of the findings.
type OutOfDate struct {
	Since    Value
	Findings string
	URL      string
}

// place is where a page sits in its bundle: the section that lists it and
// the document it shows, both nil for the overview and the flow page,
// whether it is the flow page, and whether it is the page that answers a
// path with no page, which has no place in the navigation.
type place struct {
	section  *section
	document *document
	flow     bool
	missing  bool
}

// within puts the content of a page of the bundle in its frame.
func (s site) within(b *bundle, at place, c content) Page {
	f := Frame{Site: b.title(), Home: b.overviewURL(), Read: instant(s.snapshot.At, s.snapshot.At), Running: b.RunInProgress(), Outline: c.outline, Wide: at.flow, Reading: at.document != nil}
	f.Title = c.head.Title
	if c.head.Title != f.Site {
		f.Title += ": " + f.Site
	}
	f.Crumbs = s.crumbs(b, at)
	f.Nav, f.Phases = b.navigation(at)
	if b.View != nil {
		f.Progress = itoa(donePhases(b.View.Phases)) + " of " + itoa(len(b.View.Phases)) + " done"
	}
	if at.document != nil {
		f.Sequence = s.sequence(b, *at.document)
	}
	if b.State() == snapshot.OutOfDate {
		f.OutOfDate = &OutOfDate{Since: instant(b.OutOfDateSince, s.snapshot.At), Findings: count(len(b.Findings), "finding", "findings"), URL: b.sectionURL(findingsSection)}
	}
	return Page{Frame: f, Head: c.head, Body: c.body}
}

// crumbs leads from the family, when there is one, and the overview down to
// the page above this one, each step named by its title. The page itself is
// not a step, because its title follows the breadcrumb. In a family the
// change title stands for the overview of the change.
func (s site) crumbs(b *bundle, at place) []Value {
	var out []Value
	overview := "Overview"
	if s.snapshot.Family != nil {
		out = append(out, link(s.familyTitle(), "/"))
		overview = b.title()
	}
	if b.View == nil || at == (place{}) {
		return out
	}
	out = append(out, link(overview, b.overviewURL()))
	if at.document == nil {
		return out
	}
	if at.section != nil {
		out = append(out, link(at.section.label, b.sectionURL(at.section)))
	}
	if w, isWork := at.document.typed.(workflow.WorkItem); isWork && w.Parent != "" {
		out = append(out, b.link(w.Parent))
	}
	return out
}

// familyTitle is the name of the family: the title of its roadmap, or the
// name of its directory while no read of the roadmap is valid.
func (s site) familyTitle() string {
	if r := s.snapshot.Family.Roadmap; r != nil {
		return r.Header.Title
	}
	return path.Base(s.snapshot.Path)
}

// navigation lists the pages of a bundle in two groups. The views are the
// pages of the whole change: its overview, its flow with the count of its
// current documents, its log, its diagrams and, while the latest read has
// some, its findings. The phases are the eight phases in the order of the
// workflow, each with the mark and the word of its status, the count of what
// its page lists and a note of what needs the reader there. A phase whose
// page the change lacks, as a plan that is not written, keeps its entry
// without a URL, so the list has the same shape in every change. A bundle
// without a valid read has only the findings.
func (b *bundle) navigation(at place) (views, phases []NavEntry) {
	findings := NavEntry{Text: findingsSection.label, URL: b.sectionURL(findingsSection), Count: strconv.Itoa(len(b.Findings)), Current: at.section == findingsSection}
	if b.View == nil {
		return []NavEntry{findings}, nil
	}
	v := b.View
	open := map[snapshot.Need]int{}
	for _, a := range v.Attention {
		open[a.Need]++
	}
	note := func(n int, state string, tone Tone) Value {
		if n == 0 {
			return Value{}
		}
		return word(strconv.Itoa(n)+" "+state, tone)
	}
	notes := map[snapshot.PhaseName]Value{
		snapshot.Research:  note(open[snapshot.QuestionOpen]+open[snapshot.PageCorrectionOpen]+open[snapshot.ResearchCorrectionOpen], "open", Attention),
		snapshot.Decisions: note(open[snapshot.DecisionOpen], "open", Attention),
		snapshot.Plan:      note(open[snapshot.NoteOpen], "open", Attention),
		snapshot.Critique:  note(open[snapshot.FindingOpen], "open", Attention),
		snapshot.Work:      note(v.Counts.States[snapshot.ItemFailing], "failing", Risk),
	}
	counts := b.listed()
	current := 0
	for _, d := range v.Flow.Documents {
		if !d.Old {
			current++
		}
	}
	listed := func(sec *section) NavEntry {
		return NavEntry{Text: sec.label, URL: b.sectionURL(sec), Count: strconv.Itoa(counts[sec]), Current: at.section == sec && at.document == nil, Within: at.section == sec && at.document != nil}
	}
	views = []NavEntry{
		{Text: "Overview", URL: b.overviewURL(), Current: at == place{}},
		{Text: "Flow", URL: b.flowURL(route.FlowView{}, ""), Count: strconv.Itoa(current), Current: at.flow},
		listed(logSection),
		listed(diagramsSection),
	}
	if len(b.Findings) > 0 || at.section == findingsSection {
		views = append(views, findings)
	}
	m := v.Model
	single := map[snapshot.PhaseName]workflow.ConceptID{}
	if m.Plan != nil {
		single[snapshot.Plan] = m.Plan.ID
	}
	if m.CloseOut != nil {
		single[snapshot.CloseOut] = m.CloseOut.ID
	}
	for _, p := range v.Phases {
		e := NavEntry{Text: phaseLabels[p.Name]}
		if sec, isSection := phaseSections[p.Name]; isSection {
			e = listed(sec)
		} else if id, written := single[p.Name]; written {
			e.URL, e.Current = b.documentURL(id), at.document != nil && at.document.meta.ID == id
		}
		e.Mark, e.Status, e.Note = phaseMark(p.Status), phaseStatus(p.Status).Text, notes[p.Name]
		phases = append(phases, e)
	}
	return views, phases
}

// listed is the number of documents that the page of each section lists.
func (b *bundle) listed() map[*section]int {
	v := b.View
	m := v.Model
	return map[*section]int{
		researchSection:   len(m.Research),
		decisionsSection:  len(m.Decisions),
		critiquesSection:  len(m.Critiques),
		workSection:       len(v.Items),
		validationSection: len(m.Verdicts),
		deliverySection:   len(m.CommitMessages) + len(m.PullRequests) + len(m.InlineComments),
		logSection:        len(v.Activity),
		diagramsSection:   len(v.Diagrams) + len(v.Extensions),
	}
}
