//go:build integration
// +build integration

package integration

import (
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// pagePolicy is the Content-Security-Policy that every page must carry: no
// inline script or style, nothing from another site, no form and no frame.
const pagePolicy = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// pageLink is a link of a page to another page of the viewer; the routes of
// the viewer itself under /_/ are not pages.
var pageLink = regexp.MustCompile(`href="(/[^"#?]*)"`)

func fixturePlans(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "internal", "workflow", "workflowtest", "testdata", "plans"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// repositoryTargets lists every bundle and every family that the repository
// holds, relative to its root. A bundle is a directory with a log directory,
// which every step of the workflow skills writes, and a family is the parent
// of a bundle that holds a roadmap.md; the bundles of a family are read
// through the family. git lists the tracked files and the untracked files it
// does not ignore, so that an ignored directory, such as the results of an
// evaluation run, is not a target.
func repositoryTargets(t *testing.T, root string) []string {
	t.Helper()
	output, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	targets := map[string]bool{}
	for _, file := range strings.Split(string(output), "\x00") {
		dir := path.Dir(file)
		if path.Base(dir) != "log" {
			continue
		}
		bundle := path.Dir(dir)
		if family := path.Dir(bundle); fileExists(filepath.Join(root, family, "roadmap.md")) {
			targets[family] = true
		} else {
			targets[bundle] = true
		}
	}
	var out []string
	for target := range targets {
		out = append(out, target)
	}
	sort.Strings(out)
	return out
}

func fileExists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

// concepts lists the page path of every document of the bundle at dir below
// the base: every Markdown file but the generated indexes and log.
func concepts(t *testing.T, dir, base string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(p) != ".md" {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if path.Base(rel) == "index.md" || rel == "log.md" {
			return nil
		}
		out = append(out, base+"/"+strings.TrimSuffix(rel, ".md"))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// crawl requests every page that the pages of the viewer link, from the
// root, and checks that each answers 200 with the policy of a page. It
// returns the paths it reached.
func crawl(t *testing.T, client *http.Client, v viewer) map[string]bool {
	t.Helper()
	reached := map[string]bool{"/": true}
	queue := []string{"/"}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		response := send(t, client, http.MethodGet, v.base+p, nil)
		if response.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d\n%s", p, response.StatusCode, v.log)
			continue
		}
		if got := response.Header.Get("Content-Security-Policy"); got != pagePolicy {
			t.Errorf("%s: Content-Security-Policy %q", p, got)
		}
		if got := response.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Errorf("%s: Content-Type %q", p, got)
		}
		for _, m := range pageLink.FindAllStringSubmatch(body(response), -1) {
			if next := m[1]; !strings.HasPrefix(next, "/_/") && !reached[next] {
				reached[next] = true
				queue = append(queue, next)
			}
		}
	}
	return reached
}

// mustBeValid names the bundles of the repository that the crawl must read
// as valid: the plan of the viewer, the fixtures of its success criteria and
// every member of both fixture families.
var mustBeValid = []string{
	"plans/workflow-view",
	"packages/runtime/plugin/plugin-workflow/examples/saved-searches",
	"packages/tooling/cli/agent-track-go/internal/workflow/workflowtest/testdata/plans/order-refunds",
	"packages/tooling/cli/agent-track-go/internal/workflow/workflowtest/testdata/plans/shop/checkout-ui",
	"packages/tooling/cli/agent-track-go/internal/workflow/workflowtest/testdata/plans/shop/payments-api",
	"packages/runtime/plugin/plugin-workflow/skills/recording-handoff/evals/files/a-new-change-joins-the-family-roadmap/plans/transit-fares/fare-capping",
	"packages/runtime/plugin/plugin-workflow/skills/recording-handoff/evals/files/a-new-change-joins-the-family-roadmap/plans/transit-fares/rider-refunds",
	"packages/runtime/plugin/plugin-workflow/skills/recording-handoff/evals/files/a-new-change-joins-the-family-roadmap/plans/transit-fares/zone-pricing",
}

func TestEveryDocumentOfEveryBundleHasALinkedPageWithThePolicyOfAPage(t *testing.T) {
	root := repositoryRoot(t)
	valid := map[string]bool{}
	for _, target := range repositoryTargets(t, root) {
		dir := filepath.Join(root, filepath.FromSlash(target))
		t.Run(target, func(t *testing.T) {
			v := startViewer(t, dir)
			client := browser(t)
			admit(t, client, v)
			members := map[string]string{target: ""}
			if fileExists(filepath.Join(dir, "roadmap.md")) {
				members = map[string]string{}
				entries, _ := os.ReadDir(dir)
				for _, m := range entries {
					if m.IsDir() {
						members[path.Join(target, m.Name())] = "/" + m.Name()
					}
				}
			}
			reached := crawl(t, client, v)
			for member, base := range members {
				overview := body(send(t, client, http.MethodGet, v.base+base+"/", nil))
				if strings.Contains(overview, `<h1 class="page-head__title">Findings of `) {
					t.Logf("%s has no valid read, so it has only its findings page", member)
					continue
				}
				valid[member] = true
				for _, p := range concepts(t, filepath.Join(root, filepath.FromSlash(member)), base) {
					if !reached[p] {
						t.Errorf("no page links the document page %s", p)
					}
				}
			}
		})
	}
	for _, member := range mustBeValid {
		if !valid[member] {
			t.Errorf("%s has no valid read", member)
		}
	}
	t.Logf("crawled %d valid bundles", len(valid))
}

func TestABundleThatWasNeverValidHasOnlyItsFindingsPage(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "order-refunds")
	if err := os.CopyFS(bundle, os.DirFS(filepath.Join(fixturePlans(t), "order-refunds"))); err != nil {
		t.Fatal(err)
	}
	plan, err := os.ReadFile(filepath.Join(bundle, "plan.md"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(bundle, "plan.md"), strings.Replace(string(plan), "title:", "title: [unclosed", 1), 0o644)
	v := startViewer(t, bundle)
	client := browser(t)
	admit(t, client, v)
	for p, status := range map[string]int{"/": http.StatusOK, "/findings/": http.StatusOK, "/plan": http.StatusNotFound, "/decisions/": http.StatusNotFound} {
		response := send(t, client, http.MethodGet, v.base+p, nil)
		if response.StatusCode != status {
			t.Errorf("%s: status %d, want %d", p, response.StatusCode, status)
		}
		if status == http.StatusOK {
			page := body(response)
			if !strings.Contains(page, `<h1 class="page-head__title">Findings of `) || !strings.Contains(page, "<code>plan.md</code>") {
				t.Errorf("%s is not the findings page:\n%s", p, page)
			}
			if got := response.Header.Get("Content-Security-Policy"); got != pagePolicy {
				t.Errorf("%s: Content-Security-Policy %q", p, got)
			}
		}
	}
	link := regexp.MustCompile(`<link rel="stylesheet" href="([^"]+)">`).FindStringSubmatch(body(send(t, client, http.MethodGet, v.base+"/", nil)))
	if link == nil {
		t.Fatal("the findings page links no stylesheet")
	}
	style := send(t, client, http.MethodGet, v.base+link[1], nil)
	if style.StatusCode != http.StatusOK || style.Header.Get("Content-Type") != "text/css; charset=utf-8" || !strings.Contains(style.Header.Get("Cache-Control"), "immutable") {
		t.Errorf("the stylesheet: status %d, headers %v", style.StatusCode, style.Header)
	}
}
