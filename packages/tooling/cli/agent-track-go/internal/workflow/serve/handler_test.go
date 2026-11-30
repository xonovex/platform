package serve

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

func TestOnlyAGetIsAnswered(t *testing.T) {
	f := newFixture(t, lone())
	for _, method := range []string{http.MethodPost, http.MethodHead, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions} {
		for _, target := range []string{"/", route.Check + "?item=work/api-k3ne", "/?token=" + token} {
			r := get(target)
			r.Method = method
			w := f.serve(r)
			if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != http.MethodGet {
				t.Errorf("%s %s: status %d, allow %q", method, target, w.Code, w.Header().Get("Allow"))
			}
		}
	}
	if len(f.checker.calls) != 0 || len(f.snapshots.all()) != 1 {
		t.Errorf("a refused method checked %v or read %d times", f.checker.calls, len(f.snapshots.all()))
	}
	if w := f.serve(bare("/?token=" + token)); w.Code != http.StatusSeeOther {
		t.Errorf("the token after the refused methods: status %d", w.Code)
	}
}

func TestAnotherHostHeaderIsRefused(t *testing.T) {
	f := newFixture(t, lone())
	for _, host := range []string{"localhost:" + port, "127.0.0.1:40001", "127.0.0.1", "[::1]:" + port, "evil.example"} {
		r := get("/")
		r.Host = host
		if w := f.serve(r); w.Code != http.StatusForbidden {
			t.Errorf("Host %s: status %d", host, w.Code)
		}
		r = bare("/?token=" + token)
		r.Host = host
		if w := f.serve(r); w.Code != http.StatusForbidden {
			t.Errorf("Host %s with the token: status %d", host, w.Code)
		}
	}
	if w := f.serve(get("/")); w.Code != http.StatusOK {
		t.Errorf("the own Host: status %d", w.Code)
	}
}

func TestARequestFromAnotherSiteOrPortIsRefused(t *testing.T) {
	f := newFixture(t, lone())
	for site, want := range map[string]int{
		"cross-site":  http.StatusForbidden,
		"same-site":   http.StatusForbidden,
		"unknown":     http.StatusForbidden,
		"same-origin": http.StatusOK,
		"none":        http.StatusOK,
		"":            http.StatusOK,
	} {
		r := get("/")
		r.Header.Set("Sec-Fetch-Site", site)
		if w := f.serve(r); w.Code != want {
			t.Errorf("Sec-Fetch-Site %q: status %d, want %d", site, w.Code, want)
		}
	}
	r := bare("/?token=" + token)
	r.Header.Set("Sec-Fetch-Site", "same-site")
	if w := f.serve(r); w.Code != http.StatusForbidden || len(w.Result().Cookies()) != 0 {
		t.Errorf("the token from another port: status %d, cookies %v", w.Code, w.Result().Cookies())
	}
}

func TestARefusalIsADocumentWithItsStatusNameOnly(t *testing.T) {
	f := newFixture(t, lone())
	post := get("/missing-marker")
	post.Method = http.MethodPost
	foreign := get("/missing-marker")
	foreign.Host = "evil.example"
	for name, c := range map[string]struct {
		request *http.Request
		status  int
	}{
		"post":      {post, http.StatusMethodNotAllowed},
		"host":      {foreign, http.StatusForbidden},
		"no cookie": {bare("/missing-marker"), http.StatusForbidden},
		"no asset":  {get(route.Assets + "d0/style.css"), http.StatusNotFound},
		"broken":    {get("/broken"), http.StatusInternalServerError},
	} {
		w := f.serve(c.request)
		text := http.StatusText(c.status)
		want := "<!doctype html>\n<html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"><title>" + text + "</title></head><body><main><h1>" + text + "</h1></main></body></html>\n"
		header := w.Header()
		if w.Code != c.status || w.Body.String() != want {
			t.Errorf("%s: status %d, body %q", name, w.Code, w.Body.String())
		}
		if header.Get("Content-Type") != "text/html; charset=utf-8" || header.Get("Content-Security-Policy") != refusalPolicy || header.Get("X-Content-Type-Options") != "nosniff" || header.Get("Cache-Control") != "no-store" || header.Get("Referrer-Policy") != "no-referrer" {
			t.Errorf("%s: headers %v", name, header)
		}
	}
}

