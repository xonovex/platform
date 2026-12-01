package run_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/wiring"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/budget"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/document"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/protocol"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/run"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/store"
)

func newStore(t *testing.T) store.Store {
	t.Helper()
	v, err := wiring.NewValidator()
	if err != nil {
		t.Fatal(err)
	}
	fsys := memfs.New(nil)
	return store.Store{FS: fsys, Reader: document.Reader{FS: fsys, Validator: v}, Dir: "/r"}
}

var now = func() time.Time { return time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC) }

type counter struct {
	mu  sync.Mutex
	ran map[string]int
}

func unit(c *counter, id string, runs int, fail error) protocol.Unit {
	return protocol.Unit{ID: id, ModelRuns: runs, Run: func(ctx context.Context) (model.CaseResult, error) {
		c.mu.Lock()
		c.ran[id]++
		c.mu.Unlock()
		usage := model.Usage{CostUSD: 0.01}
		for i := 0; i < runs; i++ {
			_, finish, err := budget.Begin(ctx, 0.05, false)
			if err != nil {
				return model.CaseResult{}, err
			}
			if i == 0 && fail == nil {
				finish(usage)
			} else {
				finish(model.Usage{})
			}
		}
		if fail != nil {
			return model.CaseResult{}, fail
		}
		return model.CaseResult{ID: id, Outcome: model.Passed, Trials: &model.Trials{Passed: 1, Total: 1}, Usage: &usage}, nil
	}}
}

func decide(cases []model.CaseResult) protocol.Verdict {
	return protocol.Verdict{Pass: len(cases) == 3, Lines: []string{"n"}}
}

func options(s store.Store, g *budget.Guard) run.Options {
	return run.Options{Protocol: model.Trigger, Profile: "p", Concurrency: 2, Guard: g, Store: s, Now: now, NewID: func() string { return "test" }}
}

func plan(c *counter, fail error) protocol.Plan {
	return protocol.Plan{
		Subject: "skill", Inputs: []string{"doc"}, Decide: decide,
		Units: []protocol.Unit{unit(c, "a", 1, nil), unit(c, "b", 1, fail), unit(c, "c", 1, nil)},
	}
}

func TestRunsEveryUnitAndDecides(t *testing.T) {
	c := &counter{ran: map[string]int{}}
	rep, err := run.Execute(context.Background(), plan(c, nil), options(newStore(t), budget.New(budget.Limits{})))
	if err != nil || rep.Results.Status != model.Complete || !rep.Verdict.Pass || len(rep.Results.Cases) != 3 ||
		rep.Results.FinishedAt == "" || rep.Results.Usage == nil || rep.Results.Usage.CostUSD < 0.029 {
		t.Fatalf("%v %+v", err, rep)
	}
}

func TestDryRunPlansWithoutRunning(t *testing.T) {
	c := &counter{ran: map[string]int{}}
	o := options(newStore(t), budget.New(budget.Limits{}))
	o.DryRun = true
	rep, err := run.Execute(context.Background(), plan(c, nil), o)
	if err != nil || !rep.Dry || rep.Planned != 3 || rep.Pending != 3 || rep.ModelRuns != 3 || len(c.ran) != 0 {
		t.Fatalf("%v %+v", err, rep)
	}
}

func TestBudgetStopsTheRunAndResumeFinishesIt(t *testing.T) {
	s := newStore(t)
	c := &counter{ran: map[string]int{}}
	rep, err := run.Execute(context.Background(), plan(c, nil), options(s, budget.New(budget.Limits{MaxModelRuns: 2})))
	if err != nil || rep.Results.Status != model.Incomplete || rep.Results.Stop != model.StopBudget || len(rep.Results.Cases) != 2 || rep.Results.ModelRuns != 2 || rep.Pending != 1 {
		t.Fatalf("%v %+v", err, rep)
	}
	o := options(s, budget.New(budget.Limits{}))
	o.Resume = true
	rep, err = run.Execute(context.Background(), plan(c, nil), o)
	if err != nil || rep.Results.Status != model.Complete || rep.Resumed != 2 || rep.Results.ModelRuns != 3 || len(rep.Results.Cases) != 3 || c.ran["a"] != 1 || c.ran["c"] != 1 {
		t.Fatalf("%v %+v %v", err, rep, c.ran)
	}
	again, err := run.Execute(context.Background(), plan(c, nil), o)
	if err != nil || !again.Verdict.Pass || again.Results.ModelRuns != 3 || c.ran["a"] != 1 {
		t.Fatalf("a complete run is returned, not rerun: %v %+v", err, again)
	}
}

