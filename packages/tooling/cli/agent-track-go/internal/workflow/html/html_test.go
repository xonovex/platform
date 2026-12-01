package html

import (
	"bytes"
	"embed"
	"flag"
	"io/fs"
	"os"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

var updateGolden = flag.Bool("update-html-golden", false, "regenerate the golden pages")

// goldens holds the golden pages, so a normal run reads no file; only
// -update-html-golden writes to testdata.
//
//go:embed testdata
var goldens embed.FS

// golden compares the page with its golden file. The digest in the names of
// the assets stands for the bytes of the stylesheets and the fonts, which the
// golden pages do not show, so it is written as a placeholder.
func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	digest := path.Dir(strings.TrimPrefix(siteAssets.style, route.Assets))
	got = bytes.ReplaceAll(got, []byte(route.Assets+digest+"/"), []byte(route.Assets+"DIGEST/"))
	file := path.Join("testdata", "golden", name+".golden")
	if *updateGolden {
		if err := os.MkdirAll(path.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := goldens.ReadFile(file)
	if err != nil {
		t.Fatalf("read golden %s (run with -update-html-golden to generate): %v", file, err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from its golden file (run with -update-html-golden to see the change):\n%s", name, got)
	}
}

// keyOf parses a URL path and its query as the server does: the query of the
// flow page must be its canonical view.
func keyOf(s snapshot.Snapshot, u string) (route.Page, bool) {
	p, query, _ := strings.Cut(u, "?")
	key, found := route.Parse(p, s.Family != nil)
	if !found || key.Kind != route.Flow {
		return key, found
	}
	view, canonical, valid := route.ParseFlow(query)
	key.View = view
	return key, valid && canonical
}

// pageAt parses the URL as the server does and renders its page.
func pageAt(s snapshot.Snapshot, version uint64, u string) ([]byte, bool, error) {
	key, found := keyOf(s, u)
	if !found {
		return nil, false, nil
	}
	return Renderer{}.Page(s, version, key)
}

func rendered(t *testing.T, s snapshot.Snapshot, p string) string {
	t.Helper()
	html, found, err := pageAt(s, 7, p)
	if err != nil || !found {
		t.Fatalf("%s: found %v, error %v", p, found, err)
	}
	return string(html)
}

func TestTheGoldenPagesOfTheBundleAndTheFamily(t *testing.T) {
	r, f, l, big := refunds(t), shop(t), loyalty(t), large()
	for i := range f.Bundles {
		if f.Bundles[i].Name == "payments-api" {
			f.Bundles[i].RunChange = f.At
		}
	}
	for name, page := range map[string]struct {
		s snapshot.Snapshot
		p string
	}{
		"overview":                      {r, "/"},
		"research":                      {r, "/research/"},
		"decisions":                     {r, "/decisions/"},
		"critiques":                     {r, "/critiques/"},
		"work":                          {r, "/work/"},
		"validation":                    {r, "/verdicts/"},
		"delivery":                      {r, "/deliveries/"},
		"log":                           {r, "/log/"},
		"diagrams":                      {r, "/diagrams/"},
		"findings":                      {r, "/findings/"},
		"plan":                          {r, "/plan"},
		"close-out":                     {r, "/close-out"},
		"hostile-decision":              {r, "/decisions/hostile-hst2"},
		"work-item":                     {r, "/work/refund-api-k3ne"},
		"work-package":                  {r, "/work/refund-bundle-p4kg"},
		"notes":                         {r, "/implementation/refund-api-k3ne/notes"},
		"research-file":                 {r, "/research/refund-sources-again-r2d2"},
		"critique-file":                 {r, "/critiques/refund-plan-phue"},
		"log-entry":                     {r, "/log/2026-11-15-validating-work-item-66cz"},
		"commit-message":                {r, "/deliveries/refund-api-k3ne/commit-messages/start-a-refund-s7rt"},
		"first-commit-message":          {r, "/deliveries/refund-api-k3ne/commit-messages/rename-the-refund-module-r4nm"},
		"extension":                     {r, "/notes/idea"},
		"accepted-work":                 {l, "/work/"},
		"accepted-overview":             {l, "/"},
		"package-file":                  {l, "/work/points-rollout-h4nb"},
		"flow-order-refunds":            {lone(t, "order-refunds"), "/flow/"},
		"flow-every-type":               {r, "/flow/"},
		"flow-loyalty-points":           {l, "/flow/"},
		"flow-loyalty-points-focus":     {l, "/flow/?focus=work/points-api-r2xk"},
		"flow-large-default":            {big, "/flow/"},
		"flow-large-unfolded-decisions": {big, "/flow/?open=decisions:settled"},
		"large-decisions":               {big, "/decisions/"},
		"family":                        {f, "/"},
		"member-overview":               {f, "/checkout-ui/"},
		"never-valid":                   {neverValid(t), "/payments-api/"},
		"invalid-member":                {neverValid(t), "/"},
		"out-of-date-plan":              {outOfDate(t), "/payments-api/plan"},
		"invalid-roadmap":               {invalidRoadmap(t), "/"},
		"out-of-date-roads":             {outOfDateRoadmap(t), "/"},
	} {
		golden(t, name, []byte(rendered(t, page.s, page.p)))
	}
}

// neverValid is a family whose member payments-api no read has found valid.
func neverValid(t *testing.T) snapshot.Snapshot {
	t.Helper()
	read := shopRead(t)
	read.Members[1].Result.Model = nil
	read.Members[1].Result.Findings = []findings.Finding{{Check: "frontmatter", Level: findings.Fail, Code: "frontmatter", Path: "plan.md", Line: 3, Message: "did not find <expected> key"}, {Check: "index", Level: findings.Warn, Code: "index", Path: "index.md", Message: "the index is stale"}}
	return snapshot.OfFamily(snapshot.Snapshot{}, read, now)
}

// outOfDate is the shop family after a read of payments-api that failed.
func outOfDate(t *testing.T) snapshot.Snapshot {
	t.Helper()
	read := shopRead(t)
	first := snapshot.OfFamily(snapshot.Snapshot{}, read, now.Add(-time.Hour))
	read.Members[1].Result.Model = nil
	read.Members[1].Result.Findings = []findings.Finding{{Level: findings.Fail, Code: "frontmatter", Path: "plan.md", Message: "broken"}}
	return snapshot.OfFamily(first, read, now)
}

func invalidRoadmap(t *testing.T) snapshot.Snapshot {
	t.Helper()
	read := shopRead(t)
	read.Roadmap, read.Findings = nil, []findings.Finding{{Level: findings.Fail, Code: "roadmap", Path: "roadmap.md", Line: 2, Message: "no changes"}}
	return snapshot.OfFamily(snapshot.Snapshot{}, read, now)
}

func outOfDateRoadmap(t *testing.T) snapshot.Snapshot {
	t.Helper()
	read := shopRead(t)
	first := snapshot.OfFamily(snapshot.Snapshot{}, read, now.Add(-2*time.Hour))
	read.Roadmap, read.Findings = nil, []findings.Finding{{Level: findings.Warn, Code: "roadmap", Path: "roadmap.md", Message: "a change names no bundle"}}
	return snapshot.OfFamily(first, read, now)
}

var href = regexp.MustCompile(`(?:href|src)="([^"]*)"`)

// crawl renders the page at the root of the Snapshot and every page that a
// page links, and fails on a link inside the site that leads to no page. A
// link with a query is a view of the flow, and the views multiply: the crawl
// follows the links of a view only when they have no query, and renders the
// views that a view links without following their links. It returns the
// pages by their URL.
func crawl(t *testing.T, s snapshot.Snapshot) map[string]string {
	t.Helper()
	pages := map[string]string{}
	checked := map[string]bool{}
	queue := []string{"/"}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if _, seen := pages[p]; seen {
			continue
		}
		page, found, err := pageAt(s, 7, p)
		if err != nil || !found {
			t.Errorf("%s: found %v, error %v", p, found, err)
			continue
		}
		pages[p] = string(page)
		for _, m := range href.FindAllStringSubmatch(string(page), -1) {
			target, _, _ := strings.Cut(strings.ReplaceAll(m[1], "&amp;", "&"), "#")
			if !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "/_/") || strings.HasPrefix(target, "//") {
				continue
			}
			if !strings.Contains(p, "?") || !strings.Contains(target, "?") {
				queue = append(queue, target)
				continue
			}
			if _, seen := pages[target]; !seen && !checked[target] {
				checked[target] = true
				if _, found, err := pageAt(s, 7, target); err != nil || !found {
					t.Errorf("%s links %s: found %v, error %v", p, target, found, err)
				}
			}
		}
	}
	return pages
}

// No link leads to the page of a path with no page, so the crawl does not
// reach its kind.
func TestEveryLinkOfEveryPageLeadsToAPageAndEveryKindIsRendered(t *testing.T) {
	kinds := map[string]bool{kindOf(screen.Missing{}): true}
	for _, s := range []snapshot.Snapshot{refunds(t), shop(t), neverValid(t), outOfDate(t), credit(t), loyalty(t)} {
		for p := range crawl(t, s) {
			key, _ := keyOf(s, p)
			page, _ := screen.Build(s, key)
			kinds[kindOf(page.Body)] = true
		}
	}
	for name := range templates {
		if !kinds[name] {
			t.Errorf("no page of the fixtures has the kind %s", name)
		}
	}
}

func TestAPathOutsideThePagesIsNotFound(t *testing.T) {
	cases := map[string][]string{
		"lone":   {"", "/decisions", "/index.html", "/decisions/missing-zzz2", "/plan/", "/findings"},
		"family": {"", "/nope/", "/payments-api", "/payments-api/decisions", "/payments-api/plan/"},
		"never":  {"/payments-api/plan", "/payments-api/decisions/"},
	}
	for name, s := range map[string]snapshot.Snapshot{"lone": refunds(t), "family": shop(t), "never": neverValid(t)} {
		for _, p := range cases[name] {
			if html, found, err := pageAt(s, 1, p); found || err != nil || html != nil {
				t.Errorf("%s %q: found %v, error %v", name, p, found, err)
			}
		}
	}
}

func TestAPathWithNoPageIsAPageOfTheViewerWithTheWayBack(t *testing.T) {
	for name, c := range map[string]struct {
		s      snapshot.Snapshot
		member string
		wants  []string
	}{
		"missing":           {refunds(t), "", []string{`<a class="breadcrumb__link" href="/">Overview</a>`, `<a href="/">the overview</a>`, `<nav class="layout__nav sidebar-nav`}},
		"missing-in-member": {shop(t), "payments-api", []string{`<a href="/payments-api/">the overview</a>`}},
		"missing-in-family": {shop(t), "refunds", []string{`<a href="/">the overview</a>`}},
	} {
		html, err := Renderer{}.Missing(c.s, 7, c.member)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		page := string(html)
		golden(t, name, html)
		for _, want := range append(c.wants, `<h1 class="page-head__title">Page not found</h1>`, `<p class="empty-state__title">No page at this address</p>`, `data-version="7"`) {
			if !strings.Contains(page, want) {
				t.Errorf("%s lacks %s", name, want)
			}
		}
		if strings.Contains(page, `aria-current="page"`) {
			t.Errorf("%s marks a page of the navigation as the one shown", name)
		}
	}
}

func TestAKeyThatNamesNoPageOfTheSnapshotIsNotFound(t *testing.T) {
	if html, found, err := (Renderer{}).Page(refunds(t), 1, route.Page{Kind: route.Section, Section: "nope"}); found || err != nil || html != nil {
		t.Errorf("found %v, error %v", found, err)
	}
}

func TestEveryPageLinksTheStylesheetAndTheScriptsAndNamesItsVersion(t *testing.T) {
	page := rendered(t, refunds(t), "/")
	for _, want := range []string{`<html lang="en" data-version="7" data-script-owns="data-theme">`, `<link rel="stylesheet" href="` + siteAssets.style + `">`, `<script src="` + siteAssets.chrome + `"></script>`, `<link rel="modulepreload" href="` + siteAssets.imports[0] + `">`, `<script type="module" src="` + siteAssets.script + `" blocking="render"></script>`, `data-live data-live-events="` + route.EventsURL(7) + `" data-script-owns="hidden children" hidden>`, `<p class="live__status" data-live-status role="status"></p>`, `data-live-show hidden>Show the change</button>`, `data-live-pause data-live-action="pause" data-script-owns="hidden data-live-action" hidden>`, `<span class="live__label" data-live-label data-script-owns="children">Pause live updates</span>`, `<a class="skip-link" href="#main">`, `<main class="layout__main" id="main" tabindex="-1">`, `aria-label="Dark mode" aria-pressed="false" data-mode-switch data-script-owns="aria-pressed">`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}

func TestTheAssetsOfThePagesAreServedUnderTheirDigest(t *testing.T) {
	for _, link := range append([]string{siteAssets.style, siteAssets.chrome, siteAssets.script}, siteAssets.imports...) {
		if _, _, found := (Renderer{}).Asset(strings.TrimPrefix(link, route.Assets)); !found {
			t.Errorf("%s is not an asset", link)
		}
	}
	style, _, _ := (Renderer{}).Asset(strings.TrimPrefix(siteAssets.style, route.Assets))
	digest := path.Dir(strings.TrimPrefix(siteAssets.style, route.Assets))
	for _, font := range regexp.MustCompile(`url\("\./([^"]+)"\)`).FindAllStringSubmatch(string(style), -1) {
		if _, mediaType, found := (Renderer{}).Asset(digest + "/" + font[1]); !found || !strings.HasPrefix(mediaType, "font/") {
			t.Errorf("the font %s of the stylesheet is not served as a font", font[1])
		}
	}
	for _, want := range []string{`[data-theme="dark"]`, "prefers-color-scheme: dark", ":focus-visible", `.dependency-graph__node[data-tone="risk"]`, `.dependency-graph__edge[data-done="true"]`} {
		if !strings.Contains(string(style), want) {
			t.Errorf("the stylesheet lacks %s", want)
		}
	}
	if _, _, found := (Renderer{}).Asset("0000000000000000/style.css"); found {
		t.Error("an asset is served under another digest")
	}
}

func TestEveryStylesheetOfTheAssetsIsABlockOfTheList(t *testing.T) {
	files, err := fs.ReadDir(assets, "assets/css")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{"intro.css": true}
	for _, block := range blocks {
		listed[block+".css"] = true
	}
	for _, file := range files {
		if !listed[file.Name()] {
			t.Errorf("%s is no block of the list, so no page loads it", file.Name())
		}
		delete(listed, file.Name())
	}
	for name := range listed {
		t.Errorf("the list names %s, which the assets do not hold", name)
	}
}

func TestEveryScriptOfTheAssetsIsAModuleOfTheListAndImportsOnlyModulesOfTheList(t *testing.T) {
	listed := map[string]bool{}
	for _, module := range modules {
		listed["assets/js/"+module] = true
	}
	imported := regexp.MustCompile(`(?m)^(?:import|export)\b[^;]*?\bfrom\s+"([^"]+)";`)
	err := fs.WalkDir(assets, "assets/js", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if !listed[name] {
			t.Errorf("%s is no module of the list, so no page can load it", name)
		}
		delete(listed, name)
		body, err := fs.ReadFile(assets, name)
		for _, match := range imported.FindAllStringSubmatch(string(body), -1) {
			if target := path.Join(path.Dir(name), match[1]); !strings.HasPrefix(match[1], ".") || !slices.Contains(modules, strings.TrimPrefix(target, "assets/js/")) {
				t.Errorf("%s imports %s, which is no module of the list by a relative path", name, match[1])
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for name := range listed {
		t.Errorf("the list names %s, which the assets do not hold", name)
	}
	if modules[0] != "main.js" {
		t.Errorf("the first module is %s, and the layout loads the first as the composition root", modules[0])
	}
}

func TestTheAssetsNeedEveryFileTheyAreBuiltFrom(t *testing.T) {
	system := fstest.MapFS{}
	for _, name := range designSystem {
		system["design-system/"+name] = &fstest.MapFile{Data: []byte("a {}\n")}
	}
	system["design-system/"+fontsDir+"/A.woff2"] = &fstest.MapFile{Data: []byte("wOF2")}
	system["design-system/"+fontsDir+"/README.md"] = &fstest.MapFile{Data: []byte("fonts")}
	own := fstest.MapFS{"assets/css/intro.css": {Data: []byte("/* i */\n")}, "assets/chrome.js": {Data: []byte(";")}}
	for _, module := range modules {
		own["assets/js/"+module] = &fstest.MapFile{Data: []byte("export {};\n")}
	}
	for _, block := range blocks {
		own["assets/css/"+block+".css"] = &fstest.MapFile{Data: []byte("b {\n  c: d;\n}\n\ne {}\n")}
	}
	joined := "/* i */\n@layer components {\n" + strings.Repeat("  b {\n    c: d;\n  }\n\n  e {}\n\n", len(blocks)-1) + "  b {\n    c: d;\n  }\n\n  e {}\n}\n"
	set, err := newAssets(system, own)
	if err != nil {
		t.Fatal(err)
	}
	digest := path.Dir(strings.TrimPrefix(set.style, route.Assets))
	if len(set.files) != 3+len(modules) || set.script != route.AssetURL(digest+"/js/main.js") || len(set.imports) != len(modules)-1 || set.files[digest+"/js/core/live.js"].mediaType != "text/javascript; charset=utf-8" || set.files[digest+"/"+fontsDir+"/A.woff2"].mediaType != "font/woff2" || string(set.files[digest+"/style.css"].body) != strings.Repeat("a {}\n", len(designSystem))+joined {
		t.Errorf("the assets are %v", set.files)
	}
	for _, missing := range []struct {
		files fstest.MapFS
		name  string
	}{{system, "design-system/tokens.css"}, {own, "assets/css/intro.css"}, {own, "assets/css/" + blocks[len(blocks)-1] + ".css"}, {own, "assets/chrome.js"}, {own, "assets/js/" + modules[len(modules)-1]}} {
		saved := missing.files[missing.name]
		delete(missing.files, missing.name)
		if _, err := newAssets(system, own); err == nil {
			t.Errorf("assets without %s", missing.name)
		}
		missing.files[missing.name] = saved
	}
	unreadable := fstest.MapFS{"design-system/" + fontsDir + "/B.ttf": {Mode: fs.ModeDir}}
	for name, file := range system {
		unreadable[name] = file
	}
	if _, err := newAssets(unreadable, own); err == nil {
		t.Error("assets with a font that cannot be read")
	}
	defer func() {
		if recover() == nil {
			t.Error("mustAssets let an error pass")
		}
	}()
	mustAssets(assetSet{}, fs.ErrNotExist)
}

var (
	tag     = regexp.MustCompile(`<[a-zA-Z][^>]*>`)
	outward = regexp.MustCompile(`<a href="(https?:|mailto:|//)[^"]*"[^>]*>`)
)

func TestNoBodyRendersRawHTMLOrAScriptAndEveryLinkToAnotherSiteSendsNoReferrer(t *testing.T) {
	for p, page := range crawl(t, refunds(t)) {
		for _, bad := range []string{"<script>", "alert(", "onclick", "onmouseover", "javascript:", "<b>", "<div onclick", "ftp:", "style="} {
			if strings.Contains(page, bad) {
				t.Errorf("%s holds %q", p, bad)
			}
		}
		for _, a := range outward.FindAllString(page, -1) {
			if !strings.Contains(a, ` rel="noreferrer"`) {
				t.Errorf("%s: %s sends a referrer", p, a)
			}
		}
		for _, element := range tag.FindAllString(page, -1) {
			if strings.HasPrefix(element, "<img") && !strings.Contains(element, `src="`+route.Files) {
				t.Errorf("%s: %s is not an image of the bundle", p, element)
			}
		}
	}
}

func TestADiagramIsAnImageOfTheBundleOrTheHintToFetchIt(t *testing.T) {
	r := refunds(t)
	b := r.Bundles[0]
	page := rendered(t, r, "/decisions/hostile-hst2")
	for _, want := range []string{
		`<img src="` + route.FileURL(b.Name, "flow.svg") + `" alt="The flow">`,
		`<span class="lfs-hint">The order: diagram not fetched; run git lfs pull</span>`,
		"The source", "Another site", "A missing diagram",
		`<a href="https://example.com/page" rel="noreferrer">link to another site</a>`,
		`<a href="/plan">link to the plan</a>`,
		`<a href="/research/">the research section</a>`,
		`<a href="/">the index</a>`,
		`<a href="/log/">the log</a>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the hostile decision lacks %s", want)
		}
	}
	for _, gone := range []string{`<img src="` + route.FileURL(b.Name, "flow.puml"), "https://example.com/tracker.png", "missing-x1y2", "other/plan"} {
		if strings.Contains(page, gone) {
			t.Errorf("the hostile decision holds %s", gone)
		}
	}
	diagrams := rendered(t, r, "/diagrams/")
	for _, want := range []string{
		`<img class="diagram-list__image" src="` + route.FileURL(b.Name, "flow.svg") + `" alt="Diagram flow.svg" loading="lazy">`,
		`<p class="diagram-list__caption"><code class="diagram-list__name">order.png</code><span class="diagram-list__hint">diagram not fetched; run git lfs pull</span></p>`,
		`<span class="diagram-list__hint">not an image; download the file to read it</span>`,
		`<a class="diagram-list__download" href="` + route.FileURL(b.Name, "flow.puml") + `" download>Download<span class="visually-hidden"> flow.puml</span></a>`,
	} {
		if !strings.Contains(diagrams, want) {
			t.Errorf("the diagrams page lacks %s", want)
		}
	}
	if strings.Contains(diagrams, route.FileURL(b.Name, "order.png")) {
		t.Error("the diagrams page links a Git LFS pointer")
	}
}

// states are a tree check of the API item in each state that the item page
// tells apart.
var states = []struct {
	name  string
	check *treecheck.Result
}{
	{"matches", &treecheck.Result{State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1"}, Path: "/work/refund-api", At: checked}},
	{"differs", &treecheck.Result{State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2"}, Path: "/work/refund-api", At: checked}},
	{"delivered", &treecheck.Result{State: treecheck.Delivered, Current: progress.Current{Target: progress.Change, Method: workflow.HashGit, Hash: "c3c3c3c3"}, Revision: "e5e5e5e5e5e5", At: checked}},
	{"not-provable", &treecheck.Result{State: treecheck.NotProvable, Reason: "no revision on the main line has the change hash", At: checked}},
	{"never-checked", nil},
}

var treeCheck = regexp.MustCompile(`(?s)<div class="status-panel__check">.*?</div>\n</section>`)

func TestEachItemPageShowsItsTreeCheckWithTheTimeAndOffersANewCheck(t *testing.T) {
	var all bytes.Buffer
	for _, state := range states {
		read := readOf(t, "plans/order-refunds", "", files(t))
		read.Checks = checks()
		delete(read.Checks, "work/refund-api-k3ne")
		if state.check != nil {
			read.Checks["work/refund-api-k3ne"] = *state.check
		}
		page := rendered(t, snapshot.OfBundle(snapshot.Snapshot{}, read, now), "/work/refund-api-k3ne")
		check := treeCheck.FindString(page)
		when := `checked <time datetime="2026-11-20T11:15:00Z" title="2026-11-20 11:15 UTC" data-time="age" data-script-owns="title children">45 minutes ago</time>`
		if state.check == nil {
			when = "never checked"
		}
		for _, want := range []string{when, `<a class="button button--secondary button--sm" href="/_/check?bundle=&amp;item=work%2Frefund-api-k3ne&amp;return=%2Fwork%2Frefund-api-k3ne">Check now</a>`} {
			if !strings.Contains(check, want) {
				t.Errorf("%s: the tree check lacks %s:\n%s", state.name, want, check)
			}
		}
		all.WriteString("<!-- " + state.name + " -->\n" + check + "\n")
	}
	golden(t, "tree-checks", all.Bytes())
}

func TestTheValidationPageChecksEveryItemAndEachItemAndReturnsToIt(t *testing.T) {
	page := rendered(t, shop(t), "/payments-api/verdicts/")
	if want := `href="/_/check?bundle=payments-api&amp;return=%2Fpayments-api%2Fverdicts%2F">Check every work item now</a>`; !strings.Contains(page, want) {
		t.Errorf("the validation page lacks %s", want)
	}
	checked := rendered(t, refunds(t), "/verdicts/")
	if want := `<a class="work-list__action" href="/_/check?bundle=&amp;item=work%2Frefund-api-k3ne&amp;return=%2Fverdicts%2F">Check now<span class="visually-hidden"> Refund API</span></a>`; !strings.Contains(checked, want) {
		t.Errorf("the checked validation page lacks %s", want)
	}
}

func TestAPageOfAnOutOfDateBundleShowsTheBannerAndAFamilyLinksItsChanges(t *testing.T) {
	page := rendered(t, outOfDate(t), "/payments-api/")
	for _, want := range []string{`<div class="notice" data-tone="error" data-out-of-date data-announce="The bundle is out of date.">`, "The bundle is out of date since", "the latest read has 1 finding", `<a href="/payments-api/findings/">See the findings</a>`, `<a class="breadcrumb__link" href="/">Shop</a>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if family := rendered(t, shop(t), "/"); !strings.Contains(family, `<a href="/payments-api/">Payments API</a>`) {
		t.Error("the family page does not link its changes")
	}
}

func TestARunInProgressIsShownOnEveryPageOfTheBundle(t *testing.T) {
	s := refunds(t)
	s.Bundles[0].RunChange = time.Date(2026, time.November, 20, 12, 0, 0, 0, time.UTC)
	if page := rendered(t, s, "/log/"); !strings.Contains(page, "<div class=\"notice\" data-tone=\"info\" data-announce=\"A run is writing to this bundle now.\">\n<p class=\"notice__body\">A run is writing to this bundle now.</p>") {
		t.Error("the page does not show the run")
	}
}

// TestAnAcceptedCriterionShowsAsAcceptedBesideItsFailedResult renders the
// pages of store-credit: c2 fails and a decision accepts it, and c3 is blocked
// and the decision that accepted it is deprecated. The row of each of the two
// criteria on the pages of the work item and of the verdict says why in a
// fact, and the row of the work item is open.
func TestAnAcceptedCriterionShowsAsAcceptedBesideItsFailedResult(t *testing.T) {
	s := credit(t)
	accepted := `<span class="result__word badge badge--green">accepted</span>`
	blocked := `<span class="result__word badge badge--red">blocked</span>`
	for name, p := range map[string]string{
		"accepting-decision":   "/decisions/credit-latency-kept-k4wd",
		"withdrawn-acceptance": "/decisions/credit-latency-first-m2qd",
	} {
		page := rendered(t, s, p)
		golden(t, name, []byte(page))
		if !strings.Contains(page, accepted) || name != "accepting-decision" && !strings.Contains(page, blocked) {
			t.Errorf("%s: c2 is not shown as accepted, or c3 not as blocked", name)
		}
	}
	for name, p := range map[string]string{
		"accepted-work-item": "/work/credit-api-c5rt",
		"accepted-verdict":   "/verdicts/credit-api-c5rt",
	} {
		page := rendered(t, s, p)
		golden(t, name, []byte(page))
		for _, want := range []string{
			`<li class="criteria__item" id="criterion-c2" data-result="accepted">`,
			`<span class="criteria__result"><span class="badge badge--green">accepted</span></span><code class="criteria__id">c2</code>`,
			`<dt class="criteria__term">Acceptance</dt><dd class="criteria__value">The verdict gives fail. <a href="/decisions/credit-latency-kept-k4wd">`,
			` accepts this result, so the item does not count as failing. The acceptance by <a href="/decisions/credit-latency-first-m2qd">`,
			`<li class="criteria__item" id="criterion-c3" data-result="blocked">`,
			`<span class="criteria__result"><span class="badge badge--red">blocked</span></span><code class="criteria__id">c3</code>`,
			`<dt class="criteria__term">Acceptance</dt><dd class="criteria__value">The acceptance by <a href="/decisions/credit-latency-first-m2qd">`,
			`<span class="result-pips__pip" data-result="accepted"></span><span class="result-pips__pip" data-result="blocked"></span>`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s lacks %s", name, want)
			}
		}
		if folded := len(regexp.MustCompile(`<details class="criteria__fold" id="criterion-[a-z0-9-]+-facts" open>`).FindAllString(page, -1)); (name == "accepted-work-item") != (folded == 2) {
			t.Errorf("%s has %d open rows", name, folded)
		}
	}
}

func TestEachToneHasTheClassOfItsBadgeAndItsNotice(t *testing.T) {
	for tone, want := range map[screen.Tone][2]string{
		screen.Neutral:   {"badge", ""},
		screen.Positive:  {"badge badge--green", "success"},
		screen.Attention: {"badge badge--blue", "info"},
		screen.Risk:      {"badge badge--red", "error"},
	} {
		if got := [2]string{badge(tone), notice(tone)}; got != want {
			t.Errorf("%s: %v, want %v", tone, got, want)
		}
	}
}

func TestAListOfWordsGetsASpaceBetweenWordsButNotBeforePunctuation(t *testing.T) {
	got := spaced([]screen.Value{{Text: "Waits on "}, {Text: "Refund API"}, {Text: ", "}, {Text: "Refund email"}, {Text: "."}, {Text: ""}, {Text: "next"}})
	var spaces []bool
	for _, p := range got {
		spaces = append(spaces, p.Space)
	}
	if want := []bool{false, false, false, false, false, true, true}; !reflect.DeepEqual(spaces, want) {
		t.Errorf("spaces %v, want %v", spaces, want)
	}
}
