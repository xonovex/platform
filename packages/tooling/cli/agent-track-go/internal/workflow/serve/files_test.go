package serve

import (
	"errors"
	"net/http"
	"path"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// evil is an SVG whose script would run if a browser opened it as a document
// in the viewer's origin.
const evil = `<svg xmlns="http://www.w3.org/2000/svg"><script>document.title = "ran"</script></svg>`

func TestADiagramIsServedInert(t *testing.T) {
	f := newFixture(t, lone())
	f.host.AddFile("/work/plans/refunds/diagrams/lead.svg", evil, 0o644)
	w := f.serve(get(route.FileURL(lone().Bundles[0].Name, "lead.svg")))
	if w.Code != http.StatusOK || w.Body.String() != evil {
		t.Fatalf("status %d, body %q", w.Code, w.Body.String())
	}
	header := w.Header()
	for name, want := range map[string]string{
		"Content-Security-Policy": "default-src 'none'; sandbox",
		"X-Content-Type-Options":  "nosniff",
		"Content-Disposition":     "attachment",
		"Content-Type":            "image/svg+xml",
		"Referrer-Policy":         "no-referrer",
	} {
		if got := header.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

func TestEachDiagramHasTheTypeOfItsExtension(t *testing.T) {
	f := newFixture(t, lone())
	for name, want := range map[string]string{
		"lead.SVG":   "image/svg+xml",
		"lead.png":   "image/png",
		"lead.puml":  "text/plain; charset=utf-8",
		"lead.dot":   "text/plain; charset=utf-8",
		"lead.html":  "application/octet-stream",
		"notes":      "application/octet-stream",
		"..lead.svg": "image/svg+xml",
	} {
		f.host.AddFile("/work/plans/refunds/diagrams/"+name, "x", 0o644)
		w := f.serve(get(route.FileURL(lone().Bundles[0].Name, name)))
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != want || w.Header().Get("Content-Disposition") != "attachment" {
			t.Errorf("%s: status %d, headers %v", name, w.Code, w.Header())
		}
	}
}

func TestAFileURLEscapesTheNamesItJoins(t *testing.T) {
	f := newFixture(t, lone())
	f.host.AddFile("/work/plans/refunds/diagrams/order #2?.svg", "<svg/>", 0o644)
	u := route.FileURL(lone().Bundles[0].Name, "order #2?.svg")
	if u != route.Files+"diagrams/order%20%232%3F.svg" {
		t.Errorf("FileURL = %q", u)
	}
	if w := f.serve(get(u)); w.Code != http.StatusOK || w.Body.String() != "<svg/>" {
		t.Errorf("status %d, body %q", w.Code, w.Body.String())
	}
}

func TestEveryImageDiagramIsServedWithAnImageType(t *testing.T) {
	for _, name := range []string{"flow.svg", "FLOW.PNG"} {
		if !(snapshot.Diagram{Name: name}).Image() || !strings.HasPrefix(fileTypes[strings.ToLower(path.Ext(name))], "image/") {
			t.Errorf("%s is shown as an image but served with the type %q", name, fileTypes[strings.ToLower(path.Ext(name))])
		}
	}
}

func TestADiagramOfAFamilyMemberIsServedByTheMemberName(t *testing.T) {
	shop := family()
	f := newFixture(t, shop)
	f.host.AddFile("/work/plans/shop/checkout/diagrams/flow.png", "png", 0o644)
	url := route.FileURL(shop.Bundles[1].Name, "flow.png")
	if url != route.Files+"checkout/diagrams/flow.png" {
		t.Errorf("FileURL = %q", url)
	}
	if w := f.serve(get(url)); w.Code != http.StatusOK || w.Body.String() != "png" {
		t.Errorf("status %d, body %q", w.Code, w.Body.String())
	}
}

func TestOnlyARegularFileDirectlyInTheDiagramsDirectoryIsServed(t *testing.T) {
	f := newFixture(t, lone())
	f.host.AddFile("/work/plans/refunds/plan.md", "plan", 0o644)
	f.host.AddFile("/work/plans/refunds/diagrams/sub/deep.svg", "deep", 0o644)
	f.host.AddFile("/work/secret.svg", "secret", 0o644)
	f.host.AddLink("/work/plans/refunds/diagrams/linked.svg", "/work/secret.svg")
	for _, rest := range []string{
		"plan.md",
		"diagrams/",
		"diagrams/sub",
		"diagrams/sub/deep.svg",
		"diagrams/linked.svg",
		"diagrams/missing.svg",
		"diagrams/..",
		"diagrams/.",
		`diagrams/..\..\secret.svg`,
		"diagrams/lead.svg:stream",
		"diagrams/nul\x00.svg",
		"payments/diagrams/lead.svg",
		"../secret.svg",
	} {
		r := get("/")
		r.URL.Path = route.Files + rest
		if w := f.serve(r); w.Code != http.StatusNotFound || w.Header().Get("Content-Disposition") != "" {
			t.Errorf("%q: status %d, body %q", rest, w.Code, w.Body.String())
		}
	}
}

func TestNoLinkOnTheWayToADiagramIsFollowed(t *testing.T) {
	shop := family()
	f := newFixture(t, shop)
	f.host.AddFile("/elsewhere/diagrams/flow.svg", "flow", 0o644)
	f.host.AddLink("/work/plans/shop/checkout", "/elsewhere")
	f.host.AddFile("/other/flow.svg", "flow", 0o644)
	f.host.AddDir("/work/plans/shop/payments")
	f.host.AddLink("/work/plans/shop/payments/diagrams", "/other")
	for _, b := range shop.Bundles {
		if w := f.serve(get(route.FileURL(b.Name, "flow.svg"))); w.Code != http.StatusNotFound {
			t.Errorf("%s: status %d", b.Name, w.Code)
		}
	}
	if w := f.serve(get(route.Files + "nobody/diagrams/flow.svg")); w.Code != http.StatusNotFound {
		t.Errorf("an unknown member: status %d", w.Code)
	}
}

// unreadable fails to read every file that it can stat.
type unreadable struct{ *oshosttest.Fake }

func (unreadable) ReadFile(string) ([]byte, error) { return nil, errors.New("permission denied") }

func TestADiagramThatCannotBeReadIsNotFound(t *testing.T) {
	f := newFixture(t, lone())
	f.host.AddFile("/work/plans/refunds/diagrams/lead.svg", "x", 0o644)
	f.handler.host = unreadable{f.host}
	if w := f.serve(get(route.FileURL(lone().Bundles[0].Name, "lead.svg"))); w.Code != http.StatusNotFound {
		t.Errorf("status %d", w.Code)
	}
}
