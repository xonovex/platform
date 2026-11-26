// Package workflow is the application core of the workflow commands: it reads
// a Workflow bundle, or every bundle of a family, through the workflow library,
// after it checks that the loaded schemas define every key the library reads.
// Status reports what each work package holds, what can start, what waits on
// which decision and how far each work item has come; Snapshot folds the read
// into the Snapshot of the viewer. It only reads; the workflow skills stay the
// only writers of a bundle.
package workflow

import "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"

// Reader reads bundles from the host. Every field is a port.
type Reader struct {
	Host    Host
	Decoder frontmatter.Decoder
	Plugins Plugins
}

// Request names a bundle and the schemas to check it against.
type Request struct {
	// Bundle is the bundle or family directory.
	Bundle string
	// Skills is the skills directory of a workflow plugin checkout. When it is
	// empty, the schemas come from Plugin in the plugin store Store.
	Skills string
	// Plugin is the installed plugin whose skills carry the schemas.
	Plugin string
	// Store is the plugin store, empty for the default one.
	Store string
	// Schemas are added schema directories, which win over the schemas of the
	// skills on a shared schema name.
	Schemas []string
}
