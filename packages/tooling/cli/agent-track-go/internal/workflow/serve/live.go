package serve

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"sync"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	agentworkflow "github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

// errUnknown reports a check of a bundle or an item that the latest valid
// read does not hold.
var errUnknown = errors.New("the viewer shows no such bundle or work item")

// state is one published Snapshot. Version counts the reads the server
// published, so a page and an event name the same read by one number.
type state struct {
	snapshot snapshot.Snapshot
	version  uint64
}

// bundle returns the bundle of the Snapshot with the member name, which is
// empty for a lone bundle.
func (s state) bundle(name string) (snapshot.Bundle, bool) {
	for _, b := range s.snapshot.Bundles {
		if b.Name == name {
			return b, true
		}
	}
	return snapshot.Bundle{}, false
}

// live holds the latest Snapshot and the results of the tree checks, and tells
// each waiting event stream when a new Snapshot is published. One read runs
// at a time, so each read folds into the one before it.
type live struct {
	snapshots Snapshots
	checker   Checker
	request   agentworkflow.Request

	reading   sync.Mutex
	mu        sync.Mutex
	latest    state
	checks    snapshot.Checks
	published chan struct{}
}

func newLive(snapshots Snapshots, checker Checker, request agentworkflow.Request) *live {
	return &live{snapshots: snapshots, checker: checker, request: request, checks: snapshot.Checks{}, published: make(chan struct{})}
}

// current returns the latest state and a channel that is closed when the next
// one is published.
func (l *live) current() (state, <-chan struct{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.latest, l.published
}

// refresh reads the bundle again and publishes the Snapshot. A read that
// fails, or that shows nothing the latest Snapshot does not, publishes
// nothing, so a page does not update for the read the detector makes as it
// begins.
func (l *live) refresh() error {
	l.reading.Lock()
	defer l.reading.Unlock()
	l.mu.Lock()
	previous, checks := l.latest.snapshot, l.checks
	l.mu.Unlock()
	next, err := l.snapshots.Snapshot(l.request, previous, checks)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.latest.version > 0 && snapshot.Same(l.latest.snapshot, next) {
		return nil
	}
	l.latest = state{snapshot: next, version: l.latest.version + 1}
	close(l.published)
	l.published = make(chan struct{})
	return nil
}

// check makes the tree check of the item of the bundle with the member name,
// or of every current item of it when item is empty, keeps the results for
// every later read and reads the bundle again.
func (l *live) check(ctx context.Context, name string, item workflow.ConceptID) error {
	latest, _ := l.current()
	b, found := latest.bundle(name)
	if !found || b.View == nil {
		return errUnknown
	}
	directory := filepath.FromSlash(b.Path)
	results := map[workflow.ConceptID]treecheck.Result{}
	if item == "" {
		results = l.checker.Bundle(ctx, b.View.Model, directory)
	} else if result, found := l.checker.Item(ctx, b.View.Model, directory, item); found {
		results[item] = result
	} else {
		return errUnknown
	}
	l.mu.Lock()
	checks := maps.Clone(l.checks)
	merged := maps.Clone(checks[b.Path])
	if merged == nil {
		merged = map[workflow.ConceptID]treecheck.Result{}
	}
	maps.Copy(merged, results)
	checks[b.Path] = merged
	l.checks = checks
	l.mu.Unlock()
	return l.refresh()
}
