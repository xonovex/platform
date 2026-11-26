//go:build integration
// +build integration

package integration

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// pagePolicy is the Content-Security-Policy that every page must carry: no
// inline script or style, nothing from another site, no form and no frame.
const pagePolicy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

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

func repositoryPlans(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "..", "plans"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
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

func TestEveryDocumentOfEveryBundleHasALinkedPageWithThePolicyOfAPage(t *testing.T) {
	repository, err := os.ReadDir(repositoryPlans(t))
	if err != nil {
		t.Fatal(err)
	}
	var targets []string
	for _, entry := range repository {
		if entry.IsDir() {
			targets = append(targets, filepath.Join(repositoryPlans(t), entry.Name()))
		}
	}
	targets = append(targets, filepath.Join(fixturePlans(t), "order-refunds"), filepath.Join(fixturePlans(t), "shop"))
	valid := 0
	for _, dir := range targets {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			v := startViewer(t, dir)
			client := browser(t)
			admit(t, client, v)
			bases := map[string]string{dir: ""}
			if _, err := os.Stat(filepath.Join(dir, "roadmap.md")); err == nil {
				bases = map[string]string{}
				members, _ := os.ReadDir(dir)
				for _, m := range members {
					if m.IsDir() {
						bases[filepath.Join(dir, m.Name())] = "/" + m.Name()
					}
				}
			}
			reached := crawl(t, client, v)
			for member, base := range bases {
				overview := body(send(t, client, http.MethodGet, v.base+base+"/", nil))
				if strings.Contains(overview, "<h1>Findings of ") {
					t.Logf("%s has no valid read, so it has only its findings page", member)
					continue
				}
				valid++
				for _, p := range concepts(t, member, base) {
					if !reached[p] {
						t.Errorf("no page links the document page %s", p)
					}
				}
			}
		})
	}
	if valid < 4 {
		t.Errorf("only %d bundles have a valid read; a bundle of the repository plans, order-refunds and both members of shop must", valid)
	}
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
			if !strings.Contains(page, "<h1>Findings of ") || !strings.Contains(page, "<code>plan.md</code>") {
				t.Errorf("%s is not the findings page:\n%s", p, page)
			}
			if got := response.Header.Get("Content-Security-Policy"); got != pagePolicy {
				t.Errorf("%s: Content-Security-Policy %q", p, got)
			}
		}
	}
	style := send(t, client, http.MethodGet, v.base+"/_/style.css", nil)
	if style.StatusCode != http.StatusOK || style.Header.Get("Content-Type") != "text/css; charset=utf-8" {
		t.Errorf("the stylesheet: status %d, headers %v", style.StatusCode, style.Header)
	}
}