func TestEveryResponseSendsNoReferrer(t *testing.T) {
	f := newFixture(t, lone())
	f.host.AddFile("/work/plans/refunds/diagrams/lead.svg", "<svg/>", 0o644)
	post := get("/")
	post.Method = http.MethodPost
	foreign := get("/")
	foreign.Host = "evil.example"
	for name, r := range map[string]*http.Request{
		"page":      get("/"),
		"missing":   get("/missing"),
		"broken":    get("/broken"),
		"asset":     get(route.Assets + "d1/style.css"),
		"no asset":  get(route.Assets + "d0/style.css"),
		"file":      get(route.FileURL(lone().Bundles[0].Name, "lead.svg")),
		"no file":   get(route.FileURL(lone().Bundles[0].Name, "gone.svg")),
		"check":     get(route.Check),
		"no item":   get(route.Check + "?item=work/none-x1y2"),
		"token":     bare("/?token=" + token),
		"post":      post,
		"host":      foreign,
		"no cookie": bare("/"),
	} {
		if got := f.serve(r).Header().Get("Referrer-Policy"); got != "no-referrer" {
			t.Errorf("%s: Referrer-Policy %q", name, got)
		}
	}
}

func TestAPageIsRenderedFromTheLatestSnapshotUnderItsPolicy(t *testing.T) {
	f := newFixture(t, lone())
	w := f.serve(get("/decisions"))
	if w.Code != http.StatusOK || w.Body.String() != "/work/plans/refunds /decisions 1" {
		t.Fatalf("status %d, body %q", w.Code, w.Body.String())
	}
	header := w.Header()
	if header.Get("Content-Type") != "text/html; charset=utf-8" || header.Get("Content-Security-Policy") != pagePolicy || header.Get("X-Content-Type-Options") != "nosniff" || header.Get("Cache-Control") != "no-store" {
		t.Errorf("headers %v", header)
	}
	for _, directive := range []string{"default-src 'none'", "script-src 'self'", "font-src 'self'", "frame-ancestors 'none'"} {
		if !strings.Contains(pagePolicy, directive) {
			t.Errorf("the page policy lacks %s", directive)
		}
	}
}

func TestAPathWithNoPageGetsThePageThatSaysSoUnderThePagePolicy(t *testing.T) {
	f := newFixture(t, lone())
	for name, target := range map[string]string{
		"a page the Snapshot lacks": "/missing-marker",
		"a path outside the scheme": "/nothing/",
		"a view outside the scheme": "/flow/?color=blue",
	} {
		w := f.serve(get(target))
		header := w.Header()
		if w.Code != http.StatusNotFound || w.Body.String() != "no page of /work/plans/refunds [] 1" {
			t.Errorf("%s: status %d, body %q", name, w.Code, w.Body.String())
		}
		if header.Get("Content-Type") != "text/html; charset=utf-8" || header.Get("Content-Security-Policy") != pagePolicy || header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: headers %v", name, header)
		}
	}
}

func TestAPathWithNoPageInAFamilyNamesItsMember(t *testing.T) {
	f := newFixture(t, family())
	for target, want := range map[string]string{
		"/missing/work/":         "no page of /work/plans/shop [missing] 1",
		"/payments/nothing/":     "no page of /work/plans/shop [payments] 1",
		"/payments/flow/?step=1": "no page of /work/plans/shop [payments] 1",
		"/payments":              "no page of /work/plans/shop [] 1",
	} {
		if w := f.serve(get(target)); w.Code != http.StatusNotFound || w.Body.String() != want {
			t.Errorf("%s: status %d, body %q", target, w.Code, w.Body.String())
		}
	}
}

