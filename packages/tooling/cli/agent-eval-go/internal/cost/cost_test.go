package cost_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/wiring"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/cost"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/document"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

func entry(id string, p model.Protocol, runs int, usd float64) model.CostEntry {
	return model.CostEntry{
		RunID: id, RecordedAt: "2026-11-20T10:00:00Z", Protocol: p, Profile: "p", Model: "m",
		ModelRuns: runs, Usage: model.Usage{CostUSD: usd},
	}
}

func TestAppendReplacesTheSameRun(t *testing.T) {
	h := cost.Append(model.CostHistory{}, entry("a", model.Trigger, 3, 0.1))
	h = cost.Append(h, entry("b", model.Output, 4, 0.2))
	h = cost.Append(h, entry("a", model.Trigger, 6, 0.3))
	if len(h.Entries) != 2 || h.Entries[1].ModelRuns != 6 || h.Version != model.Version {
		t.Fatalf("%+v", h)
	}
}

func TestSummarize(t *testing.T) {
	h := cost.Append(cost.Append(cost.Append(model.CostHistory{},
		entry("a", model.Trigger, 3, 0.1)), entry("b", model.Output, 4, 0.2)), entry("c", model.Trigger, 1, 0.05))
	s := cost.Summarize(h, "")
	if s.All.Runs != 3 || s.All.ModelRuns != 8 || s.ByProtocol[model.Trigger].Runs != 2 {
		t.Fatalf("%+v", s)
	}
	if ps := s.Protocols(); len(ps) != 2 || ps[0] != model.Output {
		t.Fatalf("%v", ps)
	}
	only := cost.Summarize(h, model.Output)
	if only.All.Runs != 1 || len(only.ByProtocol) != 1 {
		t.Fatalf("%+v", only)
	}
}

func TestReconcileCountsEachRunOnceAndKeepsCumulativeTotals(t *testing.T) {
	const start = "2026-11-20T10:00:00Z"
	const finish = "2026-11-20T11:00:00Z"
	history := model.CostHistory{Version: model.Version, Entries: []model.CostEntry{
		entry("partial-history", model.Trigger, 1, 0.125),
		entry("old-checkpoint", model.Output, 5, 0.5),
		entry("history-only", model.Output, 1, 0.125),
	}}
	history.Entries[0].Usage.InputTokens = 50
	got, err := cost.Reconcile(history, func(yield func(model.Results, error) bool) {
		for _, results := range []model.Results{
			{RunID: "partial-history", Protocol: model.Trigger, ModelRuns: 2, Usage: &model.Usage{InputTokens: 30, OutputTokens: 10, CostUSD: 0.25}},
			{RunID: "old-checkpoint", Protocol: model.Output, ModelRuns: 3, Usage: &model.Usage{CostUSD: 0.25}},
			{RunID: "checkpoint-only", Protocol: model.Trigger, StartedAt: start, FinishedAt: finish, ModelRuns: 2},
			{RunID: "legacy", Protocol: model.Output, StartedAt: start, Cases: []model.CaseResult{
				{Usage: &model.Usage{CostUSD: 0.125}}, {Usage: &model.Usage{CostUSD: 0.125}}, {},
			}},
			{RunID: "no-usage", Protocol: model.Output},
		} {
			if !yield(results, nil) {
				return
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	first := history.Entries[0]
	first.ModelRuns = 2
	first.Usage = model.Usage{InputTokens: 50, OutputTokens: 10, CostUSD: 0.25}
	want := []model.CostEntry{first, history.Entries[1], history.Entries[2],
		{RunID: "checkpoint-only", Protocol: model.Trigger, RecordedAt: finish, ModelRuns: 2},
		{RunID: "legacy", Protocol: model.Output, RecordedAt: start, Usage: model.Usage{CostUSD: 0.25}},
	}
	if !reflect.DeepEqual(got.Entries, want) || history.Entries[0].ModelRuns != 1 {
		t.Fatalf("entries = %+v, want %+v; input = %+v", got.Entries, want, history.Entries)
	}
}

func TestReconcileReportsCheckpointErrors(t *testing.T) {
	failure := errors.New("checkpoint could not be read")
	_, err := cost.Reconcile(model.CostHistory{}, func(yield func(model.Results, error) bool) {
		yield(model.Results{}, failure)
	})
	if !errors.Is(err, failure) {
		t.Fatalf("error = %v, want %v", err, failure)
	}
}

func TestStore(t *testing.T) {
	v, err := wiring.NewValidator()
	if err != nil {
		t.Fatal(err)
	}
	fsys := memfs.New(nil)
	s := cost.Store{FS: fsys, Reader: document.Reader{FS: fsys, Validator: v}}
	empty, err := s.Load("/c.json")
	if err != nil || len(empty.Entries) != 0 || empty.Version != model.Version {
		t.Fatalf("%v %+v", err, empty)
	}
	h := cost.Append(empty, entry("a", model.Trigger, 3, 0.1))
	if err := s.Save("/c.json", h); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load("/c.json")
	if err != nil || len(got.Entries) != 1 {
		t.Fatalf("%v %+v", err, got)
	}
}
