package workflow

import (
	"errors"
	iofs "io/fs"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/workflowtest"
)

// timedHost gives each file the modification time in times, and the zero time
// to the others. A path in later answers its first reads as the fake does and
// every read after them with the error, so a fault can strike after the
// library has read the bundle, while the times are taken.
type timedHost struct {
	*oshosttest.Fake
	times map[string]time.Time
	later map[string]*fault
}

type fault struct {
	reads int
	err   error
}

func (h timedHost) strike(p string) error {
	f := h.later[p]
	if f == nil {
		return nil
	}
	if f.reads > 0 {
		f.reads--
		return nil
	}
	return f.err
}

func (h timedHost) Stat(p string) (iofs.FileInfo, error) {
	if err := h.strike(p); err != nil {
		return nil, err
	}
	info, err := h.Fake.Stat(p)
	if err != nil {
		return nil, err
	}
	return timedInfo{FileInfo: info, at: h.times[p]}, nil
}

func (h timedHost) ReadPrefix(p string, limit int) ([]byte, error) {
	if err := h.strike(p); err != nil {
		return nil, err
	}
	return h.Fake.ReadPrefix(p, limit)
}

func (h timedHost) ReadDir(p string) ([]iofs.DirEntry, error) {
	if err := h.strike(p); err != nil {
		return nil, err
	}
	return h.Fake.ReadDir(p)
}

type timedInfo struct {
	iofs.FileInfo
	at time.Time
}

func (i timedInfo) ModTime() time.Time { return i.at }

var (
	// beforeTheLog is older than every log entry of the fixtures, and
	// afterTheLog newer than the latest one of order-refunds, at
	// 2026-11-15T10:00:00Z.
	beforeTheLog = time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)
	afterTheLog  = time.Date(2026, time.November, 15, 10, 5, 0, 0, time.UTC)
)

// fixtureHost holds the fixture name under /work/plans, every file of it
// written before the latest log entry.
func fixtureHost(t *testing.T, name string) timedHost {
	t.Helper()
	files, err := workflowtest.Files(name)
	if err != nil {
		t.Fatal(err)
	}
	host := timedHost{Fake: newHost("/work/plans/"+name, files), times: map[string]time.Time{}, later: map[string]*fault{}}
	for p := range files {
		host.times["/work/plans/"+name+"/"+p] = beforeTheLog
	}
	return host
}

func snapshotPlugins(t *testing.T) *plugins { return &plugins{tree: pluginTree(t, schemas(""))} }

func TestSnapshotMarksARunInProgressWhenAFileChangesBetweenReads(t *testing.T) {
	host := fixtureHost(t, "order-refunds")
	host.AddLink("/work/plans/order-refunds/work/latest.md", "refund-api-k3ne.md")
	r := reader(host, snapshotPlugins(t))
	request := Request{Bundle: "plans/order-refunds"}
	decision := "/work/plans/order-refunds/decisions/ledger-owner-m3ab.md"
	snapshotOf := func(previous snapshot.Snapshot) snapshot.Snapshot {
		s, _ := r.Snapshot(request, previous, nil)
		return s
	}

	first := snapshotOf(snapshot.Snapshot{})
	if len(first.Bundles) != 1 || first.Bundles[0].State() != snapshot.Valid || !first.At.Equal(host.Clock) || first.Bundles[0].RunInProgress() {
		t.Errorf("at %v, run in progress %v; want the clock of the host and no run", first.At, first.Bundles[0].RunInProgress())
	}

	host.times["/work/plans/order-refunds/log.md"] = afterTheLog
	second := snapshotOf(first)
	if second.Bundles[0].RunInProgress() {
		t.Errorf("run since %v; want no run when only the generated log is newer", second.Bundles[0].RunChange)
	}

	host.times[decision] = afterTheLog
	third := snapshotOf(second)
	if !third.Bundles[0].RunInProgress() {
		t.Error("want a run in progress after a decision is written")
	}

	fourth := snapshotOf(third)
	if !fourth.Bundles[0].RunInProgress() || !fourth.Bundles[0].RunChange.Equal(third.Bundles[0].RunChange) {
		t.Errorf("run since %v; want the run kept by an unchanged read", fourth.Bundles[0].RunChange)
	}

	entry := "/work/plans/order-refunds/log/2026-11-15-recording-handoff-b2c3.md"
	host.AddFile(entry, "---\ntype: Workflow Log Entry\nschema: workflow/log-entry/1\ntitle: Later run\ndescription: Later run.\ngenerated: {by: recording-handoff/7.0.0, at: 2026-11-15T10:10:00Z}\nskill: recording-handoff\naction: Initialization\n---\n\nLater run.\n", 0o644)
	host.times[entry] = afterTheLog.Add(5 * time.Minute)
	fifth := snapshotOf(fourth)
	if fifth.Bundles[0].State() != snapshot.Valid || fifth.Bundles[0].RunInProgress() {
		t.Errorf("state %s, run since %v; want the run cleared by a newer log entry", fifth.Bundles[0].State(), fifth.Bundles[0].RunChange)
	}
}

