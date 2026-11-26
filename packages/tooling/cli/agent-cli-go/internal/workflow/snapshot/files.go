package snapshot

import (
	"path"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// DiagramsDirectory is the directory of a bundle that holds its diagram
// files, the only files of a bundle besides its documents that the viewer
// shows.
const DiagramsDirectory = "diagrams"

// Diagram is one regular file directly inside the diagrams directory of a
// bundle. Pointer marks a Git LFS pointer: the checkout holds the pointer in
// place of the file, so there is nothing to show until git lfs pull fetches
// it.
type Diagram struct {
	Name    string
	Pointer bool
}

// Extension is a Markdown document of a bundle whose type the workflow library
// does not read. Its frontmatter is kept as the text of the file, because the
// viewer reads facts only from the keys of the types it knows.
type Extension struct {
	ID          workflow.ConceptID
	Path        string
	Frontmatter string
	Body        string
}

// extensions lists the documents of the source that are not part of the
// model and not a generated index or log, in the order of the source. The
// read is valid, so every such document starts with a frontmatter block.
func extensions(m workflow.Model, source okf.Source) []Extension {
	known := map[workflow.ConceptID]bool{}
	for _, meta := range m.Documents() {
		known[meta.ID] = true
	}
	var out []Extension
	for _, file := range source.Files {
		id := workflow.ConceptID(strings.TrimSuffix(file.Path, ".md"))
		if name := path.Base(file.Path); name == "index.md" || name == "log.md" || known[id] {
			continue
		}
		block := okf.Split(file.Text)
		out = append(out, Extension{ID: id, Path: file.Path, Frontmatter: block.YAML, Body: block.Body})
	}
	return out
}