func TestResumeRestoresTheReservedModelRunsFromOlderCheckpoints(t *testing.T) {
	s := newStore(t)
	c := &counter{ran: map[string]int{}}
	p := plan(c, nil)
	p.Units[0] = unit(c, "a", 3, nil)
	o := options(s, budget.New(budget.Limits{MaxModelRuns: 3}))
	rep, err := run.Execute(context.Background(), p, o)
	if err != nil || rep.Results.ModelRuns != 3 || len(rep.Results.Cases) != 1 {
		t.Fatalf("%v %+v", err, rep)
	}
	old := rep.Results
	old.ModelRuns = 0
	if err := s.Save(old); err != nil {
		t.Fatal(err)
	}
	o.Resume = true
	o.Guard = budget.New(budget.Limits{MaxModelRuns: 2})
	rep, err = run.Execute(context.Background(), p, o)
	if err != nil || rep.Results.Status != model.Complete || rep.Results.ModelRuns != 5 || c.ran["a"] != 1 {
		t.Fatalf("%v %+v %v", err, rep, c.ran)
	}
}

func TestBudgetStopsAUnitWithUsageAndKeepsItPending(t *testing.T) {
	s := newStore(t)
	c := &counter{ran: map[string]int{}}
	p := plan(c, nil)
	p.Units[0].Run = func(ctx context.Context) (model.CaseResult, error) {
		_, finish, err := budget.Begin(ctx, 0.05, false)
		if err != nil {
			return model.CaseResult{}, err
		}
		finish(model.Usage{CostUSD: 0.05})
		_, _, err = budget.Begin(ctx, 0.05, true)
		return model.CaseResult{}, err
	}
	o := options(s, budget.New(budget.Limits{MaxModelRuns: 1}))
	rep, err := run.Execute(context.Background(), p, o)
	if err != nil || rep.Results.Status != model.Incomplete || rep.Pending != 3 || len(rep.Results.Cases) != 0 ||
		rep.Results.ModelRuns != 1 || rep.Results.Usage == nil || rep.Results.Usage.CostUSD != 0.05 {
		t.Fatalf("%v %+v", err, rep)
	}
	o.Resume, o.Guard = true, budget.New(budget.Limits{})
	rep, err = run.Execute(context.Background(), plan(c, nil), o)
	if err != nil || rep.Results.Status != model.Complete || rep.Results.ModelRuns != 4 ||
		rep.Results.Usage == nil || rep.Results.Usage.CostUSD != 0.08 {
		t.Fatalf("%v %+v", err, rep)
	}
}

func TestResumeIgnoresARunWithOtherInputs(t *testing.T) {
	s := newStore(t)
	c := &counter{ran: map[string]int{}}
	_, _ = run.Execute(context.Background(), plan(c, nil), options(s, budget.New(budget.Limits{MaxModelRuns: 1})))
	changed := plan(c, nil)
	changed.Inputs = []string{"edited"}
	o := options(s, budget.New(budget.Limits{}))
	o.Resume = true
	rep, err := run.Execute(context.Background(), changed, o)
	if err != nil || rep.Resumed != 0 || c.ran["a"] != 2 {
		t.Fatalf("%v %+v %v", err, rep, c.ran)
	}
}

func TestBatchSizeLimitsUnitsPerInvocation(t *testing.T) {
	c := &counter{ran: map[string]int{}}
	o := options(newStore(t), budget.New(budget.Limits{}))
	o.BatchSize = 2
	rep, err := run.Execute(context.Background(), plan(c, nil), o)
	if err != nil || rep.Results.Status != model.Incomplete || rep.Results.Stop != model.StopBudget || len(rep.Results.Cases) != 2 || rep.Pending != 1 {
		t.Fatalf("%v %+v", err, rep)
	}
}

