// Package pages renders the pages of the workflow viewer from a Snapshot
// through html/template. It reads nothing and serves nothing: the server hands
// it each Snapshot and writes the HTML it returns. A bundle gets an overview,
// a page for each type of document, a page for each document and a page of
// its findings; a family gets a page that follows its roadmap. A bundle that
// no read has found valid has only its findings page, and one that is out of
// date shows its last valid read under a banner.
package pages

import (
	"bytes"
	"embed"
	"html/template"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/serve"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

//go:embed assets
var assets embed.FS

var functions = template.FuncMap{
	"rfc3339": func(t time.Time) string { return t.UTC().Format(time.RFC3339) },
	"clock":   func(t time.Time) string { return t.UTC().Format("2006-01-02 15:04 UTC") },
}

// templates holds one template set for each kind of page: the layout and the
// partials with the main part of that page.
var templates = map[string]*template.Template{}

func init() {
	for _, name := range []string{"overview", "family", "section", "document"} {
		set := template.New(name).Funcs(functions)
		templates[name] = template.Must(set.ParseFS(assets, "assets/layout.tmpl", "assets/partials.tmpl", "assets/"+name+".tmpl"))
	}
}

// Renderer renders the pages of the viewer.
type Renderer struct{}

// Stylesheet implements serve.Pages.
func (Renderer) Stylesheet() []byte {
	// The file is part of the binary, so reading it cannot fail.
	style, _ := assets.ReadFile("assets/style.css")
	return style
}

// Page implements serve.Pages: the page at the URL path of the Snapshot, as
// the URL scheme of the section type lays them out.
func (Renderer) Page(s snapshot.Snapshot, version uint64, path string) ([]byte, bool, error) {
	pg, found := siteOf(s, version).route(path)
	if !found {
		return nil, false, nil
	}
	var out bytes.Buffer
	err := templates[pg.template].ExecuteTemplate(&out, "layout", pg.frame)
	return out.Bytes(), err == nil, err
}

// page is a page before its template runs.
type page struct {
	template string
	frame    frame
}

// frame is what every page shows around its main part.
type frame struct {
	Title   string
	Site    string
	Version uint64
	Script  string
	Style   string
	Nav     []navigation
	Crumbs  []value
	Banner  *banner
	Running bool
	Read    value
	Main    any
}

type navigation struct {
	Text    string
	URL     string
	Current bool
}

// banner marks a page of a bundle whose latest read failed.
type banner struct {
	Bundle   string
	Since    value
	Findings string
	URL      string
}

// content is the main part of a page with its title and template.
type content struct {
	title    string
	template string
	main     any
}

func (s site) frame(c content) page {
	return page{template: c.template, frame: frame{Title: c.title, Site: s.snapshot.Path, Version: s.version, Script: serve.ScriptPath, Style: serve.StylePath, Read: instant(s.snapshot.At, s.snapshot.At), Main: c.main}}
}

// route finds the page at the path: the family page at the root of a family,
// and otherwise a page of the bundle the path names.
func (s site) route(p string) (page, bool) {
	if s.snapshot.Family == nil {
		return s.bundlePage(s.bundles[0], p)
	}
	if p == "/" {
		return s.frame(s.familyPage()), true
	}
	name, rest, _ := strings.Cut(strings.TrimPrefix(p, "/"), "/")
	b, found := s.member(name)
	if !found || !strings.HasPrefix(p, "/"+name+"/") {
		return page{}, false
	}
	return s.bundlePage(b, "/"+rest)
}

// bundlePage finds the page of the bundle at the path below its base. A
// bundle without a valid read shows its findings at its overview too.
func (s site) bundlePage(b *bundle, p string) (page, bool) {
	switch {
	case p == "/"+findingsSection.slug+"/", b.View == nil && p == "/":
		return s.within(b, findingsSection, nil, findingsPage(b)), true
	case b.View == nil:
		return page{}, false
	case p == "/":
		return s.within(b, nil, nil, s.overview(b)), true
	}
	for _, sec := range sections {
		if p == "/"+sec.slug+"/" {
			return s.within(b, sec, nil, s.sectionPage(b, sec)), true
		}
	}
	if d, found := b.documents[workflow.ConceptID(strings.TrimPrefix(p, "/"))]; found {
		return s.within(b, d.home, &d, s.documentPage(b, d)), true
	}
	return page{}, false
}

// within puts the content of a page of the bundle in its frame: the
// navigation of the bundle, the breadcrumb from the family or the overview
// down to the section of a document, and the banner of a bundle that is out
// of date.
func (s site) within(b *bundle, sec *section, d *document, c content) page {
	pg := s.frame(c)
	f := &pg.frame
	f.Nav = navigationOf(b, sec, d)
	if s.snapshot.Family != nil {
		f.Crumbs = append(f.Crumbs, link("Family "+s.snapshot.Path, "/"))
	}
	if b.View != nil && (sec != nil || d != nil) {
		f.Crumbs = append(f.Crumbs, link("Overview of "+b.Path, b.overviewURL()))
	}
	if sec != nil && d != nil {
		f.Crumbs = append(f.Crumbs, link(sec.label, b.sectionURL(sec)))
	}
	if b.State() == snapshot.OutOfDate {
		f.Banner = &banner{Bundle: b.Path, Since: instant(b.OutOfDateSince, s.snapshot.At), Findings: count(len(b.Findings), "finding", "findings"), URL: b.sectionURL(findingsSection)}
	}
	f.Running = b.RunInProgress()
	return pg
}

// navigationOf lists the pages of a bundle: its overview, its plan and
// close-out where it has them, and its sections; only the findings while no
// read has been valid. The entry of the page shown is current.
func navigationOf(b *bundle, sec *section, d *document) []navigation {
	if b.View == nil {
		return []navigation{{Text: findingsSection.label, URL: b.sectionURL(findingsSection), Current: true}}
	}
	out := []navigation{{Text: "Overview", URL: b.overviewURL(), Current: sec == nil && d == nil}}
	single := func(name snapshot.PhaseName) {
		if id, found := b.single(name); found {
			out = append(out, navigation{Text: b.phaseLink(name).Text, URL: b.documentURL(id), Current: d != nil && d.meta.ID == id})
		}
	}
	for _, each := range sections {
		switch each {
		case critiquesSection:
			single(snapshot.Plan)
		case logSection:
			single(snapshot.CloseOut)
		}
		out = append(out, navigation{Text: each.label, URL: b.sectionURL(each), Current: each == sec && d == nil})
	}
	return out
}
