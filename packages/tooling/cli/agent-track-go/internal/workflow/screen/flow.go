package screen

import (
	"slices"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/provenance"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen/graph"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// Flow is the flow page of a bundle: one view of its documents as boxes in
// the columns of their phases with the links between them, the focus panel
// of a focus view, the notices, the controls that change the view, the
// legend, what the view hides, and the list that says what the drawing shows
// in words, with the size of the drawing. Changes says how the view differs
// from the default view, or names what the controls change when it does not
// differ; Reset leads back to the default view and is nil for it.
type Flow struct {
	Focus    *FlowFocus
	Notices  []Notice
	Controls []ControlRow
	Changes  string
	Reset    *Value
	Graph    FlowGraph
	Legend   FlowLegend
	Hidden   []Value
	List     []FlowColumnList
	Size     string
}

// ControlRow is one row of the controls: its label and its options. The
// options of a Choice exclude each other; the options of every other row
// switch on and off one by one. Note says what an option of the row gives.
type ControlRow struct {
	Label   string
	Options []Control
	Choice  bool
	Note    string
}

// Control is one link that changes the view. Name is the accessible name,
// which says what the link does; Current marks the option in force. Family
// is the link family whose line style the option shows.
type Control struct {
	Text    string
	Name    string
	Href    string
	Current bool
	Family  route.LinkFamily
}

// FlowFocus is the panel of a focus view: the focused document, its page,
// how many documents its path holds on each side and how many the view hides
// or dims, the sides of the path that hold a document, the rows of the
// options of the path (around, steps and rest) and the link that clears the
// focus.
type FlowFocus struct {
	Box     FlowBox
	Page    Value
	Counts  string
	Sides   []FlowSide
	Options []ControlRow
	Clear   Value
}

// FlowSide is one side of the path of a focus: its title and the boxes of
// its documents, in the order of the phases.
type FlowSide struct {
	Title string
	Boxes []FlowBox
}

// FlowGraph is the drawing of a view: its caption, the height of the heads
// of the columns, the radius of the unfold mark of a group box, and its
// sheets from the one for the least width. A view without a box has no
// sheet.
type FlowGraph struct {
	Caption    string
	Head       int
	MarkRadius int
	Sheets     []FlowSheet
}

// FlowSheet is the drawing in one layout: the widths of flowWidths that it
// serves, whether it is no wider than the least of them, the size of its
// text, its size without the heads of the columns, the bands of the columns,
// the clusters of the work packages, the boxes and the lines.
type FlowSheet struct {
	Widths   []int
	Fits     bool
	FontSize int
	Width    int
	Height   int
	Bands    []FlowBand
	Clusters []FlowCluster
	Boxes    []FlowBox
	Lines    []FlowLine
}

// FlowBand is one column of the drawing: the element ID of its head, its
// title, the lines of the title above the boxes, the number of documents it
// shows, which follows the last line, the link that folds or unfolds its
// groups and whether it unfolds, its place, the middle of the mark of the
// fold link and the area that takes a tap on it, and whether it takes the
// second fill.
type FlowBand struct {
	Column    snapshot.Column
	Anchor    string
	Title     string
	Lines     []graph.Line
	Count     int
	Fold      *Control
	Unfolds   bool
	X         int
	Width     int
	FoldAt    graph.Point
	Target    graph.Box
	Alternate bool
}

// FlowCluster is the frame of an unfolded work package around its work
// items, with the link that folds it again and the strip of the frame above
// the items that takes a tap on that link.
type FlowCluster struct {
	Title  string
	Fold   Control
	Box    graph.Box
	Target graph.Box
}

// BoxKind is what a box of the flow stands for.
type BoxKind string

// The kinds of boxes.
const (
	// DocumentBox is one document of the bundle.
	DocumentBox BoxKind = "document"
	// GroupBox is a folded group of documents of one column.
	GroupBox BoxKind = "group"
	// SeedBox is one follow-up seed of the close-out.
	SeedBox BoxKind = "seed"
	// MissingBox is a document that a link names and the bundle does not hold.
	MissingBox BoxKind = "missing"
)

// FlowBox is one box of the drawing. Key names it in the view, Anchor is its
// element ID, and Twin is the element ID of the same box in the sheet of the
// least width, which the links to the box name: empty in that sheet. Href leads to the page of the document, or to the view with the
// group unfolded, and FocusAt to the view focused on the document. Action is
// where the box leads in the drawing: the focus view of a document, the page
// of the focused document or of the close-out of a seed, or the view with the
// group unfolded. Stays says that Action leads to another view of the flow
// page, where the reader keeps the place. Name is the accessible name of that
// link. Label is the
// eyebrow that the drawing shows: none for a document whose kind the title of
// its column gives. State holds the words of a document, or the counts by
// word of a group, and Tone the most urgent tone of them. Old marks
// deprecated and corrected documents and the documents outside the bundle.
// A group box has the shares of its bar, the second edge behind it and the
// middle of its unfold mark.
type FlowBox struct {
	Key     string
	Anchor  string
	Twin    string
	Kind    BoxKind
	Eyebrow string
	Label   string
	Title   string
	Name    string
	Href    string
	FocusAt string
	Action  string
	Stays   bool
	State   []Value
	Tone    Tone
	Focus   FocusRole
	Old     bool
	Layout  graph.Box
	Shares  []FlowShare
	Stack   graph.Box
	Mark    graph.Point
}

// FlowShare is one part of the bar of a group box: the tone of one state
// word, the number of documents with that word and the place and size of
// the part, which is as wide as their share of the group.
type FlowShare struct {
	Tone   Tone
	Count  int
	X      int
	Y      int
	Width  int
	Height int
}

// FlowLine is one line of the drawing: the keys of its boxes and their
// element IDs in its sheet, the family of its links, their kinds and their
// number, the count that it shows, its title, whether it lies on the path of
// the focus or in its rest, and its route.
type FlowLine struct {
	From   string
	To     string
	FromAt string
	ToAt   string
	Family route.LinkFamily
	Kinds  []string
	Count  int
	Label  string
	Title  string
	OnPath bool
	Rest   bool
	Route  graph.Route
}

// FlowLegend is the key of the drawing: a sample of each line style and of
// each role of a box that the view holds, and the sentences that say how to
// read the drawing.
type FlowLegend struct {
	Lines []LegendLine
	Boxes []LegendBox
	Help  []string
}

// LegendLine is the line style of one family with the name of the family.
type LegendLine struct {
	Family route.LinkFamily
	Name   string
}

// LegendBox is one role of a box: its tone, whether it is the panel of old
// and outside documents, the focus or the dimmed rest, and what it means.
type LegendBox struct {
	Tone    Tone
	Old     bool
	Focus   FocusRole
	Meaning string
}

// FlowColumnList is the part of the list for one column.
type FlowColumnList struct {
	Title   string
	Entries []FlowEntry
}

// FlowEntry is one box in the list: the box, the links that leave it in the
// view and the words of the links inside its column that it counts.
type FlowEntry struct {
	Box     FlowBox
	LeadsTo []FlowLeads
	Inner   string
}

// FlowLeads is one line that leaves a box, in words: the key of its target
// box and the link to it, the kinds and the details of its links, their
// number, the words that sum them up, and whether the drawing counts the
// line on the box instead of drawing it.
type FlowLeads struct {
	To     string
	Target Value
	Kinds  []string
	Detail []string
	Count  int
	Words  string
	Inside bool
}

// flowWidths are the widths that a drawing aims to stay within, one sheet for
// each: the box of the drawing in a window of 1280px, of 1600px and of 1920px
// with a scroll bar. The boxes and the gaps shrink from their most to their
// least size until the layers fit the width. The styles of the page show the
// sheet of the widest of them that the box of the drawing holds, and the
// sheet of the least in a narrower box.
var flowWidths = []int{1212, 1520, 1840}

// The sizes of the drawing of the flow, in pixels.
const (
	flowBoxWidth    = 176
	flowMinBoxWidth = 96
	flowLayerGap    = 56
	flowMinLayerGap = 24
	flowNodeGap     = 16
	// flowHead is the room of the column titles: a title of two lines at
	// most from the inset of the band, with the fold link at its right.
	flowHead       = 44
	flowTitleLine  = 18
	flowTitleStep  = 15
	flowTitleInset = 10
	// flowTarget is the side of the square that takes a tap on the fold link
	// of a column: the least size of a target in WCAG 2.5.8. flowTargetInset
	// is its distance from the top and the right side of the band.
	flowTarget      = 24
	flowTargetInset = 4
	// flowStack is how far the second edge of a group box stands out above
	// the box and in from its sides, and flowMark the radius of its unfold
	// mark, which sits on the top edge that far in from the right corner.
	flowStack = 4
	flowMark  = 8
	// flowShareGap parts two shares of the bar of a group, and
	// flowShareMin is the least width of a share, so one document of many
	// still shows.
	flowShareGap = 2
	flowShareMin = 3
)

// columnTitles are the titles of the columns.
var columnTitles = map[snapshot.Column]string{
	snapshot.ResearchColumn:       "Research",
	snapshot.DecisionsColumn:      "Decisions",
	snapshot.PlanColumn:           "Plan",
	snapshot.CritiquesColumn:      "Critiques",
	snapshot.WorkColumn:           "Work",
	snapshot.ImplementationColumn: "Implementation notes",
	snapshot.VerdictsColumn:       "Verdicts",
	snapshot.DeliveriesColumn:     "Deliveries",
	snapshot.CloseOutColumn:       "Close-out",
	snapshot.SeedsColumn:          "Follow-up seeds",
}

// familyNames name the families in the controls, the legend and the list.
var familyNames = map[route.LinkFamily]struct{ name, style, meaning string }{
	route.FeedLinks:     {"Feeds", "Solid line", "cites, corrects, answers, reviews, closes out, seeds"},
	route.ApplyLinks:    {"Applies", "Dashed line", "applies, waits on, accepts, used in code, explains"},
	route.ChainLinks:    {"Work chain", "Thin line", "implements, validates, delivers, cites the verdict"},
	route.OrderLinks:    {"Order and replacement", "Dotted line", "depends on, supersedes"},
	route.RevisionLinks: {"Revisions", "Dash and dot line", "revises"},
}

// groupNouns name the documents of a group box of each column.
var groupNouns = map[snapshot.Column][2]string{
	snapshot.ResearchColumn:  {"research file", "research files"},
	snapshot.DecisionsColumn: {"decision", "decisions"},
	snapshot.CritiquesColumn: {"critique", "critiques"},
	snapshot.WorkColumn:      {"work item", "work items"},
}

// toneRank orders the tones from the most urgent.
var toneRank = map[Tone]int{Risk: 0, Attention: 1, Neutral: 2, Positive: 3}

// flowPage builds the flow page of a bundle for a view. found is false for a
// view that names a phase or a group of a column the flow does not have.
func (s site) flowPage(b *bundle, view route.FlowView) (content, bool) {
	sel, found := selectView(b, view)
	if !found {
		return content{}, false
	}
	f := flowBuilder{b: b, sel: &sel}
	page := Flow{Notices: f.notices(), Controls: f.controls()}
	page.Changes, page.Reset = f.changes()
	f.boxes = make([]FlowBox, len(sel.boxes))
	for i := range sel.boxes {
		f.boxes[i] = f.box(i)
	}
	page.Graph = f.graph()
	page.Legend = f.legend()
	page.Hidden = f.hidden()
	page.List = f.list()
	page.Size = count(len(f.boxes), "box", "boxes") + ", " + count(len(sel.drawnLines()), "line", "lines")
	if sel.view.Focus != "" {
		page.Focus = f.focus()
	}
	h := Head{Title: "Flow", Lead: []Value{text(f.lead())}}
	return content{head: h, body: page}, true
}

// flowURL is the URL of a view of the flow, with the fragment of a box when
// key names one.
func (b *bundle) flowURL(view route.FlowView, key string) string {
	u := route.Page{Kind: route.Flow, Bundle: b.Name, View: view}.URL()
	if key == "" {
		return u
	}
	return u + "#" + route.FlowAnchor(key)
}

// flowLink is the link that shows a document in the flow, focused on it.
func (b *bundle) flowLink(id workflow.ConceptID) Value {
	return link("Show in the flow", b.flowURL(route.FlowView{Focus: id}, string(id)))
}

// controlsAnchor is the element ID of the controls, where a control link that
// changes no single box leads back to.
const controlsAnchor = "flow-controls"

// controlURL is the URL of a view that a control of the controls leads to.
func (b *bundle) controlURL(view route.FlowView) string {
	return route.Page{Kind: route.Flow, Bundle: b.Name, View: view}.URL() + "#" + controlsAnchor
}

// flowBuilder builds the parts of the flow page from one selection.
type flowBuilder struct {
	b     *bundle
	sel   *selection
	boxes []FlowBox
}

// item is the item with the key.
func (f flowBuilder) item(key string) flowItem { return f.sel.items[f.sel.byKey[key]] }

// lead is the lead sentence of the page: what the view shows and how it
// folds, or the path of the focus.
func (f flowBuilder) lead() string {
	s := f.sel
	docs, seeds := 0, 0
	for _, b := range s.boxes {
		for _, key := range b.items {
			if f.item(key).seed > 0 {
				seeds++
			} else {
				docs++
			}
		}
	}
	if s.view.Focus != "" {
		return count(len(s.path), "document", "documents") + " on the path of " + f.title(string(s.view.Focus)) + "."
	}
	noun := "current document"
	if s.view.Old {
		noun = "document"
	}
	out := count(docs, noun, noun+"s")
	if seeds > 0 {
		out += " and " + count(seeds, "follow-up seed", "follow-up seeds")
	}
	out += " in " + count(len(f.bands()), "phase", "phases") + ", with " + count(f.links(), "link", "links") + "."
	return out
}

// links counts the links that the view shows, in lines or on boxes.
func (f flowBuilder) links() int {
	n := 0
	for _, b := range f.sel.boxes {
		n += b.inner
	}
	for _, l := range f.sel.lines {
		if !l.inside {
			n += len(l.links)
		}
	}
	return n
}

// title is the title of the box of an item of its own.
func (f flowBuilder) title(key string) string {
	_, title, _, _ := f.content(f.item(key))
	return title
}

// notices tell why the view differs from what its URL asks: the focused
// document that the bundle does not have now, or one that the view shows
// although it hides its kind.
func (f flowBuilder) notices() []Notice {
	s := f.sel
	switch {
	case s.unknown != "" && s.notFlow:
		return []Notice{{Tone: Neutral, Text: []Value{text("The flow does not show "), f.b.link(s.unknown), text(". It shows no log entries and no extension documents, so the view has no focus.")}}}
	case s.unknown != "":
		return []Notice{{Tone: Neutral, Text: []Value{text("The bundle has no document "), code(string(s.unknown)), text(" now, so the view has no focus.")}}}
	case s.view.Focus != "" && f.item(string(s.view.Focus)).doc.Old && !s.view.Old:
		return []Notice{{Tone: Neutral, Text: []Value{text("The focused document is deprecated or corrected. The view shows it, and hides the other deprecated and corrected documents.")}}}
	}
	return nil
}

// content is the eyebrow, the title, the page and the words of the box of
// one item.
func (f flowBuilder) content(it flowItem) (eyebrow, title, href string, state []Value) {
	b := f.b
	switch {
	case it.missing:
		return "Not in the bundle", string(it.doc.ID), "", []Value{word("not in the bundle", Attention)}
	case it.seed > 0:
		c := b.View.Model.CloseOut
		return "Follow-up seed", b.View.Flow.Seeds[it.seed-1].Title, b.documentURL(c.ID), []Value{word("follow-up", Neutral)}
	}
	d := b.documents[it.doc.ID]
	return d.kind, d.meta.Header.Title, b.documentURL(d.meta.ID), f.words(d, it.doc)
}

// words are the state words of a document in the flow.
func (f flowBuilder) words(d document, at snapshot.FlowDocument) []Value {
	v := f.b.View
	if d.meta.Header.Status == workflow.Deprecated {
		return []Value{word("deprecated", Neutral)}
	}
	switch t := d.typed.(type) {
	case workflow.Research:
		n := 0
		for _, q := range v.Trace.Questions {
			if q.Research == t.ID && q.Open() {
				n++
			}
		}
		switch {
		case at.Group == snapshot.GroupCorrected:
			return []Value{word("corrected", Neutral)}
		case n > 0:
			return []Value{word(count(n, "open question", "open questions"), Attention)}
		}
		return []Value{word("answered", Positive)}
	case workflow.Decision:
		return []Value{decisionState(t)}
	case workflow.Plan:
		switch provenance.Of(t.Meta).Standing() {
		case provenance.WrittenByPerson, provenance.ConfirmedByPerson:
			return []Value{word("verified", Positive)}
		case provenance.ConfirmedBeforeChange:
			return []Value{word("verified before its last change", Attention)}
		}
		return []Value{word("not verified", Attention)}
	case workflow.Critique:
		n := 0
		for _, finding := range v.Trace.Findings {
			if finding.Critique == t.ID && finding.Open() {
				n++
			}
		}
		if n > 0 {
			return []Value{word(count(n, "open finding", "open findings"), Attention)}
		}
		return []Value{word("settled", Positive)}
	case workflow.WorkItem:
		return f.workWords(t)
	case workflow.CloseOut:
		return []Value{closeOutResult(t.Result)}
	}
	return f.chainWords(d, at)
}

// workWords are the words of a work item or of the file of a work package.
func (f flowBuilder) workWords(w workflow.WorkItem) []Value {
	if w.Kind == workflow.WorkPackage {
		// Every package file that is not deprecated has its package.
		at := slices.IndexFunc(f.b.View.Packages, func(p snapshot.Package) bool { return p.ID == w.ID })
		return []Value{packageState(f.b.View.Packages[at].State)}
	}
	item, _ := f.b.item(w.ID)
	out := []Value{itemState(item.State)}
	if item.Class == snapshot.Accepted {
		out = append(out, text("accepted"))
	}
	return out
}

// chainWords are the words of the notes, a verdict or a delivery document of
// a work item: the step of its work item that it stands for.
func (f flowBuilder) chainWords(d document, at snapshot.FlowDocument) []Value {
	item, current := f.b.item(at.Work)
	switch {
	case !current && at.Old:
		return []Value{word("of a deprecated work item", Neutral)}
	case !current:
		return []Value{word("no current work item", Neutral)}
	}
	switch t := d.typed.(type) {
	case workflow.ImplementationNotes:
		return []Value{word("done", Positive)}
	case workflow.Verdict:
		if item.Progress.Verdict != nil && item.Progress.Verdict.ID == t.ID {
			return []Value{proofClass(item.Class)}
		}
		return []Value{word("not the latest verdict", Neutral)}
	case workflow.PullRequest:
		if !t.VerdictMatches {
			return []Value{word("does not match the verdict", Attention)}
		}
	}
	return []Value{deliveryWord(item)}
}
