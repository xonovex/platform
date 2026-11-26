// Package pages renders the pages of the workflow viewer from a Snapshot
// through html/template. It reads nothing and serves nothing: the server hands
// it each Snapshot and writes the HTML it returns.
package pages

import (
	"bytes"
	"html/template"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/serve"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// overview lists the bundles of the Snapshot with the state of each. The html
// element carries the version that the live script of the server compares
// with each event.
var overview = template.Must(template.New("overview").Parse(`<!doctype html>
<html lang="en" data-version="{{.Version}}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Path}}</title>
<script src="{{.Script}}" defer></script>
</head>
<body>
<main>
<h1>{{.Path}}</h1>
<ul>
{{- range .Bundles}}
<li>{{.Path}}: {{.State}}{{with .Title}}, {{.}}{{end}}</li>
{{- end}}
</ul>
</main>
</body>
</html>
`))

type overviewData struct {
	Path    string
	Version uint64
	Script  string
	Bundles []bundleData
}

type bundleData struct {
	Path  string
	State snapshot.State
	Title string
}

// Renderer renders the pages of the viewer.
type Renderer struct{}

// Page implements serve.Pages: the overview at the root path, and no other
// page.
func (Renderer) Page(s snapshot.Snapshot, version uint64, path string) ([]byte, bool, error) {
	if path != "/" {
		return nil, false, nil
	}
	data := overviewData{Path: s.Path, Version: version, Script: serve.ScriptPath}
	for _, b := range s.Bundles {
		entry := bundleData{Path: b.Path, State: b.State()}
		if b.View != nil && b.View.Model.Plan != nil {
			entry.Title = b.View.Model.Plan.Header.Title
		}
		data.Bundles = append(data.Bundles, entry)
	}
	var out bytes.Buffer
	err := overview.Execute(&out, data)
	return out.Bytes(), err == nil, err
}
