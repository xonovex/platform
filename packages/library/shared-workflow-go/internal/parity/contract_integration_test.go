//go:build integration

package parity_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/osfs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/contract"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/wiring"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// TestTheSchemasDefineEveryKeyTheLibraryReads loads the schemas of the skills
// directory and checks them against the key list of the typed model, which
// agent-launch checks against the schemas it loads before it reads a bundle. A
// schema that drops a listed key, or moves it out of reach of its type, fails
// here with the type and the key.
func TestTheSchemasDefineEveryKeyTheLibraryReads(t *testing.T) {
	defaults, err := wiring.DefaultSchemas(skillsDirectory(t))
	if err != nil {
		t.Fatal(err)
	}
	registry, err := open.Registry(open.Directories{}, open.Directories{Files: osfs.New(), Paths: defaults})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range registry.Findings() {
		t.Errorf("schema file finding: %s", f)
	}
	read := workflow.ReadKeys()
	if len(read) == 0 {
		t.Fatal("the library lists no document type")
	}
	for _, gap := range contract.Check(registry, read) {
		t.Errorf("%s", gap)
	}
}
