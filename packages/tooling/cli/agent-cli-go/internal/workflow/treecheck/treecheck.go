// Package treecheck is the port through which the workflow core checks whether
// the verdict of a work item still describes its work, and the rules that
// choose what to check. It names no version-control technology: each adapter
// serves the hashes of one method, and the composition root hands the Checker
// one adapter for each method it serves. The method none has no adapter,
// because work without version control has no hash. A check reads the bundle
// model only and writes nothing to the bundle.
package treecheck

import (
	"context"
	"fmt"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Adapter finds and hashes the work of items for one hash method. It writes
// nothing to the repository.
type Adapter interface {
	// Worktree finds the worktree that the notes of an item name and, when its
	// repository lists it there, takes its content hash.
	Worktree(ctx context.Context, w Worktree) (Found, error)
	// Delivered returns the revision on the main line of the repository that
	// holds bundle whose change against its parent has the change hash change,
	// or "" when no revision has.
	Delivered(ctx context.Context, bundle, change string) (string, error)
}

// Worktree is the worktree of an item as its implementation notes record it.
type Worktree struct {
	// Bundle is the bundle directory. A relative Path resolves against the
	// root of the checkout that holds the bundle.
	Bundle string
	Path   string
	Branch string
}

// Presence tells where an adapter found the worktree of an item.
type Presence string

const (
	// Present is a worktree that its repository lists at the recorded path.
	Present Presence = "present"
	// Moved is a worktree that is not where the notes record it: the
	// repository lists the branch at another path, or the path is not a
	// worktree that the repository lists.
	Moved Presence = "moved"
	// Gone is a worktree that no longer exists.
	Gone Presence = "gone"
)

// Found is what an adapter found of the worktree of an item. Hash is the
// content hash of a Present worktree. Path is the recorded path resolved, or
// for a Moved worktree the path the repository lists for its branch when
// there is one. Reason says why a Moved worktree was not hashed.
type Found struct {
	Presence Presence
	Hash     string
	Path     string
	Reason   string
}

// State tells what a check of a work item found.
type State string

const (
	// NotChecked is a check that could not be made, such as for a method that
	// no adapter serves; Reason says why.
	NotChecked State = "not-checked"
	// NotCheckable is an item whose verdict holds no hash a check could
	// compare: there is no verdict, no version control served the work, or the
	// worktree is gone and the verdict records no change hash.
	NotCheckable State = "not-checkable"
	// Hashed is a worktree whose content hash was taken; the proof of the
	// item compares Current with the verdict.
	Hashed State = "hashed"
	// Elsewhere is a worktree that is not where the notes record it.
	Elsewhere State = "elsewhere"
	// Delivered is a worktree that no longer exists and a Revision on the
	// main line whose change hash equals the verdict's.
	Delivered State = "delivered"
	// NotProvable is a worktree that no longer exists and no revision on the
	// main line with the verdict's change hash, as after a rebase that
	// resolved conflicts.
	NotProvable State = "not-provable"
)

// Result is one check of a work item at the instant At. Current is the hash
// the proof of the item compares with the verdict: the content hash of a
// Hashed worktree, the change hash of a Delivered revision, the kind alone for
// NotCheckable so that the proof agrees, and the zero Current otherwise, which
// the proof reads as not checked. The zero Result is an item nobody checked.
type Result struct {
	State    State
	Current  progress.Current
	Revision string
	Path     string
	Reason   string
	At       time.Time
}

// Clock is the time of a check.
type Clock interface{ Now() time.Time }

// Checker checks the work items of a bundle through the adapter of the hash
// method of each verdict.
type Checker struct {
	Adapters map[workflow.HashMethod]Adapter
	Clock    Clock
}

// Bundle checks every work item of the model of the bundle at the directory
// bundle that is not deprecated, by concept ID.
func (c Checker) Bundle(ctx context.Context, m workflow.Model, bundle string) map[workflow.ConceptID]Result {
	out := map[workflow.ConceptID]Result{}
	for _, work := range m.WorkItems {
		if work.Kind == workflow.Item && work.Header.Status != workflow.Deprecated {
			out[work.ID] = c.item(ctx, progress.Of(m, work), bundle)
		}
	}
	return out
}

// Item checks the work item id of the model of the bundle at the directory
// bundle, and reports false when the model has no work item id.
func (c Checker) Item(ctx context.Context, m workflow.Model, bundle string, id workflow.ConceptID) (Result, bool) {
	for _, work := range m.WorkItems {
		if work.ID == id && work.Kind == workflow.Item {
			return c.item(ctx, progress.Of(m, work), bundle), true
		}
	}
	return Result{}, false
}

func (c Checker) item(ctx context.Context, item progress.Item, bundle string) Result {
	r := c.check(ctx, item, bundle)
	r.At = c.Clock.Now()
	return r
}

func (c Checker) check(ctx context.Context, item progress.Item, bundle string) Result {
	v := item.Verdict
	switch {
	case v == nil:
		return Result{State: NotCheckable, Reason: "the item has no verdict"}
	case v.WorktreeHashMethod == workflow.HashNone:
		return Result{State: NotCheckable, Current: progress.Current{Target: progress.Worktree}, Reason: "no version control served the work, so the verdict records no hash"}
	}
	adapter, reason := c.adapter(v.WorktreeHashMethod)
	if adapter == nil {
		return Result{State: NotChecked, Reason: reason}
	}
	if item.Notes == nil || item.Notes.Worktree == "" {
		return Result{State: NotChecked, Reason: "no implementation notes record the worktree of the item"}
	}
	found, err := adapter.Worktree(ctx, Worktree{Bundle: bundle, Path: item.Notes.Worktree, Branch: item.Notes.Branch})
	if err != nil {
		return Result{State: NotChecked, Reason: "the worktree could not be checked: " + err.Error()}
	}
	switch found.Presence {
	case Present:
		return Result{State: Hashed, Current: progress.Current{Target: progress.Worktree, Method: v.WorktreeHashMethod, Hash: found.Hash}, Path: found.Path}
	case Moved:
		return Result{State: Elsewhere, Path: found.Path, Reason: found.Reason}
	case Gone:
		return c.delivery(ctx, *v, bundle)
	}
	return Result{State: NotChecked, Reason: fmt.Sprintf("the adapter for %q found the worktree in the unknown presence %q", v.WorktreeHashMethod, found.Presence)}
}

// delivery searches the main line for the change of a verdict whose worktree
// no longer exists.
func (c Checker) delivery(ctx context.Context, v workflow.Verdict, bundle string) Result {
	if v.ChangeHashMethod == workflow.HashNone || v.ChangeHash == "" {
		return Result{State: NotCheckable, Current: progress.Current{Target: progress.Change}, Reason: "the worktree no longer exists and the verdict records no change hash"}
	}
	adapter, reason := c.adapter(v.ChangeHashMethod)
	if adapter == nil {
		return Result{State: NotChecked, Reason: "the worktree no longer exists and " + reason}
	}
	revision, err := adapter.Delivered(ctx, bundle, v.ChangeHash)
	switch {
	case err != nil:
		return Result{State: NotChecked, Reason: "the worktree no longer exists and the main line could not be searched: " + err.Error()}
	case revision == "":
		return Result{State: NotProvable, Reason: "the worktree no longer exists and no revision on the main line has the change hash of the verdict"}
	}
	return Result{State: Delivered, Current: progress.Current{Target: progress.Change, Method: v.ChangeHashMethod, Hash: v.ChangeHash}, Revision: revision}
}

// adapter returns the adapter of method, or nil and the reason there is none.
func (c Checker) adapter(method workflow.HashMethod) (Adapter, string) {
	if method == "" {
		return nil, "the verdict names no hash method"
	}
	if adapter, served := c.Adapters[method]; served {
		return adapter, ""
	}
	return nil, fmt.Sprintf("no tree-check adapter serves hashes made by %q", method)
}