func TestSnapshotKeepsTheLastValidViewOfABundle(t *testing.T) {
	host := fixtureHost(t, "order-refunds")
	r := reader(host, snapshotPlugins(t))
	request := Request{Bundle: "plans/order-refunds"}
	checks := snapshot.Checks{"plans/order-refunds": {"work/refund-email-c5rt": {State: treecheck.Hashed, Current: progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: "d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4"}}}}
	first, err := r.Snapshot(request, snapshot.Snapshot{}, checks)
	if err != nil || first.Bundles[0].View.Counts.Classes[snapshot.Changed] != 1 {
		t.Fatalf("snapshot %+v, error %v; want the check of the email item to apply", first, err)
	}

	host.AddFile("/work/plans/order-refunds/plan.md", "no frontmatter\n", 0o644)
	host.Clock = host.Clock.Add(time.Minute)
	second, err := r.Snapshot(request, first, checks)
	b := second.Bundles[0]
	if err != nil || b.State() != snapshot.OutOfDate || b.View != first.Bundles[0].View || !b.OutOfDateSince.Equal(host.Clock) || len(b.Findings) == 0 {
		t.Errorf("bundle %+v, error %v; want the last valid view marked out of date", b, err)
	}

	never, err := reader(host, snapshotPlugins(t)).Snapshot(request, snapshot.Snapshot{}, nil)
	if err != nil || never.Bundles[0].State() != snapshot.Invalid || never.Bundles[0].View != nil {
		t.Errorf("never valid: %+v, error %v", never.Bundles[0], err)
	}
}

func TestSnapshotOfAFamilyFollowsTheRoadmap(t *testing.T) {
	host := fixtureHost(t, "shop")
	s, err := reader(host, snapshotPlugins(t)).Snapshot(Request{Bundle: "plans/shop"}, snapshot.Snapshot{}, nil)
	if err != nil || s.Family == nil || s.Family.State() != snapshot.Valid || len(s.Bundles) != 2 {
		t.Fatalf("snapshot %+v, error %v", s, err)
	}
	if s.Bundles[0].Path != "plans/shop/payments-api" || s.Bundles[1].Path != "plans/shop/checkout-ui" {
		t.Errorf("bundles %q, %q; want the order of the roadmap", s.Bundles[0].Path, s.Bundles[1].Path)
	}
	for _, b := range s.Bundles {
		if b.State() != snapshot.Valid || b.RunInProgress() {
			t.Errorf("bundle %s: state %s, run in progress %v", b.Path, b.State(), b.RunInProgress())
		}
	}
}

func TestSnapshotLeavesOutAFileThatIsRemovedWhileItsTimesAreTaken(t *testing.T) {
	host := fixtureHost(t, "order-refunds")
	host.later["/work/plans/order-refunds/decisions"] = &fault{reads: 1, err: iofs.ErrNotExist}
	host.later["/work/plans/order-refunds/plan.md"] = &fault{err: iofs.ErrNotExist}
	s, err := reader(host, snapshotPlugins(t)).Snapshot(Request{Bundle: "plans/order-refunds"}, snapshot.Snapshot{}, nil)
	if err != nil || s.Bundles[0].State() != snapshot.Valid {
		t.Errorf("snapshot %+v, error %v; want the removed files left out", s, err)
	}
}

// diagramHost is the fixture order-refunds with a diagrams directory that
// holds an image, a Git LFS pointer, a link and a directory.
func diagramHost(t *testing.T) timedHost {
	t.Helper()
	host := fixtureHost(t, "order-refunds")
	diagrams := "/work/plans/order-refunds/diagrams/"
	host.AddFile(diagrams+"flow.svg", "<svg xmlns=\"http://www.w3.org/2000/svg\"/>", 0o644)
	host.AddFile(diagrams+"order.png", lfsPointer+"oid sha256:4d7a\nsize 12345\n", 0o644)
	host.AddFile(diagrams+"short.txt", "version", 0o644)
	host.AddLink(diagrams+"linked.svg", "flow.svg")
	host.AddDir(diagrams + "sources")
	return host
}

