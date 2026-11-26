//go:build integration

package parity_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/wiring"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

type stageDocument struct {
	ID   string `json:"id"`
	Work string `json:"work"`
	At   string `json:"at"`
}

type stageResult struct {
	Criterion string `json:"criterion"`
	Result    string `json:"result"`
}

type stageVerdict struct {
	stageDocument
	Results []stageResult `json:"results"`
}

type stageItem struct {
	ID       string   `json:"id"`
	Criteria []string `json:"criteria"`
	Stage    string   `json:"stage"`
}

type stageBundle struct {
	Path         string          `json:"path"`
	Items        []stageItem     `json:"items"`
	Notes        []stageDocument `json:"notes"`
	Verdicts     []stageVerdict  `json:"verdicts"`
	PullRequests []stageDocument `json:"pull_requests"`
}

func stageAt(m workflow.Meta) string { return m.Header.Generated.At.UTC().Format(time.RFC3339Nano) }

// stageRecord is the documents of a model that Stage reads and the stage of
// every work item, the shape of pkg/progress/testdata/stages.json.
func stageRecord(path string, m workflow.Model) stageBundle {
	b := stageBundle{Path: path, Items: []stageItem{}, Notes: []stageDocument{}, Verdicts: []stageVerdict{}, PullRequests: []stageDocument{}}
	for _, w := range m.WorkItems {
		criteria := []string{}
		for _, c := range w.Criteria {
			criteria = append(criteria, c.ID)
		}
		b.Items = append(b.Items, stageItem{ID: string(w.ID), Criteria: criteria, Stage: string(progress.Of(m, w).Stage())})
	}
	for _, n := range m.ImplementationNotes {
		b.Notes = append(b.Notes, stageDocument{string(n.ID), string(n.Work), stageAt(n.Meta)})
	}
	for _, v := range m.Verdicts {
		results := []stageResult{}
		for _, r := range v.Results {
			results = append(results, stageResult{r.Criterion, string(r.Outcome)})
		}
		b.Verdicts = append(b.Verdicts, stageVerdict{stageDocument{string(v.ID), string(v.Work), stageAt(v.Meta)}, results})
	}
	for _, p := range m.PullRequests {
		b.PullRequests = append(b.PullRequests, stageDocument{string(p.ID), string(p.Work), stageAt(p.Meta)})
	}
	return b
}

// TestTheStageRecordHoldsEveryFixtureBundle keeps the record that the unit
// test of pkg/progress replays equal to the fixture bundles of the workflow
// plugin: every bundle that yields a model, every work item and the stage the
// library derives from the disk.
func TestTheStageRecordHoldsEveryFixtureBundle(t *testing.T) {
	skills := skillsDirectory(t)
	plugin := filepath.Dir(skills)
	defaults, err := wiring.DefaultSchemas(skills)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "pkg", "progress", "testdata", "stages.json"))
	if err != nil {
		t.Fatal(err)
	}
	var record struct {
		Bundles []stageBundle `json:"bundles"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	recorded := map[string]stageBundle{}
	for _, b := range record.Bundles {
		recorded[b.Path] = b
	}
	seen := map[string]bool{}
	for _, dir := range bundleDirectories(t, plugin) {
		path, _ := filepath.Rel(plugin, dir)
		path = filepath.ToSlash(path)
		result, err := wiring.Open(dir, wiring.Schemas{Defaults: defaults})
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if result.Model == nil {
			continue
		}
		seen[path] = true
		want, ok := recorded[path]
		if !ok {
			t.Errorf("%s yields a model and is not in the record", path)
			continue
		}
		if got := stageRecord(path, *result.Model); !reflect.DeepEqual(got, want) {
			t.Errorf("%s differs from the record\n got %+v\nwant %+v", path, got, want)
		}
	}
	for path := range recorded {
		if !seen[path] {
			t.Errorf("the record holds %s, which yields no model on disk", path)
		}
	}
	t.Logf("compared %d bundles with the record", len(seen))
}
