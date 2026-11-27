package cmd

import (
	"embed"
	"errors"
	"flag"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/workflowtest"
)

var updateStatusGolden = flag.Bool("update-status-golden", false, "regenerate the workflow status golden files")

// statusGoldens holds the output of `workflow status` recorded before the
// proof state and the Snapshot existed, so a change to the workflow core that
// changes what status prints fails here, and the output for store-credit,
// whose work item has an accepted criterion.
//
//go:embed testdata/workflow-status
var statusGoldens embed.FS

const statusGoldenDirectory = "testdata/workflow-status"

// TestWorkflowStatusKeepsItsOutput runs status over the fixture bundle whose
// work items hold a self-checked, a failing and a changed verdict, over the
// fixture family, and over the fixture bundle with an accepted criterion, as
// text and as JSON.
func TestWorkflowStatusKeepsItsOutput(t *testing.T) {
	for _, fixture := range []string{"order-refunds", "shop", "store-credit"} {
		files, err := workflowtest.Files(fixture)
		if err != nil {
			t.Fatal(err)
		}
		for _, format := range []struct{ extension, flag string }{{"txt", ""}, {"json", "--json"}} {
			t.Run(fixture+"."+format.extension, func(t *testing.T) {
				args := []string{"workflow", "status", "plans/" + fixture}
				if format.flag != "" {
					args = append(args, format.flag)
				}
				var out strings.Builder
				err := runWorkflow(t, workflowHost(prefixed("plans/"+fixture+"/", files)), &workflowPlugins{files: workflowtest.Schemas()}, &out, args...)
				if err != nil && !errors.Is(err, workflow.ErrInvalid) {
					t.Fatal(err)
				}
				golden := path.Join(statusGoldenDirectory, fixture+"."+format.extension)
				if *updateStatusGolden {
					if err := os.WriteFile(golden, []byte(out.String()), 0o644); err != nil {
						t.Fatal(err)
					}
					return
				}
				want, err := statusGoldens.ReadFile(golden)
				if err != nil {
					t.Fatalf("read golden %s (run with -update-status-golden to generate): %v", golden, err)
				}
				if out.String() != string(want) {
					t.Errorf("status output =\n%s\nwant\n%s", out.String(), want)
				}
			})
		}
	}
}
