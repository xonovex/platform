// Package html renders the pages of the workflow viewer from a Snapshot
// through html/template. It is the HTML adapter of the server: it reads
// nothing and serves nothing, and the server hands it each Snapshot and writes
// the HTML it returns. A bundle gets an overview, a page for each type of
// document, a page for each document and a page of its findings; a family gets
// a page that follows its roadmap. A bundle that no read has found valid has
// only its findings page, and one that is out of date shows its last valid
// read under a banner.
package html

import (
	"bytes"
	"embed"
	"html/template"
	"time"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/route"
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

// Page implements serve.Pages: the page of the Snapshot that the key names.
func (Renderer) Page(s snapshot.Snapshot, version uint64, key route.Page) ([]byte, bool, error) {
	pg, found := siteOf(s, version).find(key)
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
	Chrome  string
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
	return page{template: c.template, frame: frame{Title: c.title, Site: s.snapshot.Path, Version: s.version, Script: route.Script, Chrome: siteAssets.chrome, Style: siteAssets.style, Read: instant(s.snapshot.At, s.snapshot.At), Main: c.main}}
}

// find finds the page that the key names: the family page of a family, and
// otherwise a page of the bundle the key names. A bundle without a valid read
// shows its findings at its overview too.
func (s site) find(key route.Page) (page, bool) {
	if s.snapshot.Family == nil {
		return s.bundlePage(s.bundles[0], key)
	}
	if key.Kind == route.Family {
		return s.frame(s.familyPage()), true
	}
	b, found := s.member(key.Bundle)
	if !found {
		return page{}, false
	}
	return s.bundlePage(b, key)
}

// bundlePage finds the page of the bundle that the key names.
func (s site) bundlePage(b *bundle, key route.Page) (page, bool) {
	switch {
	case key.Kind == route.Family:
		return page{}, false
	case key.Kind == route.Section && key.Section == findingsSection.slug, b.View == nil && key.Kind == route.Overview:
		return s.within(b, findingsSection, nil, findingsPage(b)), true
	case b.View == nil:
		return page{}, false
	case key.Kind == route.Overview:
		return s.within(b, nil, nil, s.overview(b)), true
	case key.Kind == route.Section:
		for _, sec := range sections {
			if key.Section == sec.slug {
				return s.within(b, sec, nil, s.sectionPage(b, sec)), true
			}
		}
		return page{}, false
	}
	if d, found := b.documents[key.Document]; found {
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
