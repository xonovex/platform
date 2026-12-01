package budget_test

import (
	"context"
	"errors"
	"testing"

	evalsection "github.com/xonovex/platform/packages/library/shared-config-go/pkg/section/eval"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/budget"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

func TestDefaults(t *testing.T) {
	l := budget.Limits{}.Resolve()
	if l.MaxModelRuns != evalsection.DefaultMaxModelRuns || l.MaxCostUSD != evalsection.DefaultMaxCostUSD {
		t.Fatalf("%+v", l)
	}
	kept := budget.Limits{MaxModelRuns: 3, MaxCostUSD: 0.5}.Resolve()
	if kept.MaxModelRuns != 3 || kept.MaxCostUSD != 0.5 {
		t.Fatalf("%+v", kept)
	}
}

func TestRetriesCannotUseTheNextRequestsReservation(t *testing.T) {
	g := budget.New(budget.Limits{MaxModelRuns: 2})
	first, err := g.Reserve(1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := g.Reserve(1)
	if err != nil {
		t.Fatal(err)
	}
	ctx := first.Context(context.Background())
	_, finish, err := budget.Begin(ctx, 0.1, false)
	if err != nil {
		t.Fatal(err)
	}
	finish(model.Usage{})
	if _, _, err := budget.Begin(ctx, 0.1, true); !errors.Is(err, budget.ErrExceeded) {
		t.Fatalf("retry error = %v", err)
	}
	_, finish, err = budget.Begin(second.Context(context.Background()), 0.1, false)
	if err != nil {
		t.Fatal(err)
	}
	finish(model.Usage{})
	if runs, _ := g.Spent(); runs != 2 {
		t.Fatal(runs)
	}
}

func TestAttemptsUseOnlyTheRemainingSpendCap(t *testing.T) {
	g := budget.New(budget.Limits{MaxCostUSD: 0.10})
	reservation, err := g.Reserve(1)
	if err != nil {
		t.Fatal(err)
	}
	ctx := reservation.Context(context.Background())
	cap, finish, err := budget.Begin(ctx, 0.06, false)
	if err != nil || cap != 0.06 {
		t.Fatalf("cap = %.4f, error = %v", cap, err)
	}
	finish(model.Usage{CostUSD: cap, InputTokens: 1})
	cap, finish, err = budget.Begin(ctx, 0.06, true)
	if err != nil || cap < 0.03999 || cap > 0.04001 {
		t.Fatalf("cap = %.4f, error = %v", cap, err)
	}
	finish(model.Usage{CostUSD: cap, OutputTokens: 2})
	if _, _, err := budget.Begin(ctx, 0.06, true); !errors.Is(err, budget.ErrExceeded) {
		t.Fatalf("%v", err)
	}
	if runs, usage := g.Spent(); runs != 2 || usage.InputTokens != 1 || usage.OutputTokens != 2 || usage.CostUSD != 0.10 {
		t.Fatalf("%d, %+v", runs, usage)
	}
	if _, err := g.Reserve(1); !errors.Is(err, budget.ErrExceeded) {
		t.Fatal(err)
	}
}

func TestReleaseReturnsUnusedAttempts(t *testing.T) {
	g := budget.New(budget.Limits{MaxModelRuns: 1})
	first, err := g.Reserve(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Reserve(1); !errors.Is(err, budget.ErrExceeded) {
		t.Fatal(err)
	}
	first.Release()
	if _, err := g.Reserve(1); err != nil {
		t.Fatal(err)
	}
	cap, finish, err := budget.Begin(context.Background(), 0.05, false)
	if err != nil || cap != 0.05 {
		t.Fatalf("cap = %.4f, error = %v", cap, err)
	}
	finish(model.Usage{})
}

type observedContext struct {
	context.Context
	waiting chan<- struct{}
}

func (c observedContext) Done() <-chan struct{} {
	c.waiting <- struct{}{}
	return c.Context.Done()
}

func TestAnAttemptCanWaitForReservedSpendOrCancel(t *testing.T) {
	for _, cancelWaiting := range []bool{false, true} {
		g := budget.New(budget.Limits{MaxCostUSD: 0.10})
		r, err := g.Reserve(2)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(r.Context(context.Background()))
		_, finish, err := budget.Begin(ctx, 0, false)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		waiting := make(chan struct{})
		result := make(chan error, 1)
		go func() {
			_, finish, err := budget.Begin(observedContext{Context: ctx, waiting: waiting}, 0.05, false)
			if err == nil {
				finish(model.Usage{})
			}
			result <- err
		}()
		<-waiting
		if cancelWaiting {
			cancel()
			if err := <-result; !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			if _, _, err := budget.Begin(ctx, 0.05, false); !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		}
		finish(model.Usage{})
		if !cancelWaiting {
			if err := <-result; err != nil {
				cancel()
				t.Fatal(err)
			}
		}
		cancel()
	}
}
