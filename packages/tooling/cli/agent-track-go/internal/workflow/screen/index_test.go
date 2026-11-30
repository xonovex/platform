package screen

import (
	"slices"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

func TestTheLinksOfABodyOfALoneBundleLeadToItsPages(t *testing.T) {
	s := siteOf(refunds(t))
	in := func(dir string) resolver { return resolver{site: s, at: s.bundles[0], dir: dir} }
	for _, c := range []struct {
		r           resolver
		destination string
		want        markdown.Link
	}{
		{in("decisions"), "", markdown.Link{}},
		{in("decisions"), "?query", markdown.Link{}},
		{in("."), ".", markdown.Link{Href: "/"}},
		{in("decisions"), "../plan.md#Scope", markdown.Link{Href: "/plan#" + markdown.Anchor("Scope")}},
		{in("decisions"), "#Options considered", markdown.Link{Href: "#" + markdown.Anchor("Options considered")}},
		{in("decisions"), "../other/", markdown.Link{}},
		{in("decisions"), "../../outside.md", markdown.Link{}},
		{in("decisions"), "../work/index.md", markdown.Link{Href: "/work/"}},
		{in("decisions"), "../implementation/refund-api-k3ne/", markdown.Link{Href: "/work/"}},
		{in("decisions"), "../log.md", markdown.Link{Href: "/log/"}},
		{in("decisions"), "../diagrams/flow.svg", markdown.Link{Href: route.FileURL(s.bundles[0].Name, "flow.svg")}},
		{in("decisions"), "../diagrams/gone.svg", markdown.Link{}},
		{in("decisions"), "refund-window-7k2f", markdown.Link{Href: "/decisions/refund-window-7k2f"}},
		{in("."), "decisions", markdown.Link{Href: "/decisions/"}},
		{in("decisions"), "notes.txt", markdown.Link{}},
		{in("decisions"), "ex ample:x", markdown.Link{}},
		{in("decisions"), "1x:y", markdown.Link{}},
		{in("decisions"), "https://example.com/a", markdown.Link{Href: "https://example.com/a", External: true}},
		{in("decisions"), "ftp://example.com/a", markdown.Link{}},
	} {
		if got := c.r.Link(c.destination); got != c.want {
			t.Errorf("%s in %s: %+v, want %+v", c.destination, c.r.dir, got, c.want)
		}
	}
}

func TestTheImagesOfABodyAreTheDiagramsOfTheBundle(t *testing.T) {
	s := siteOf(refunds(t))
	r := resolver{site: s, at: s.bundles[0], dir: "decisions"}
	for destination, found := range map[string]bool{"../diagrams/flow.svg": true, "../diagrams/order.png": true, "../diagrams/gone.svg": false, "../plan.md": false, "https://example.com/a.png": false, "../../outside.svg": false} {
		if got := r.Image(destination); (got != markdown.Image{}) != found {
			t.Errorf("%s: image %+v, want found %v", destination, got, found)
		}
	}
}

func TestTheLinksOfABodyOfAFamilyLeadIntoItsMembers(t *testing.T) {
	s := siteOf(shop(t))
	roadmap := resolver{site: s}
	payments, _ := s.member("payments-api")
	member := resolver{site: s, at: payments, dir: "decisions"}
	for _, c := range []struct {
		r           resolver
		destination string
		want        markdown.Link
	}{
		{roadmap, "payments-api/plan.md", markdown.Link{Href: "/payments-api/plan"}},
		{roadmap, "roadmap.md", markdown.Link{Href: "/"}},
		{roadmap, "/", markdown.Link{Href: "/"}},
		{roadmap, "refunds/plan.md", markdown.Link{}},
		{roadmap, "../plan.md", markdown.Link{}},
		{member, "../../checkout-ui/plan.md", markdown.Link{Href: "/checkout-ui/plan"}},
		{member, "/plan.md", markdown.Link{Href: "/payments-api/plan"}},
	} {
		if got := c.r.Link(c.destination); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.destination, got, c.want)
		}
	}
	if got := roadmap.Image("roadmap.md"); got != (markdown.Image{}) {
		t.Errorf("an image of the family itself is %+v", got)
	}
	if _, found := s.member("refunds"); found {
		t.Error("the family has a member that it lacks")
	}
}

