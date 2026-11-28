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

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// Page is one page: its frame, its head and its body, which is one of
// Overview, Flow, Work, WorkItem, PackageFile, Verdict, Notes, Decision, Plan,
// ResearchFile, CritiqueFile, LogEntry, CloseOut, Delivery, Extension,
// ResearchSection, DecisionsSection, CritiqueSection, ValidationSection,
// DeliverySection, LogSection, DiagramsSection, Family or Findings.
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
// change stands, below the title as the name of the change.
type Head struct {
	Eyebrow  []Value
	Title    string
	Headline []Value
	State    Value
	Lead     []Value
	Meta     []Value
	Flow     Value
	Action   Value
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