func TestSnapshotListsTheRegularDiagramFilesAndMarksEachGitLFSPointer(t *testing.T) {
	s, err := reader(diagramHost(t), snapshotPlugins(t)).Snapshot(Request{Bundle: "plans/order-refunds"}, snapshot.Snapshot{}, nil)
	if err != nil || s.Bundles[0].View == nil {
		t.Fatalf("snapshot %+v, error %v", s, err)
	}
	want := []snapshot.Diagram{{Name: "flow.svg"}, {Name: "order.png", Pointer: true}, {Name: "short.txt"}}
	if got := s.Bundles[0].View.Diagrams; !reflect.DeepEqual(got, want) {
		t.Errorf("diagrams %+v, want %+v", got, want)
	}
}

func TestSnapshotLeavesOutADiagramThatIsRemovedWhileItIsRead(t *testing.T) {
	for name, path := range map[string]string{
		// The loader and the times read the directory before the diagrams do.
		"the directory": "/work/plans/order-refunds/diagrams",
		// The times take the modification time of the file first.
		"a file": "/work/plans/order-refunds/diagrams/flow.svg",
	} {
		t.Run(name, func(t *testing.T) {
			host := diagramHost(t)
			reads := 1
			if name == "the directory" {
				reads = 2
			}
			host.later[path] = &fault{reads: reads, err: iofs.ErrNotExist}
			s, err := reader(host, snapshotPlugins(t)).Snapshot(Request{Bundle: "plans/order-refunds"}, snapshot.Snapshot{}, nil)
			if err != nil || s.Bundles[0].View == nil {
				t.Fatalf("snapshot %+v, error %v", s, err)
			}
			for _, d := range s.Bundles[0].View.Diagrams {
				if d.Name == "flow.svg" || (name == "the directory" && d.Name != "") {
					t.Errorf("diagrams %+v keep a removed file", s.Bundles[0].View.Diagrams)
				}
			}
		})
	}
}

func TestSnapshotErrors(t *testing.T) {
	faultAfter := func(reads int) *fault { return &fault{reads: reads, err: errors.New("disk fault")} }
	tests := []struct {
		name    string
		bundle  string
		path    string
		fault   *fault
		message string
	}{
		{"unreadable family", "plans/shop", "/work/plans/shop", faultAfter(0), "disk fault"},
		{"unreadable bundle", "plans/order-refunds", "/work/plans/order-refunds/work", faultAfter(0), "disk fault"},
		{"unreadable directory of a bundle", "plans/order-refunds", "/work/plans/order-refunds/work", faultAfter(1), "disk fault"},
		{"unreadable file of a bundle", "plans/order-refunds", "/work/plans/order-refunds/plan.md", faultAfter(0), "disk fault"},
		{"unreadable directory of a member", "plans/shop", "/work/plans/shop/checkout-ui/decisions", faultAfter(1), "disk fault"},
		{"unreadable diagrams directory", "plans/order-refunds", "/work/plans/order-refunds/diagrams", faultAfter(2), "disk fault"},
		{"unreadable diagram", "plans/order-refunds", "/work/plans/order-refunds/diagrams/flow.svg", faultAfter(1), "disk fault"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := fixtureHost(t, strings.Split(tt.bundle, "/")[1])
			if strings.Contains(tt.path, "diagrams") {
				host = diagramHost(t)
			}
			host.later[tt.path] = tt.fault
			s, err := reader(host, snapshotPlugins(t)).Snapshot(Request{Bundle: tt.bundle}, snapshot.Snapshot{}, nil)
			if err == nil || !strings.Contains(err.Error(), tt.message) || s.Bundles != nil {
				t.Errorf("snapshot %+v, error %v, want %q", s, err, tt.message)
			}
		})
	}
	outdated := &plugins{tree: pluginTree(t, map[string]string{"skills/writing-plan/assets/schemas/plan.schema.json": workflowtest.Schema("plan")})}
	_, err := reader(fixtureHost(t, "order-refunds"), outdated).Snapshot(Request{Bundle: "plans/nope"}, snapshot.Snapshot{}, nil)
	var stop OutdatedSchemasError
	if !errors.As(err, &stop) || stop.Plugin != DefaultPlugin {
		t.Errorf("error %v, want outdated schemas before the missing bundle is read", err)
	}
}