func TestALinkIntoABundleWithoutAValidReadLeadsToItsFindings(t *testing.T) {
	s := siteOf(neverValid(t))
	if got := (resolver{site: s}).Link("payments-api/plan.md"); got.Href != "/payments-api/" {
		t.Errorf("link %+v", got)
	}
}

func TestADocumentThatTheBundleLacksIsNamedByItsID(t *testing.T) {
	b := siteOf(refunds(t)).bundles[0]
	if got := b.link("decisions/missing-zzz2"); got != code("decisions/missing-zzz2") {
		t.Errorf("link %+v", got)
	}
	if got := anchor("finding", "f1.a b"); got != "finding-f1-a-b" {
		t.Errorf("anchor %q", got)
	}
	if _, found := b.item("work/missing-zzz2"); found {
		t.Error("a missing work item is current")
	}
}

func TestAKeyThatNamesNoPageOfTheSnapshotIsNotFound(t *testing.T) {
	for name, c := range map[string]struct {
		s   snapshot.Snapshot
		key route.Page
	}{
		"family of a lone bundle":     {refunds(t), route.Page{Kind: route.Family}},
		"unknown section":             {refunds(t), route.Page{Kind: route.Section, Section: "nope"}},
		"unknown document":            {refunds(t), route.Page{Kind: route.Document, Document: "decisions/missing-zzz2"}},
		"unknown member":              {shop(t), route.Page{Kind: route.Overview, Bundle: "refunds"}},
		"section of an invalid read":  {neverValid(t), route.Page{Kind: route.Section, Bundle: "payments-api", Section: route.Work}},
		"unknown kind of a lone page": {refunds(t), route.Page{}},
	} {
		if page, found := Build(c.s, c.key); found {
			t.Errorf("%s: found %+v", name, page.Head)
		}
	}
}

func TestAPathWithNoPageHasAPageInTheFrameOfItsBundleOrItsFamily(t *testing.T) {
	current := func(entries []NavEntry) bool {
		for _, e := range entries {
			if e.Current || e.Within {
				return true
			}
		}
		return false
	}
	for name, c := range map[string]struct {
		s      snapshot.Snapshot
		member string
		home   string
		crumbs []string
		views  int
	}{
		"lone bundle":               {refunds(t), "", "/", []string{"/"}, 4},
		"member of a family":        {shop(t), "payments-api", "/payments-api/", []string{"/", "/payments-api/"}, 4},
		"member with no read":       {neverValid(t), "payments-api", "/payments-api/", []string{"/"}, 1},
		"family without the member": {shop(t), "refunds", "/", nil, 0},
		"family without a name":     {shop(t), "", "/", nil, 0},
	} {
		page := NotFound(c.s, c.member)
		body, isMissing := page.Body.(Missing)
		if !isMissing || page.Head.Title != "Page not found" || !strings.HasPrefix(page.Frame.Title, "Page not found: ") || page.Frame.Home != c.home || page.Frame.Read.At.IsZero() {
			t.Errorf("%s: head %+v, frame %+v", name, page.Head, page.Frame)
			continue
		}
		if got := body.Empty.Text[1]; got != link("the overview", c.home) {
			t.Errorf("%s: the way back is %+v", name, got)
		}
		var crumbs []string
		for _, crumb := range page.Frame.Crumbs {
			crumbs = append(crumbs, crumb.URL)
		}
		if !slices.Equal(crumbs, c.crumbs) || len(page.Frame.Nav) != c.views || current(page.Frame.Nav) || current(page.Frame.Phases) {
			t.Errorf("%s: crumbs %v, navigation %+v", name, crumbs, page.Frame.Nav)
		}
	}
}
