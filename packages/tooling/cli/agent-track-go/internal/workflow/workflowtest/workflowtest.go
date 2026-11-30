// Package workflowtest holds the inputs of the unit tests of the workflow
// commands as values: fixture bundles that the reference validator accepts,
// and a skills tree whose schemas define every key the workflow library reads
// and require none. The fixtures are compiled into the test binary, so a test
// that reads them touches no file.
package workflowtest

import (
	"embed"
	"encoding/json"
	iofs "io/fs"
	"path"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// fixtures holds the bundles and families under testdata/plans.
//
//go:embed testdata/plans
var fixtures embed.FS

// SchemaDirectory is where Schemas places each schema, relative to the root of
// a plugin.
const SchemaDirectory = "skills/workflowtest/assets/schemas"

// Files returns the files of the fixture bundle or family name under
// testdata/plans, keyed by their path relative to it.
func Files(name string) (map[string]string, error) {
	return walk(fixtures, path.Join("testdata/plans", name))
}

func walk(source iofs.FS, root string) (map[string]string, error) {
	out := map[string]string{}
	err := iofs.WalkDir(source, root, func(p string, entry iofs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := iofs.ReadFile(source, p)
		out[strings.TrimPrefix(p, root+"/")] = string(data)
		return err
	})
	return out, err
}

// Schemas returns the files of a plugin whose skills carry one schema for each
// document type the library reads, keyed by their path in the plugin. Each
// schema defines every key of the type and accepts any value, so a test
// proves what the library derives, while the integration tier checks the
// fixtures against the schemas of the workflow plugin.
func Schemas() map[string]string {
	out := map[string]string{}
	for _, document := range workflow.ReadKeys() {
		name := strings.Split(document.Schema, "/")[1]
		out[path.Join(SchemaDirectory, name+".schema.json")] = schemaOf(document, nil)
	}
	return out
}

// Schema returns the schema of Schemas for the schema name, such as plan for
// workflow/plan/1, that also requires the keys required, and "" for a name the
// library does not read.
func Schema(name string, required ...string) string {
	for _, document := range workflow.ReadKeys() {
		if document.Schema == "workflow/"+name+"/1" {
			return schemaOf(document, required)
		}
	}
	return ""
}

func schemaOf(document workflow.DocumentKeys, required []string) string {
	root := node{}
	for _, key := range document.Keys {
		root.add(strings.Split(key, "."))
	}
	schema := root.schema()
	schema["$id"] = document.Schema
	schema["type"] = "object"
	if len(required) > 0 {
		schema["required"] = required
	}
	data, _ := json.Marshal(schema)
	return string(data)
}

// node is one key of a schema: its named members and, for a list of objects,
// the members of its entries.
type node struct {
	properties map[string]*node
	items      *node
}

func (n *node) add(names []string) {
	if len(names) == 0 {
		return
	}
	name, isList := strings.CutSuffix(names[0], "[]")
	if n.properties == nil {
		n.properties = map[string]*node{}
	}
	child := n.properties[name]
	if child == nil {
		child = &node{}
		n.properties[name] = child
	}
	if isList {
		if child.items == nil {
			child.items = &node{}
		}
		child = child.items
	}
	child.add(names[1:])
}

func (n *node) schema() map[string]any {
	out := map[string]any{}
	if len(n.properties) > 0 {
		properties := map[string]any{}
		for name, child := range n.properties {
			properties[name] = child.schema()
		}
		out["properties"] = properties
	}
	if n.items != nil {
		out["items"] = n.items.schema()
	}
	return out
}