func TestAPageThatFailsShowsNoDetail(t *testing.T) {
	f := newFixture(t, family())
	for target, logged := range map[string]string{
		"/broken/":         "Rendering the page /broken/ failed: template of /broken/",
		"/missing-broken/": "Rendering the page /missing-broken/ failed: template of the missing page",
	} {
		w := f.serve(get(target))
		if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "template") || w.Header().Get("Content-Security-Policy") != refusalPolicy {
			t.Errorf("%s: status %d, body %q", target, w.Code, w.Body.String())
		}
		if !strings.Contains(f.log.String(), logged) {
			t.Errorf("%s: log %q", target, f.log.String())
		}
	}
}

func TestTheFlowPageAnswersEachViewAtItsCanonicalURL(t *testing.T) {
	f := newFixture(t, lone())
	if w := f.serve(get("/flow/?phases=work&focus=work/api-k3ne")); w.Code != http.StatusOK || w.Body.String() != "/work/plans/refunds /flow/?phases=work&focus=work/api-k3ne 1" {
		t.Errorf("a canonical view: status %d, body %q", w.Code, w.Body.String())
	}
	w := f.serve(get("/flow/?phases=work&phases=decisions&steps=2"))
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/flow/?phases=decisions&phases=work" {
		t.Errorf("a view outside the canonical form: status %d, location %q", w.Code, w.Header().Get("Location"))
	}
	if w := f.serve(get("/decisions/?phases=work&phases=decisions")); w.Code != http.StatusOK || w.Body.String() != "/work/plans/refunds /decisions/ 1" {
		t.Errorf("another page ignores the query: status %d, body %q", w.Code, w.Body.String())
	}
}

func TestAnAssetOfThePagesIsServedForTheBrowserToKeep(t *testing.T) {
	w := newFixture(t, lone()).serve(get(route.Assets + "d1/style.css"))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/css; charset=utf-8" || w.Header().Get("Cache-Control") != assetCache || w.Body.String() != stylesheet {
		t.Fatalf("status %d, headers %v, body %q", w.Code, w.Header(), w.Body.String())
	}
}

func TestAnAssetThatThePagesDoNotHaveIsNotFound(t *testing.T) {
	w := newFixture(t, lone()).serve(get(route.Assets + "d0/style.css"))
	if w.Code != http.StatusNotFound || w.Header().Get("Content-Security-Policy") != refusalPolicy || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, headers %v", w.Code, w.Header())
	}
}

func TestACheckOfAnItemKeepsItsResultForEveryLaterRead(t *testing.T) {
	refunds := lone()
	f := newFixture(t, refunds, edited(refunds, 1), edited(refunds, 2))
	api := treecheck.Result{State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "a1"}}
	email := treecheck.Result{State: treecheck.Elsewhere, Path: "/elsewhere"}
	f.checker.results = map[workflow.ConceptID]treecheck.Result{"work/api-k3ne": api, "work/email-c5rt": email}
	w := f.serve(get(route.Check + "?item=work/api-k3ne&return=/work/api-k3ne"))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/work/api-k3ne" {
		t.Fatalf("status %d, location %q", w.Code, w.Header().Get("Location"))
	}
	if len(f.checker.calls) != 1 || f.checker.calls[0] != (check{bundle: refunds.Path, item: "work/api-k3ne"}) {
		t.Errorf("calls %v", f.checker.calls)
	}
	f.serve(get(route.Check + "?item=work/email-c5rt"))
	reads := f.snapshots.all()
	if len(reads) != 3 {
		t.Fatalf("%d reads", len(reads))
	}
	if got := reads[1].checks[refunds.Path]; len(got) != 1 || got["work/api-k3ne"] != api {
		t.Errorf("the read after the first check had %v", reads[1].checks)
	}
	if got := reads[2].checks[refunds.Path]; len(got) != 2 || got["work/api-k3ne"] != api || got["work/email-c5rt"] != email {
		t.Errorf("the read after the second check had %v", reads[2].checks)
	}
	if latest, _ := f.handler.live.current(); latest.version != 3 {
		t.Errorf("version %d after two checks", latest.version)
	}
}

