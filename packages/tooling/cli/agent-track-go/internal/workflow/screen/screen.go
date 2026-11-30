// Package screen builds the view model of each page of the workflow viewer
// from a Snapshot: what the page says, in words and tones, and the frame
// around it. It is pure: it reads no file, renders no markup and knows no
// transport. A bundle gets an overview, a page for each section, a page for
// each document and a page of its findings; a family gets a page that
// compares its changes. A bundle that no read has found valid has only its
// findings page, and one that is out of date shows its last valid read under
// a banner.
package screen

import (
	"path"
	"unicode/utf8"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// Page is one page: its frame, its head and its body, which is one of
// Overview, Flow, Work, WorkItem, PackageFile, Verdict, Notes, Decision, Plan,
// ResearchFile, CritiqueFile, LogEntry, CloseOut, Delivery, Extension,
// ResearchSection, DecisionsSection, CritiqueSection, ValidationSection,
// DeliverySection, LogSection, DiagramsSection, Family, Findings or Missing.
type Page struct {
	Frame Frame
	Head  Head
	Body  any
}

// Head is the head of a page: the eyebrow that names the kind of page, the
// title, the lead sentence, the meta line, which starts with the state of
// the document and ends with the link that shows the document in the flow,
// and the action that the lead offers. The head of the overview of a change
// has a Headline: the one large line that says what comes next or where the
// change stands, below the title as the name of the change. Length tells how
// long the headline is, so the page sets a long one in a smaller size.
type Head struct {
	Eyebrow  []Value
	Title    string
	Headline []Value
	Length   Length
	State    Value
	Lead     []Value
	Meta     []Value
	Flow     Value
	Action   Value
}

// Length is how long a headline is: Short for one that the largest type
// holds in a few lines, then Long and Longest.
type Length string

// The lengths of a headline.
const (
	Short   Length = ""
	Long    Length = "long"
	Longest Length = "longest"
)

// The numbers of characters above which a headline is Long and Longest. A
// headline that names a count of things stays below the first. One that
// names a work item by its title is often above it.
const (
	longHeadline    = 64
	longestHeadline = 128
)

// lengthOf is the length of the headline with the values.
func lengthOf(headline []Value) Length {
	n := 0
	for _, v := range headline {
		n += utf8.RuneCountInString(v.Text)
	}
	switch {
	case n > longestHeadline:
		return Longest
	case n > longHeadline:
		return Long
	}
	return Short
}

// content is what a page builder returns: the head, the body and the parts
// of the body in the order of the page.
type content struct {
	head    Head
	body    any
	outline []NavEntry
}

// Build builds the page that the key names: the family page of a family, and
// otherwise a page of the bundle the key names. A bundle without a valid read
// shows its findings at its overview too. found is false for a page that the
// Snapshot does not have.
func Build(s snapshot.Snapshot, key route.Page) (Page, bool) {
	st := siteOf(s)
	if s.Family == nil {
		return st.bundlePage(st.bundles[0], key)
	}
	if key.Kind == route.Family {
		return st.familyPage(), true
	}
	b, found := st.member(key.Bundle)
	if !found {
		return Page{}, false
	}
	return st.bundlePage(b, key)
}

// Missing is the body of the page that answers a path with no page: it says
// so and leads to the page that opens the viewer.
type Missing struct {
	Empty Empty
}

// NotFound builds the page that answers a path the Snapshot has no page for.
// It stands in the frame of the bundle: of the lone bundle, or of the member
// of the family with the name. A family without that member shows it in its
// own frame. The page repeats no part of the path.
func NotFound(s snapshot.Snapshot, member string) Page {
	st := siteOf(s)
	head := Head{Title: "Page not found", Lead: one(text("The viewer has no page at this address."))}
	missing := func(home string) Missing {
		return Missing{Empty: Empty{Title: "No page at this address", Text: []Value{text("A document that has a new name or that left the bundle has no page any more. Start again at"), link("the overview", home), text(".")}}}
	}
	if s.Family == nil {
		b := st.bundles[0]
		return st.within(b, place{missing: true}, content{head: head, body: missing(b.overviewURL())})
	}
	if b, found := st.member(member); found {
		return st.within(b, place{missing: true}, content{head: head, body: missing(b.overviewURL())})
	}
	title := st.familyTitle()
	frame := Frame{Title: head.Title + ": " + title, Site: title, Home: "/", Read: instant(s.At, s.At)}
	return Page{Frame: frame, Head: head, Body: missing("/")}
}

// bundlePage builds the page of the bundle that the key names.
func (s site) bundlePage(b *bundle, key route.Page) (Page, bool) {
	switch {
	case key.Kind == route.Family:
		return Page{}, false
	case key.Kind == route.Section && key.Section == findingsSection.slug, b.View == nil && key.Kind == route.Overview:
		return s.within(b, place{section: findingsSection}, s.findingsPage(b)), true
	case b.View == nil:
		return Page{}, false
	case key.Kind == route.Overview:
		return s.within(b, place{}, s.overview(b)), true
	case key.Kind == route.Flow:
		c, found := s.flowPage(b, key.View)
		return s.within(b, place{flow: true}, c), found
	case key.Kind == route.Section:
		for _, sec := range sections {
			if key.Section == sec.slug {
				return s.within(b, place{section: sec}, s.sectionPage(b, sec)), true
			}
		}
		return Page{}, false
	}
	if d, found := b.documents[key.Document]; found {
		return s.within(b, place{section: d.home, document: &d}, s.documentPage(b, d)), true
	}
	return Page{}, false
}

// title is the name of the bundle: the title of its plan, or the name of its
// directory while it has no valid read with a plan.
func (b *bundle) title() string {
	if b.View != nil && b.View.Model.Plan != nil {
		return b.View.Model.Plan.Header.Title
	}
	return path.Base(b.Path)
}

// item is the current work item with the concept ID.
func (b *bundle) item(id workflow.ConceptID) (snapshot.Item, bool) {
	for _, item := range b.View.Items {
		if item.Work == id {
			return item, true
		}
	}
	return snapshot.Item{}, false
}
