//go:build arch

package arch

import (
	"go/ast"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/archtest"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/osfs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
)

// TestAdaptersImplementTheirPorts binds every adapter the library uses to its
// port, so swapping one never needs a change in the core.
func TestAdaptersImplementTheirPorts(t *testing.T) {
	var _ frontmatter.Decoder = goyaml.New()
	var _ fs.FileSystem = osfs.New()
	var _ fs.FileSystem = memfs.New(nil)
}

// TestTheFrontmatterPortHoldsNoBehavior keeps the port a contract: types and
// the Decoder interface, with no function the core could come to rely on.
func TestTheFrontmatterPortHoldsNoBehavior(t *testing.T) {
	for _, f := range archtest.Production(moduleFiles(t)) {
		if f.Dir != "pkg/frontmatter" {
			continue
		}
		for _, decl := range f.Syntax.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && (fn.Recv == nil || fn.Name.Name != "Error") {
				t.Errorf("%s declares %s; the port holds only types and the Decoder interface", f.Path, fn.Name.Name)
			}
		}
	}
}