func TestUnitFaultInvalidatesTheRun(t *testing.T) {
	c := &counter{ran: map[string]int{}}
	s := newStore(t)
	rep, err := run.Execute(context.Background(), plan(c, errors.New("claude down")), options(s, budget.New(budget.Limits{})))
	if err != nil || rep.Results.Status != model.Invalid || rep.Results.Stop != model.StopInfrastructure {
		t.Fatalf("%v %+v", err, rep)
	}
	var errored model.CaseResult
	for _, cr := range rep.Results.Cases {
		if cr.Outcome == model.Errored {
			errored = cr
		}
	}
	if errored.ID != "b" || errored.Error != "b: claude down" || c.ran["c"] != 0 {
		t.Fatalf("%+v %v", errored, c.ran)
	}
	o := options(s, budget.New(budget.Limits{}))
	o.Resume = true
	again, err := run.Execute(context.Background(), plan(c, nil), o)
	if err != nil || again.Resumed != 0 || again.Results.Status != model.Complete {
		t.Fatalf("an invalid run is never resumed: %v %+v", err, again)
	}
}

func TestInterruptionSavesCompletedCasesAndAttempts(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &counter{ran: map[string]int{}}
	p := plan(c, nil)
	completed := make(chan struct{})
	first := p.Units[0].Run
	p.Units[0].Run = func(ctx context.Context) (model.CaseResult, error) {
		defer close(completed)
		return first(ctx)
	}
	p.Units[1].Run = func(ctx context.Context) (model.CaseResult, error) {
		<-completed
		_, finish, err := budget.Begin(ctx, 0.05, false)
		if err != nil {
			return model.CaseResult{}, err
		}
		finish(model.Usage{InputTokens: 7})
		cancel()
		return model.CaseResult{}, ctx.Err()
	}
	s := newStore(t)
	rep, err := run.Execute(ctx, p, options(s, budget.New(budget.Limits{})))
	if err != nil || rep.Results.Status != model.Incomplete || rep.Results.Stop != model.StopInterrupted || rep.Pending != 2 {
		t.Fatalf("interrupted run = %+v, error = %v", rep, err)
	}
	saved, found, err := s.Load(rep.Results.RunID)
	if err != nil || !found || len(saved.Cases) != 1 || saved.Cases[0].ID != "a" ||
		saved.ModelRuns != 2 || saved.Usage == nil || saved.Usage.InputTokens != 7 || saved.Usage.CostUSD != 0.01 {
		t.Fatalf("saved = %+v, found = %t, error = %v", saved, found, err)
	}
	next := options(s, budget.New(budget.Limits{}))
	next.Resume = true
	rep, err = run.Execute(context.Background(), plan(c, nil), next)
	if err != nil || rep.Results.Status != model.Complete || rep.Resumed != 1 || rep.Results.ModelRuns != 4 || c.ran["a"] != 1 {
		t.Fatalf("resumed run = %+v, error = %v, runs = %v", rep, err, c.ran)
	}
}

func TestStoreFaults(t *testing.T) {
	s := newStore(t)
	c := &counter{ran: map[string]int{}}
	_ = s.FS.WriteFile(s.File(store.RunID(model.Trigger, "skill", store.Digest("trigger", "p", "skill", "doc"))), []byte("{}"))
	o := options(s, budget.New(budget.Limits{}))
	o.Resume = true
	if _, err := run.Execute(context.Background(), plan(c, nil), o); err == nil {
		t.Fatal("an unreadable checkpoint is an error")
	}
	o.Resume = false
	o.Store.Dir = ""
	o.Store.FS = failingFS{}
	if _, err := run.Execute(context.Background(), plan(c, nil), o); err == nil {
		t.Fatal("a failed save is an error")
	}
}

func TestZeroConcurrencyRunsOneAtATime(t *testing.T) {
	c := &counter{ran: map[string]int{}}
	o := options(newStore(t), budget.New(budget.Limits{}))
	o.Concurrency = 0
	rep, err := run.Execute(context.Background(), plan(c, nil), o)
	if err != nil || rep.Results.Status != model.Complete {
		t.Fatalf("%v %+v", err, rep)
	}
}
