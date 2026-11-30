// Package treechecktest holds the test doubles of the tree check: an adapter
// that answers from maps and records what it is asked, and a fixed clock.
package treechecktest

import (
	"context"
	"time"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

// Adapter answers Worktree from Worktrees by the recorded path, a path it does
// not hold being Gone, and Delivered from Revisions by the change hash. A set
// WorktreeErr or DeliveredErr fails the call instead. Asked and Searched hold
// every call in order.
type Adapter struct {
	Worktrees    map[string]treecheck.Found
	WorktreeErr  error
	Revisions    map[string]string
	DeliveredErr error
	Asked        []treecheck.Worktree
	Searched     []Search
}

// Search is one call of Delivered.
type Search struct {
	Bundle string
	Change string
}

// Worktree records w and answers from Worktrees.
func (a *Adapter) Worktree(_ context.Context, w treecheck.Worktree) (treecheck.Found, error) {
	a.Asked = append(a.Asked, w)
	if a.WorktreeErr != nil {
		return treecheck.Found{}, a.WorktreeErr
	}
	if found, held := a.Worktrees[w.Path]; held {
		return found, nil
	}
	return treecheck.Found{Presence: treecheck.Gone, Path: w.Path}, nil
}

// Delivered records the search and answers from Revisions.
func (a *Adapter) Delivered(_ context.Context, bundle, change string) (string, error) {
	a.Searched = append(a.Searched, Search{Bundle: bundle, Change: change})
	if a.DeliveredErr != nil {
		return "", a.DeliveredErr
	}
	return a.Revisions[change], nil
}

// Clock is a clock that always reads At.
type Clock struct{ At time.Time }

// Now returns At.
func (c Clock) Now() time.Time { return c.At }
