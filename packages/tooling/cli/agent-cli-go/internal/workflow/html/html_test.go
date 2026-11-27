package html

import (
	"bytes"
	"embed"
	"flag"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/treecheck"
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

// pageAt parses the URL path as the server does and renders its page.
func pageAt(s snapshot.Snapshot, version uint64, p string) ([]byte, bool, error) {
	key, found := route.Parse(p, s.Family != nil)
	if !found {
		return nil, false, nil
	}
	return Renderer{}.Page(s, version, key)
}

func render(t *testing.T, s snapshot.Snapshot, p string) string {
	t.Helper()
	html, found, err := pageAt(s, 7, p)
	if err != nil || !found {
		t.Fatalf("%s: found %v, error %v", p, found, err)
	}
	return string(html)
}

func TestTheGoldenPagesOfTheBundleAndTheFamily(t *testing.T) {
	r, f := refunds(t), shop(t)
	for name, page := range map[string]struct {
		s snapshot.Snapshot
		p string
	}{
		"overview":          {r, "/"},
		"research":          {r, "/research/"},
		"decisions":         {r, "/decisions/"},
		"critiques":         {r, "/critiques/"},
		"work":              {r, "/work/"},
		"validation":        {r, "/verdicts/"},
		"delivery":          {r, "/deliveries/"},
		"log":               {r, "/log/"},
		"diagrams":          {r, "/diagrams/"},
		"findings":          {r, "/findings/"},
		"plan":              {r, "/plan"},
		"close-out":         {r, "/close-out"},
		"hostile-decision":  {r, "/decisions/hostile-hst2"},
		"work-item":         {r, "/work/refund-api-k3ne"},
		"work-package":      {r, "/work/refund-bundle-p4kg"},
		"commit-message":    {r, "/deliveries/refund-api-k3ne/commit-message"},
		"extension":         {r, "/notes/idea"},
		"family":            {f, "/"},
		"member-overview":   {f, "/checkout-ui/"},
		"never-valid":       {neverValid(t), "/payments-api/"},
		"invalid-member":    {neverValid(t), "/"},
		"out-of-date-plan":  {outOfDate(t), "/payments-api/plan"},
		"invalid-roadmap":   {invalidRoadmap(t), "/"},
		"out-of-date-roads": {outOfDateRoadmap(t), "/"},
	} {
		golden(t, name, []byte(render(t, page.s, page.p)))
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

// documentPaths are the page of every document of every bundle of the
// Snapshot.
func documentPaths(s snapshot.Snapshot) []string {
	var out []string
	for _, b := range siteOf(s, 1).bundles {
		for id := range b.documents {
			out = append(out, b.documentURL(id))
		}
		out = append(out, b.overviewURL())
		if b.View != nil {
			for _, sec := range sections {
				out = append(out, b.sectionURL(sec))
			}
		}
	}
	return out
}

func TestEveryDocumentAndSectionOfEveryBundleHasAPage(t *testing.T) {
	for _, s := range []snapshot.Snapshot{refunds(t), shop(t), neverValid(t), outOfDate(t)} {
		paths := documentPaths(s)
		if len(paths) < 10 {
			t.Fatalf("only %d pages", len(paths))
		}
		for _, p := range paths {
			render(t, s, p)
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

func TestAKeyThatNamesNoPageOfTheSnapshotIsNotFound(t *testing.T) {
	for _, key := range []route.Page{{Kind: route.Family}, {Kind: route.Section, Section: "nope"}, {}} {
		if html, found, err := (Renderer{}).Page(refunds(t), 1, key); found || err != nil || html != nil {
			t.Errorf("%v: found %v, error %v", key, found, err)
		}
	}
}

func TestEveryPageLinksTheStylesheetAndTheScriptsAndNamesItsVersion(t *testing.T) {
	page := render(t, refunds(t), "/")
	for _, want := range []string{`<html lang="en" data-version="7">`, `<link rel="stylesheet" href="` + siteAssets.style + `">`, `<script src="` + siteAssets.chrome + `"></script>`, `<script src="` + route.Script + `" defer></script>`, `<a class="skip-link" href="#main">`, `<main class="layout__content" id="main" tabindex="-1">`, `data-live hidden`, `aria-label="Dark mode" aria-pressed="false" data-mode-switch`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}

func TestTheAssetsOfThePagesAreServedUnderTheirDigest(t *testing.T) {
	for _, link := range []string{siteAssets.style, siteAssets.chrome} {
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
	for _, want := range []string{`[data-theme="dark"]`, "prefers-color-scheme: dark", ":focus-visible", ".dependency-graph__node--risk"} {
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

func TestTheAssetsNeedEveryFileTheyAreBuiltFrom(t *testing.T) {
	system := fstest.MapFS{}
	for _, name := range designSystem {
		system["design-system/"+name] = &fstest.MapFile{Data: []byte("a {}\n")}
	}
	system["design-system/"+fontsDir+"/A.woff2"] = &fstest.MapFile{Data: []byte("wOF2")}
	system["design-system/"+fontsDir+"/README.md"] = &fstest.MapFile{Data: []byte("fonts")}
	own := fstest.MapFS{"assets/css/intro.css": {Data: []byte("/* i */\n")}, "assets/chrome.js": {Data: []byte(";")}}
	for _, block := range blocks {
		own["assets/css/"+block+".css"] = &fstest.MapFile{Data: []byte("b {\n  c: d;\n}\n\ne {}\n")}
	}
	joined := "/* i */\n@layer components {\n" + strings.Repeat("  b {\n    c: d;\n  }\n\n  e {}\n\n", len(blocks)-1) + "  b {\n    c: d;\n  }\n\n  e {}\n}\n"
	set, err := newAssets(system, own)
	if err != nil {
		t.Fatal(err)
	}
	digest := path.Dir(strings.TrimPrefix(set.style, route.Assets))
	if len(set.files) != 3 || set.files[digest+"/"+fontsDir+"/A.woff2"].mediaType != "font/woff2" || string(set.files[digest+"/style.css"].body) != strings.Repeat("a {}\n", len(designSystem))+joined {
		t.Errorf("the assets are %v", set.files)
	}
	for _, missing := range []struct {
		files fstest.MapFS
		name  string
	}{{system, "design-system/tokens.css"}, {own, "assets/css/intro.css"}, {own, "assets/css/" + blocks[len(blocks)-1] + ".css"}, {own, "assets/chrome.js"}} {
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
	r := refunds(t)
	for _, p := range documentPaths(r) {
		page := render(t, r, p)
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
	page := render(t, r, "/decisions/hostile-hst2")
	for _, want := range []string{
		`<img src="` + route.FileURL(b.Name, "flow.svg") + `" alt="The flow">`,
		`<span class="lfs-hint">The order: ` + "diagram not fetched; run git lfs pull" + `</span>`,
		"The source", "Another site", "A missing diagram",
		`<a href="https://example.com/page" rel="noreferrer">link to another site</a>`,
		`<a href="/plan">link to the plan</a>`,
		`<a href="/research/">the research section</a>`,
		`<a href="#section-reason">a heading</a>`,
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
	diagrams := render(t, r, "/diagrams/")
	for _, want := range []string{`<img class="diagram-list__image" src="` + route.FileURL(b.Name, "flow.svg") + `" alt="Diagram flow.svg">`, `<div class="notice" data-tone="info"><p class="notice__body">order.png: diagram not fetched; run git lfs pull</p></div>`, `<a href="` + route.FileURL(b.Name, "flow.puml") + `">Download flow.puml</a>`} {
		if !strings.Contains(diagrams, want) {
			t.Errorf("the diagrams page lacks %s", want)
		}
	}
	if strings.Contains(diagrams, route.FileURL(b.Name, "order.png")) {
		t.Error("the diagrams page links a Git LFS pointer")
	}
}

// states are a tree check of the API item in each state that the item page
// tells apart, with the word it shows.
var states = []struct {
	name, word string
	check      *treecheck.Result
}{
	{"matches", "matches", &treecheck.Result{State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1"}, Path: "/work/refund-api", At: checked}},
	{"differs", "differs", &treecheck.Result{State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2"}, Path: "/work/refund-api", At: checked}},
	{"delivered", "delivered in a commit", &treecheck.Result{State: treecheck.Delivered, Current: progress.Current{Target: progress.Change, Method: workflow.HashGit, Hash: "c3c3c3c3"}, Revision: "e5e5e5e5e5e5", At: checked}},
	{"not-provable", "not provable", &treecheck.Result{State: treecheck.NotProvable, Reason: "no revision on the main line has the change hash", At: checked}},
	{"not-checkable", "not checkable", &treecheck.Result{State: treecheck.NotCheckable, Current: progress.Current{Method: workflow.HashNone}, At: checked}},
	{"elsewhere", "worktree elsewhere", &treecheck.Result{State: treecheck.Elsewhere, Path: "/work/moved", Reason: "the branch is checked out at another path", At: checked}},
	{"not-checked", "not checked", &treecheck.Result{State: treecheck.NotChecked, Reason: "no adapter serves the method git", At: checked}},
	{"never-checked", "not checked", nil},
}

var treeCheck = regexp.MustCompile(`(?s)<section class="page-section" aria-labelledby="tree-check">.*?</section>`)

func TestEachItemPageShowsItsTreeCheckWithTheTimeAndOffersANewCheck(t *testing.T) {
	var all bytes.Buffer
	for _, state := range states {
		read := readOf(t, "plans/order-refunds", "", files(t))
		read.Checks = checks()
		delete(read.Checks, "work/refund-api-k3ne")
		if state.check != nil {
			read.Checks["work/refund-api-k3ne"] = *state.check
		}
		page := render(t, snapshot.OfBundle(snapshot.Snapshot{}, read, now), "/work/refund-api-k3ne")
		section := treeCheck.FindString(page)
		when := `<time datetime="2026-11-20T11:15:00Z">2026-11-20 11:15 UTC</time> (45 minutes ago)`
		if state.check == nil {
			when = "never"
		}
		for _, want := range []string{`<dt class="facts__term">Result</dt><dd class="facts__detail"><span class="badge`, ">" + state.word + "</span>", `<dt class="facts__term">Checked</dt><dd class="facts__detail">` + when + "</dd>", `<a class="button button--secondary button--sm" href="/_/check?bundle=&amp;item=work%2Frefund-api-k3ne&amp;return=%2Fwork%2Frefund-api-k3ne">Check the work of this item now</a>`} {
			if !strings.Contains(section, want) {
				t.Errorf("%s: the tree check lacks %s:\n%s", state.name, want, section)
			}
		}
		all.WriteString("<!-- " + state.name + " -->\n" + section + "\n")
	}
	golden(t, "tree-checks", all.Bytes())
}

func TestTheValidationPageChecksEveryItemAndEachItemAndReturnsToIt(t *testing.T) {
	page := render(t, shop(t), "/payments-api/verdicts/")
	for _, want := range []string{
		`<a href="/_/check?bundle=payments-api&amp;return=%2Fpayments-api%2Fverdicts%2F">Check every work item now</a>`,
		`<a href="/_/check?bundle=payments-api&amp;item=work%2Fcharge-k3ne&amp;return=%2Fpayments-api%2Fverdicts%2F">Check work/charge-k3ne</a>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the validation page lacks %s:\n%s", want, page)
		}
	}
}

func TestAPageOfAnOutOfDateBundleShowsTheBannerAndAFamilyLinksItsChanges(t *testing.T) {
	page := render(t, outOfDate(t), "/payments-api/")
	for _, want := range []string{`<div class="notice" data-tone="info" role="status" data-out-of-date>`, "It is out of date since", "the latest read has 1 finding", `<a href="/payments-api/findings/">See the findings</a>`, `<a href="/">Family plans/shop</a>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	family := render(t, shop(t), "/")
	if !strings.Contains(family, `<a href="/payments-api/">payments-api</a>`) {
		t.Errorf("the family page does not link its changes:\n%s", family)
	}
}

func TestAFamilyLinksAChangeOfItsRoadmapThatHasNoBundleByName(t *testing.T) {
	read := shopRead(t)
	read.Roadmap.Changes = append(read.Roadmap.Changes, workflow.RoadmapChange{Bundle: "checkout-ui", DependsOn: []string{"refunds"}})
	read.Roadmap.Changes[1].DependsOn = append(read.Roadmap.Changes[1].DependsOn, "refunds")
	page := render(t, snapshot.OfFamily(snapshot.Snapshot{}, read, now), "/")
	if !strings.Contains(page, "<code>refunds</code>") {
		t.Errorf("the family page lacks the change without a bundle:\n%s", page)
	}
}

func TestARunInProgressIsShownOnEveryPageOfTheBundle(t *testing.T) {
	s := refunds(t)
	s.Bundles[0].RunChange = time.Date(2026, time.November, 20, 12, 0, 0, 0, time.UTC)
	if page := render(t, s, "/log/"); !strings.Contains(page, "<div class=\"notice\" data-tone=\"info\" role=\"status\">\n<p class=\"notice__body\">A run is writing to this bundle now.</p>") {
		t.Errorf("the page does not show the run:\n%s", page)
	}
}

// TestAnAcceptedCriterionShowsAsAcceptedBesideItsFailedResult renders the
// pages of store-credit: c2 fails and a decision accepts it, and c3 is blocked
// and the decision that accepted it is deprecated.
func TestAnAcceptedCriterionShowsAsAcceptedBesideItsFailedResult(t *testing.T) {
	s := credit(t)
	accepted := `<span class="badge badge--red">fail</span>, <span class="badge">accepted</span>, <a href="/decisions/credit-latency-kept-k4wd">The slow credit API ships as it is</a>`
	blocked := `<span class="badge badge--red">blocked</span></td>`
	for name, p := range map[string]string{
		"accepted-work-item":   "/work/credit-api-c5rt",
		"accepted-verdict":     "/verdicts/credit-api-c5rt",
		"accepting-decision":   "/decisions/credit-latency-kept-k4wd",
		"withdrawn-acceptance": "/decisions/credit-latency-first-m2qd",
	} {
		page := render(t, s, p)
		golden(t, name, []byte(page))
		if name == "accepted-work-item" || name == "accepted-verdict" {
			if !strings.Contains(page, accepted) || !strings.Contains(page, blocked) {
				t.Errorf("%s: c2 is not shown as accepted beside its failure, or c3 is", name)
			}
		}
	}
}