func TestACheckOfABundleChecksEveryItemOfItsDirectory(t *testing.T) {
	f := newFixture(t, family())
	charge := treecheck.Result{State: treecheck.NotProvable, Reason: "rebased"}
	f.checker.results = map[workflow.ConceptID]treecheck.Result{"work/charge-k3ne": charge}
	w := f.serve(get(route.Check + "?bundle=payments&return=//evil.example"))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/evil.example" {
		t.Errorf("status %d, location %q", w.Code, w.Header().Get("Location"))
	}
	if len(f.checker.calls) != 1 || f.checker.calls[0] != (check{bundle: filepath.FromSlash("/work/plans/shop/payments")}) {
		t.Errorf("calls %v", f.checker.calls)
	}
	if got := f.snapshots.all()[1].checks["/work/plans/shop/payments"]["work/charge-k3ne"]; got != charge {
		t.Errorf("the read after the check had %v", got)
	}
	if w := f.serve(get(route.Check + "?bundle=payments")); w.Header().Get("Location") != "/" {
		t.Errorf("a check without a return goes to %q", w.Header().Get("Location"))
	}
}

func TestACheckOfWhatTheSnapshotDoesNotHoldIsNotFound(t *testing.T) {
	f := newFixture(t, family())
	for _, query := range []string{"", "?bundle=nowhere", "?bundle=checkout", "?bundle=payments&item=work/none-x1y2"} {
		if w := f.serve(get(route.Check + query)); w.Code != http.StatusNotFound {
			t.Errorf("%q: status %d", query, w.Code)
		}
	}
	if len(f.snapshots.all()) != 1 {
		t.Errorf("%d reads", len(f.snapshots.all()))
	}
}

func TestACheckWhoseReadFailsKeepsTheSnapshot(t *testing.T) {
	f := newFixture(t, lone())
	f.snapshots.fail(errors.New("plan.md is unreadable"))
	w := f.serve(get(route.Check))
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "unreadable") {
		t.Errorf("status %d, body %q", w.Code, w.Body.String())
	}
	if !strings.Contains(f.log.String(), "Reading the bundle after the tree check failed: plan.md is unreadable") {
		t.Errorf("log %q", f.log.String())
	}
	if latest, _ := f.handler.live.current(); latest.version != 1 {
		t.Errorf("version %d", latest.version)
	}
}

func TestEachReadFoldsIntoTheOneBefore(t *testing.T) {
	first, second := lone(), lone()
	second.Bundles = append(second.Bundles, snapshot.Bundle{Path: "added"})
	f := newFixture(t, first, second)
	if err := f.handler.live.refresh(); err != nil {
		t.Fatal(err)
	}
	reads := f.snapshots.all()
	if reads[0].previous.Path != "" || reads[1].previous.Path != first.Path || reads[1].request.Bundle != first.Path {
		t.Errorf("reads %+v", reads)
	}
	latest, published := f.handler.live.current()
	if latest.version != 2 || len(latest.snapshot.Bundles) != 2 {
		t.Errorf("latest %+v", latest)
	}
	f.snapshots.fail(errors.New("gone"))
	if err := f.handler.live.refresh(); err == nil {
		t.Fatal("a failed read was published")
	}
	select {
	case <-published:
		t.Error("a failed read woke the event streams")
	default:
	}
	if after, _ := f.handler.live.current(); after.version != 2 {
		t.Errorf("version %d after a failed read", after.version)
	}
}
