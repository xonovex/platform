package screen

import (
	"testing"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// build parses the URL path as the server does and builds its page.
func build(t *testing.T, s snapshot.Snapshot, p string) Page {
	t.Helper()
	key, found := route.Parse(p, s.Family != nil)
	if !found {
		t.Fatalf("%s is no page path", p)
	}
	page, found := Build(s, key)
	if !found {
		t.Fatalf("%s has no page", p)
	}
	return page
}

// documentPaths are the overview, the sections and the page of every
// document of every bundle of the Snapshot.
func documentPaths(s snapshot.Snapshot) []string {
	var out []string
	for _, b := range siteOf(s).bundles {
		out = append(out, b.overviewURL())
		if b.View == nil {
			continue
		}
		for id := range b.documents {
			out = append(out, b.documentURL(id))
		}
		for _, sec := range sections {
			out = append(out, b.sectionURL(sec))
		}
	}
	return out
}

func TestEveryDocumentAndSectionOfEveryBundleHasAPage(t *testing.T) {
	for _, s := range []snapshot.Snapshot{refunds(t), shop(t), neverValid(t), outOfDate(t), credit(t), labels(t), loyalty(t)} {
		paths := documentPaths(s)
		if len(paths) < 10 {
			t.Fatalf("only %d pages", len(paths))
		}
		for _, p := range paths {
			page := build(t, s, p)
			if page.Head.Title == "" || page.Frame.Title == "" || page.Body == nil {
				t.Errorf("%s: the page lacks a title or a body: %+v", p, page.Head)
			}
		}
	}
}
