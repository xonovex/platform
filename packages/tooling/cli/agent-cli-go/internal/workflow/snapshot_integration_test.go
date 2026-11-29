//go:build integration

package workflow

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-launch-go/pkg/oshost"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// pluginSkills is the skills directory of the workflow plugin of this
// repository, whose schemas the fixtures must meet.
func pluginSkills(t *testing.T) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Join(filepath.Dir(here), "..", "..", "..", "..", "..", "runtime", "plugin", "plugin-workflow", "skills")
}

func systemReader() Reader {
	return Reader{Host: oshost.New(os.Stdin, os.Stdout, os.Stderr), Decoder: goyaml.New()}
}

func TestSnapshotOfTheEvalFamilyFollowsItsRoadmap(t *testing.T) {
	skills := pluginSkills(t)
	family := filepath.Join(skills, "recording-handoff", "evals", "files", "a-new-change-joins-the-family-roadmap", "plans", "transit-fares")
	s, err := systemReader().Snapshot(Request{Bundle: family, Skills: skills}, snapshot.Snapshot{}, nil)
	if err != nil || s.Family == nil || s.Family.State() != snapshot.Valid {
		t.Fatalf("snapshot %+v, error %v", s, err)
	}
	var names []string
	for _, b := range s.Bundles {
		names = append(names, b.Name)
		if b.State() != snapshot.Valid {
			t.Errorf("bundle %s: %s, findings %v", b.Name, b.State(), b.Findings)
		}
	}
	if len(names) != 3 || names[0] != "fare-capping" || names[1] != "zone-pricing" || names[2] != "rider-refunds" {
		t.Errorf("bundles %q, want the order of the roadmap", names)
	}
}

// TestTheFixturesMeetThePluginSchemas reads the fixtures of the unit tier
// under the schemas of the workflow plugin, so the goldens recorded under the
// permissive schemas of workflowtest hold for real bundles.
func TestTheFixturesMeetThePluginSchemas(t *testing.T) {
	skills := pluginSkills(t)
	for _, fixture := range []string{"loyalty-points", "order-refunds", "return-labels", "saved-searches", "shop", "store-credit"} {
		path := filepath.Join("workflowtest", "testdata", "plans", fixture)
		s, err := systemReader().Snapshot(Request{Bundle: path, Skills: skills}, snapshot.Snapshot{}, nil)
		if err != nil {
			t.Fatalf("%s: %v", fixture, err)
		}
		if s.Family != nil && (s.Family.State() != snapshot.Valid || len(s.Family.Findings) != 0) {
			t.Errorf("%s: roadmap %s, findings %v", fixture, s.Family.State(), s.Family.Findings)
		}
		for _, b := range s.Bundles {
			if b.State() != snapshot.Valid || len(b.Findings) != 0 {
				t.Errorf("%s: %s, findings %v", b.Path, b.State(), b.Findings)
			}
		}
	}
	s, _ := systemReader().Snapshot(Request{Bundle: filepath.Join("workflowtest", "testdata", "plans", "order-refunds"), Skills: skills}, snapshot.Snapshot{}, nil)
	if c := s.Bundles[0].View.Counts; c.NeedsYou != 6 || c.Revisions != 4 || c.WorkItems != 4 {
		t.Errorf("counts under the plugin schemas = %+v", c)
	}
}
