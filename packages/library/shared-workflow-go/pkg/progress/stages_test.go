package progress_test

import (
	_ "embed"
	"encoding/json"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// stages is the record of every fixture bundle of the workflow plugin, its
// examples and the files of its skill evaluations, taken with the library
// before the proof state was added: for each bundle that yields a model, the
// documents that Stage reads and the stage of every work item.
// internal/parity holds the record equal to the bundles on disk.
//
//go:embed testdata/stages.json
var stages []byte

type recordedDocument struct {
	ID   string    `json:"id"`
	Work string    `json:"work"`
	At   time.Time `json:"at"`
}

type recordedBundle struct {
	Path  string `json:"path"`
	Items []struct {
		ID       string   `json:"id"`
		Criteria []string `json:"criteria"`
		Stage    string   `json:"stage"`
	} `json:"items"`
	Notes    []recordedDocument `json:"notes"`
	Verdicts []struct {
		recordedDocument
		Results []struct {
			Criterion string `json:"criterion"`
			Result    string `json:"result"`
		} `json:"results"`
	} `json:"verdicts"`
	PullRequests []recordedDocument `json:"pull_requests"`
}

func recordedMeta(d recordedDocument) workflow.Meta {
	m := workflow.Meta{ID: workflow.ConceptID(d.ID)}
	m.Header.Generated.At = d.At
	return m
}

// model rebuilds the part of a bundle's model that Stage reads.
func (b recordedBundle) model() workflow.Model {
	var m workflow.Model
	for _, item := range b.Items {
		w := workflow.WorkItem{Meta: workflow.Meta{ID: workflow.ConceptID(item.ID)}}
		for _, id := range item.Criteria {
			w.Criteria = append(w.Criteria, workflow.Criterion{ID: id})
		}
		m.WorkItems = append(m.WorkItems, w)
	}
	for _, n := range b.Notes {
		m.ImplementationNotes = append(m.ImplementationNotes, workflow.ImplementationNotes{Meta: recordedMeta(n), Work: workflow.ConceptID(n.Work)})
	}
	for _, v := range b.Verdicts {
		verdict := workflow.Verdict{Meta: recordedMeta(v.recordedDocument), Work: workflow.ConceptID(v.Work)}
		for _, r := range v.Results {
			verdict.Results = append(verdict.Results, workflow.Result{Criterion: r.Criterion, Outcome: workflow.Outcome(r.Result)})
		}
		m.Verdicts = append(m.Verdicts, verdict)
	}
	for _, p := range b.PullRequests {
		m.PullRequests = append(m.PullRequests, workflow.PullRequest{Meta: recordedMeta(p), Work: workflow.ConceptID(p.Work)})
	}
	return m
}

// TestStageOfEveryFixtureItemIsUnchanged covers c4: Stage returns the
// recorded stage for every item of every fixture bundle.
func TestStageOfEveryFixtureItemIsUnchanged(t *testing.T) {
	var record struct {
		Bundles []recordedBundle `json:"bundles"`
	}
	if err := json.Unmarshal(stages, &record); err != nil {
		t.Fatal(err)
	}
	items := 0
	for _, b := range record.Bundles {
		m := b.model()
		for i, item := range b.Items {
			items++
			if got := progress.Of(m, m.WorkItems[i]).Stage(); string(got) != item.Stage {
				t.Errorf("%s %s: stage %q, recorded %q", b.Path, item.ID, got, item.Stage)
			}
		}
	}
	if len(record.Bundles) == 0 || items == 0 {
		t.Fatalf("the record holds %d bundles and %d items", len(record.Bundles), items)
	}
}
