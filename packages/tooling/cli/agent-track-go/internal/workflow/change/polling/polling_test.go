package polling

import (
	"context"
	"errors"
	"io"
	iofs "io/fs"
	"path"
	"sort"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/changetest"
)

var _ change.Detector = Detector{}

// node is one entry of a tree: a directory, a link or a file of a size, with
// its modification time. err makes ReadDir of the directory fail, and gone
// makes Info of the entry fail as for an entry removed after it was listed.
type node struct {
	dir, link, gone bool
	size            int64
	at              time.Time
	content         string
	err             error
	readErr         error
}

// tree is an in-memory directory tree keyed by slash-separated paths.
type tree map[string]*node

var at = time.Date(2026, time.November, 26, 9, 0, 0, 0, time.UTC)

// bundle is a tree with a bundle at /b.
func bundle() tree {
	return tree{
		"/b":              {dir: true, at: at},
		"/b/plan.md":      {size: 10, at: at, content: "first plan"},
		"/b/work":         {dir: true, at: at},
		"/b/work/item.md": {size: 20, at: at},
		"/b/linked":       {link: true, at: at},
	}
}

func (t tree) OpenRead(p string) (io.ReadCloser, error) {
	n := t[p]
	if n.err != nil {
		return nil, n.err
	}
	if n.readErr != nil {
		return io.NopCloser(iotest.ErrReader(n.readErr)), nil
	}
	return io.NopCloser(strings.NewReader(n.content)), nil
}

func (t tree) ReadDir(p string) ([]iofs.DirEntry, error) {
	n, ok := t[p]
	if !ok {
		return nil, &iofs.PathError{Op: "open", Path: p, Err: iofs.ErrNotExist}
	}
	if n.err != nil {
		return nil, n.err
	}
	var out []iofs.DirEntry
	for name, child := range t {
		if path.Dir(name) == p && name != p {
			out = append(out, entry{name: path.Base(name), node: *child})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out, nil
}

type entry struct {
	name string
	node node
}

func (e entry) Name() string        { return e.name }
func (e entry) IsDir() bool         { return e.node.dir }
func (e entry) Type() iofs.FileMode { return info(e).Mode().Type() }

func (e entry) Info() (iofs.FileInfo, error) {
	if e.node.gone {
		return nil, iofs.ErrNotExist
	}
	return info(e), nil
}

type info entry

func (i info) Name() string { return i.name }
func (i info) Size() int64  { return i.node.size }
func (i info) Mode() iofs.FileMode {
	switch {
	case i.node.dir:
		return iofs.ModeDir | 0o755
	case i.node.link:
		return iofs.ModeSymlink | 0o777
	}
	return 0o644
}
func (i info) ModTime() time.Time { return i.node.at }
func (i info) IsDir() bool        { return i.node.dir }
func (i info) Sys() any           { return nil }

// run is one Detect call in its own goroutine. pending is the timer the
// detector waits for, so the test changes the tree only while it waits.
type run struct {
	clock   changetest.Clock
	tree    tree
	changes chan struct{}
	done    chan error
	cancel  context.CancelFunc
	pending changetest.Timer
}

func start(t *testing.T, files tree, root string) *run {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	r := &run{clock: changetest.NewClock(), tree: files, changes: make(chan struct{}, 16), done: make(chan error, 1), cancel: cancel}
	detector := Detector{Files: files, After: r.clock.After}
	go func() { r.done <- detector.Detect(ctx, root, func() { r.changes <- struct{}{} }) }()
	r.pending = r.wait(t)
	if len(r.changes) != 1 {
		t.Fatalf("%d changes when Detect began, want 1", len(r.changes))
	}
	<-r.changes
	return r
}

// wait receives the timer of the next comparison and checks that it is one
// Interval.
func (r *run) wait(t *testing.T) changetest.Timer {
	t.Helper()
	timer := <-r.clock.Timers
	if timer.Duration != Interval {
		t.Fatalf("waits %v, want %v", timer.Duration, Interval)
	}
	return timer
}

// poll applies edit to the tree, lets one Interval pass and reports whether
// the comparison found a change. The comparison has ended once the detector
// asks for its next timer.
func (r *run) poll(t *testing.T, edit func(tree)) bool {
	t.Helper()
	edit(r.tree)
	r.pending.Fire()
	r.pending = r.wait(t)
	switch len(r.changes) {
	case 0:
		return false
	case 1:
		<-r.changes
		return true
	}
	t.Fatalf("%d changes after one comparison", len(r.changes))
	return false
}

func (r *run) stop(t *testing.T) {
	t.Helper()
	r.cancel()
	if err := <-r.done; err != nil {
		t.Errorf("Detect = %v", err)
	}
}

func unchanged(tree) {}

func TestThePollingIntervalIsOneSecond(t *testing.T) {
	if Interval != time.Second {
		t.Errorf("Interval = %v, want one second", Interval)
	}
}

func TestEachKindOfChangeIsReportedOnce(t *testing.T) {
	for name, edit := range map[string]func(tree){
		"a file written in a new subdirectory": func(t tree) {
			t["/b/decisions"] = &node{dir: true, at: at}
			t["/b/decisions/choice.md"] = &node{size: 5, at: at}
		},
		"a file replaced by a rename with the same size": func(t tree) {
			t["/b/plan.md"] = &node{size: 10, at: at.Add(time.Millisecond)}
		},
		"an edit that keeps the size and modification time": func(t tree) {
			t["/b/plan.md"].content = "revised it"
		},
		"a file that cannot be opened": func(t tree) {
			t["/b/plan.md"].err = iofs.ErrPermission
		},
		"a file that cannot be read": func(t tree) {
			t["/b/plan.md"].readErr = iofs.ErrPermission
		},
		"a file that grows":    func(t tree) { t["/b/work/item.md"].size++ },
		"a removed file":       func(t tree) { delete(t, "/b/work/item.md") },
		"a link turned a file": func(t tree) { t["/b/linked"] = &node{at: at} },
		"a directory that becomes unreadable": func(t tree) {
			t["/b/work"].err = errors.New("permission denied")
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := start(t, bundle(), "/b")
			if r.poll(t, unchanged) {
				t.Fatal("a change in a tree that did not change")
			}
			if !r.poll(t, edit) {
				t.Fatal("the change is not reported")
			}
			if r.poll(t, unchanged) {
				t.Error("the same change reported twice")
			}
			r.stop(t)
		})
	}
}

func TestAMissingRootIsATreeOfItsOwn(t *testing.T) {
	r := start(t, tree{}, "/b")
	if r.poll(t, unchanged) {
		t.Fatal("a change while the root is missing")
	}
	if !r.poll(t, func(t tree) { t["/b"] = &node{dir: true, at: at} }) {
		t.Error("the root that appeared is not a change")
	}
	r.stop(t)
}

func TestAnEntryRemovedWhileItIsListedIsLeftOut(t *testing.T) {
	files := bundle()
	files["/b/work/item.md"].gone = true
	r := start(t, files, "/b")
	if r.poll(t, func(t tree) { delete(t, "/b/work/item.md") }) {
		t.Error("the removal of an entry the fingerprint left out is a change")
	}
	r.stop(t)
}
