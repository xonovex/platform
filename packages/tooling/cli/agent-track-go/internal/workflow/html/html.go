// Package html renders the pages of the workflow viewer through
// html/template. It is the HTML adapter of the server: screen builds the
// view model of a page from the Snapshot, and this package picks the
// template of its kind, maps each tone to the classes of the design system
// and renders the Markdown bodies. It reads nothing and serves nothing.
package html

import (
	"bytes"
	"embed"
	"html/template"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/route"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/screen"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

//go:embed assets
var assets embed.FS

// kinds names the template of each kind of page body.
var kinds = []string{
	"overview", "work", "work-item", "package-file", "verdict", "notes", "decision",
	"plan", "research-file", "critique-file", "log-entry", "close-out", "delivery", "extension",
	"research", "decisions", "critique", "validation", "delivery-section", "log", "diagrams",
	"family", "flow", "findings", "missing",
}

// templates holds one template set for each kind of page: the layout and the
// partials with the main part of that kind.
var templates = map[string]*template.Template{}

func init() {
	for _, name := range kinds {
		set := template.New(name).Funcs(functions)
		templates[name] = template.Must(set.ParseFS(assets, "assets/layout.tmpl", "assets/partials.tmpl", "assets/pages/"+name+".tmpl"))
	}
}

// Renderer renders the pages of the viewer.
type Renderer struct{}

// view is a page with what the layout needs besides it: the version of the
// Snapshot, the URL of the event stream that names every later version, and
// the URLs of the assets.
type view struct {
	screen.Page
	Version uint64
	Events  string
	Style   string
	Chrome  string
	Script  string
	Imports []string
}

// Page implements serve.Pages: the page of the Snapshot that the key names.
func (Renderer) Page(s snapshot.Snapshot, version uint64, key route.Page) ([]byte, bool, error) {
	p, found := screen.Build(s, key)
	if !found {
		return nil, false, nil
	}
	out, err := layout(p, version)
	return out, err == nil, err
}

// Missing implements serve.Pages: the page that answers a path the Snapshot
// has no page for, in the frame of the member of the family with the name
// when there is one.
func (Renderer) Missing(s snapshot.Snapshot, version uint64, member string) ([]byte, error) {
	return layout(screen.NotFound(s, member), version)
}

// layout renders the page in the layout with the template of its kind.
func layout(p screen.Page, version uint64) ([]byte, error) {
	var out bytes.Buffer
	err := templates[kindOf(p.Body)].ExecuteTemplate(&out, "layout", view{Page: p, Version: version, Events: route.EventsURL(version), Style: siteAssets.style, Chrome: siteAssets.chrome, Script: siteAssets.script, Imports: siteAssets.imports})
	return out.Bytes(), err
}

// kindOf names the template of a page body.
func kindOf(body any) string {
	switch body.(type) {
	case screen.Overview:
		return "overview"
	case screen.Work:
		return "work"
	case screen.WorkItem:
		return "work-item"
	case screen.PackageFile:
		return "package-file"
	case screen.Verdict:
		return "verdict"
	case screen.Notes:
		return "notes"
	case screen.Decision:
		return "decision"
	case screen.Plan:
		return "plan"
	case screen.ResearchFile:
		return "research-file"
	case screen.CritiqueFile:
		return "critique-file"
	case screen.LogEntry:
		return "log-entry"
	case screen.CloseOut:
		return "close-out"
	case screen.Delivery:
		return "delivery"
	case screen.Extension:
		return "extension"
	case screen.ResearchSection:
		return "research"
	case screen.DecisionsSection:
		return "decisions"
	case screen.CritiqueSection:
		return "critique"
	case screen.ValidationSection:
		return "validation"
	case screen.DeliverySection:
		return "delivery-section"
	case screen.LogSection:
		return "log"
	case screen.DiagramsSection:
		return "diagrams"
	case screen.Family:
		return "family"
	case screen.Flow:
		return "flow"
	case screen.Missing:
		return "missing"
	}
	return "findings"
}
