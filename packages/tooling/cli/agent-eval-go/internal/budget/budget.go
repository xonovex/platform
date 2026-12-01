// Package budget bounds the model work of one invocation. A run asks the guard
// before it starts a model run and tells it what the run cost, so a loop over
// many cases stops at the limit instead of after it.
package budget

import (
	"context"
	"errors"
	"fmt"
	"sync"

	evalsection "github.com/xonovex/platform/packages/library/shared-config-go/pkg/section/eval"

	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

// ErrExceeded reports that the next model runs would pass a limit.
var ErrExceeded = errors.New("budget exceeded")

// Limits are the ceilings of one invocation. A zero value means the default.
type Limits struct {
	MaxModelRuns int
	MaxCostUSD   float64
}

// Resolve fills the zero members with the ceilings of the eval section.
func (l Limits) Resolve() Limits {
	if l.MaxModelRuns <= 0 {
		l.MaxModelRuns = evalsection.DefaultMaxModelRuns
	}
	if l.MaxCostUSD <= 0 {
		l.MaxCostUSD = evalsection.DefaultMaxCostUSD
	}
	return l
}

// Guard counts model runs and cost against the limits. It is safe for
// concurrent use.
type Guard struct {
	mu       sync.Mutex
	limits   Limits
	reserved int
	runs     int
	spent    model.Usage
	inFlight float64
	changed  chan struct{}
}

// New returns a guard for the limits, with zero members defaulted.
func New(limits Limits) *Guard {
	return &Guard{limits: limits.Resolve(), changed: make(chan struct{})}
}

// Reserve keeps the first attempt of every request in a unit within the run cap.
func (g *Guard) Reserve(runs int) (*Reservation, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.runs+g.reserved+runs > g.limits.MaxModelRuns {
		return nil, fmt.Errorf("%w: %d model runs used or reserved of %d, %d more asked", ErrExceeded, g.runs+g.reserved, g.limits.MaxModelRuns, runs)
	}
	if g.spent.CostUSD >= g.limits.MaxCostUSD {
		return nil, fmt.Errorf("%w: $%.4f spent of $%.2f", ErrExceeded, g.spent.CostUSD, g.limits.MaxCostUSD)
	}
	g.reserved += runs
	return &Reservation{guard: g, remaining: runs}, nil
}

type Reservation struct {
	guard     *Guard
	remaining int
}

type reservationKey struct{}

func (r *Reservation) Context(ctx context.Context) context.Context {
	return context.WithValue(ctx, reservationKey{}, r)
}

// Release returns the places for requests that did not start.
func (r *Reservation) Release() {
	r.guard.mu.Lock()
	defer r.guard.mu.Unlock()
	r.guard.reserved -= r.remaining
	r.remaining = 0
}

// Begin authorizes one attempt and returns its spend cap and completion function.
// A retry uses a new place so it cannot consume a later request's reservation.
func Begin(ctx context.Context, capUSD float64, retry bool) (float64, func(model.Usage), error) {
	r, _ := ctx.Value(reservationKey{}).(*Reservation)
	if r == nil {
		return capUSD, func(model.Usage) {}, nil
	}
	g := r.guard
	for {
		if err := ctx.Err(); err != nil {
			return 0, nil, err
		}
		g.mu.Lock()
		if available := g.limits.MaxCostUSD - g.spent.CostUSD - g.inFlight; available > 1e-9 {
			cap, finish, err := r.beginLocked(capUSD, available, retry)
			g.mu.Unlock()
			return cap, finish, err
		}
		if g.inFlight == 0 {
			g.mu.Unlock()
			return 0, nil, fmt.Errorf("%w: invocation spend cap reached", ErrExceeded)
		}
		changed := g.changed
		g.mu.Unlock()
		select {
		case <-ctx.Done():
			return 0, nil, ctx.Err()
		case <-changed:
		}
	}
}

func (r *Reservation) beginLocked(capUSD, available float64, retry bool) (float64, func(model.Usage), error) {
	g := r.guard
	if !retry && r.remaining > 0 {
		r.remaining--
		g.reserved--
	} else if g.runs+g.reserved >= g.limits.MaxModelRuns {
		return 0, nil, fmt.Errorf("%w: no model runs left for another attempt", ErrExceeded)
	}
	if capUSD <= 0 || capUSD > available {
		capUSD = available
	}
	g.runs++
	g.inFlight += capUSD
	return capUSD, func(usage model.Usage) {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.spent = g.spent.Add(usage)
		g.inFlight -= capUSD
		if g.inFlight < 1e-9 {
			g.inFlight = 0
		}
		close(g.changed)
		g.changed = make(chan struct{})
	}, nil
}

// Spent returns the attempts charged to the budget and their reported usage.
func (g *Guard) Spent() (int, model.Usage) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.runs, g.spent
}
