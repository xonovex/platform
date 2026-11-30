package watching

import (
	"context"
	"errors"
	iofs "io/fs"
	"reflect"
	"syscall"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/changetest"
)

var _ change.Detector = Detector{}

// bundle is a fake host with a bundle at /b: two directories, a file and a
// link to a directory outside it.
func bundle() *oshosttest.Fake {
	host := oshosttest.New()
	host.AddFile("/b/plan.md", "plan", 0o644)
	host.AddFile("/b/work/item.md", "item", 0o644)
	host.AddDir("/elsewhere/inside")
	host.AddLink("/b/linked", "/elsewhere")
	return host
}

// run is one Detect call in its own goroutine.
type run struct {
	clock    changetest.Clock
	notifier *changetest.Notifier
	host     *oshosttest.Fake
	changes  chan struct{}
	done     chan error
	cancel   context.CancelFunc
}

func start(host *oshosttest.Fake, root string, notifier *changetest.Notifier, openErr error) *run {
	ctx, cancel := context.WithCancel(context.Background())
	r := &run{clock: changetest.NewClock(), notifier: notifier, host: host, changes: make(chan struct{}, 16), done: make(chan error, 1), cancel: cancel}
	detector := Detector{
		Dirs:  host,
		Open:  func() (Notifier, error) { return notifier, openErr },
		After: r.clock.After,
	}
	go func() { r.done <- detector.Detect(ctx, root, func() { r.changes <- struct{}{} }) }()
	return r
}

// begun waits for the call that Detect makes once it watches.
func (r *run) begun(t *testing.T) {
	t.Helper()
	select {
	case <-r.changes:
	case err := <-r.done:
		t.Fatalf("Detect returned %v before it began", err)
	}
}

// timer receives the next timer and checks its duration.
func (r *run) timer(t *testing.T, want time.Duration) changetest.Timer {
	t.Helper()
	timer := <-r.clock.Timers
	if timer.Duration != want {
		t.Fatalf("timer of %v, want %v", timer.Duration, want)
	}
	return timer
}

// burst feeds an event that starts a burst and returns its two timers.
func (r *run) burst(t *testing.T, event fsnotify.Event) (settle, longest changetest.Timer) {
	t.Helper()
	r.notifier.Feed <- event
	return r.timer(t, Settle), r.timer(t, Longest)
}

// stop ends the run and checks that it returned nil and closed the notifier.
func (r *run) stop(t *testing.T) {
	t.Helper()
	r.cancel()
	if err := <-r.done; err != nil {
		t.Errorf("Detect = %v", err)
	}
	if !r.notifier.Closed {
		t.Error("the notifier is open")
	}
	if len(r.changes) != 0 {
		t.Errorf("%d changes left unread", len(r.changes))
	}
}

// failed waits for Detect to fail and checks that it reported no change.
func (r *run) failed(t *testing.T) error {
	t.Helper()
	err := <-r.done
	if err == nil {
		t.Fatal("Detect returned nil")
	}
	if !r.notifier.Closed {
		t.Error("the notifier is open")
	}
	return err
}

func TestItWatchesEveryDirectoryWithoutFollowingLinks(t *testing.T) {
	r := start(bundle(), "/b", changetest.NewNotifier(nil), nil)
	r.begun(t)
	if want := []string{"/b", "/b/work"}; !reflect.DeepEqual(r.notifier.Added, want) {
		t.Errorf("watched %v, want %v", r.notifier.Added, want)
	}
	r.stop(t)
}

func TestABurstOfEventsIsOneChangeOnceTheTreeSettles(t *testing.T) {
	r := start(bundle(), "/b", changetest.NewNotifier(nil), nil)
	r.begun(t)
	r.burst(t, fsnotify.Event{Name: "/b/plan.md", Op: fsnotify.Write})
	r.notifier.Feed <- fsnotify.Event{Name: "/b/plan.md", Op: fsnotify.Write}
	settle := r.timer(t, Settle)
	settle.Fire()
	<-r.changes
	r.stop(t)
}

func TestAWriteWithoutAPauseIsReportedAfterTheLongestDelay(t *testing.T) {
	r := start(bundle(), "/b", changetest.NewNotifier(nil), nil)
	r.begun(t)
	_, longest := r.burst(t, fsnotify.Event{Name: "/b/plan.md", Op: fsnotify.Write})
	for range 3 {
		r.notifier.Feed <- fsnotify.Event{Name: "/b/work/item.md", Op: fsnotify.Write}
		r.timer(t, Settle)
	}
	longest.Fire()
	<-r.changes
	// The next event starts a new burst with its own longest delay.
	settle, _ := r.burst(t, fsnotify.Event{Name: "/b/plan.md", Op: fsnotify.Chmod})
	settle.Fire()
	<-r.changes
	r.stop(t)
}

func TestANewDirectoryAndTheDirectoriesBelowItGetAWatch(t *testing.T) {
	r := start(bundle(), "/b", changetest.NewNotifier(nil), nil)
	r.begun(t)
	r.host.AddFile("/b/decisions/new/choice.md", "choice", 0o644)
	settle, _ := r.burst(t, fsnotify.Event{Name: "/b/decisions", Op: fsnotify.Create})
	if want := []string{"/b", "/b/work", "/b/decisions", "/b/decisions/new"}; !reflect.DeepEqual(r.notifier.Added, want) {
		t.Errorf("watched %v, want %v", r.notifier.Added, want)
	}
	settle.Fire()
	<-r.changes
	r.stop(t)
}

func TestANewFileOrAnEntryGoneAgainIsAChangeWithoutAWatch(t *testing.T) {
	host := bundle()
	host.AddDir("/b/brief")
	r := start(host, "/b", changetest.NewNotifier(map[string]error{"/b/brief": iofs.ErrNotExist}), nil)
	r.begun(t)
	r.host.AddFile("/b/notes.md", "notes", 0o644)
	r.burst(t, fsnotify.Event{Name: "/b/notes.md", Op: fsnotify.Create})
	r.notifier.Feed <- fsnotify.Event{Name: "/b/scratch", Op: fsnotify.Create}
	r.timer(t, Settle)
	// /b/brief is removed after its creation was seen and before its watch.
	r.notifier.Feed <- fsnotify.Event{Name: "/b/brief", Op: fsnotify.Create}
	settle := r.timer(t, Settle)
	if want := []string{"/b", "/b/work"}; !reflect.DeepEqual(r.notifier.Added, want) {
		t.Errorf("watched %v, want %v", r.notifier.Added, want)
	}
	settle.Fire()
	<-r.changes
	r.stop(t)
}

func TestItFailsAtTheWatchLimitWhenItStarts(t *testing.T) {
	r := start(bundle(), "/b", changetest.NewNotifier(map[string]error{"/b/work": syscall.ENOSPC}), nil)
	if err := r.failed(t); !errors.Is(err, syscall.ENOSPC) {
		t.Errorf("Detect = %v, want the watch limit", err)
	}
	if len(r.changes) != 0 {
		t.Error("a change before watching began")
	}
}

func TestItFailsAtTheDescriptorLimitForANewDirectory(t *testing.T) {
	r := start(bundle(), "/b", changetest.NewNotifier(map[string]error{"/b/new": syscall.EMFILE}), nil)
	r.begun(t)
	r.host.AddDir("/b/new")
	r.notifier.Feed <- fsnotify.Event{Name: "/b/new", Op: fsnotify.Create}
	if err := r.failed(t); !errors.Is(err, syscall.EMFILE) {
		t.Errorf("Detect = %v, want the descriptor limit", err)
	}
}

func TestItFailsWhenNoWatcherOpens(t *testing.T) {
	unsupported := errors.New("not supported")
	r := start(bundle(), "/b", changetest.NewNotifier(nil), unsupported)
	if err := <-r.done; !errors.Is(err, unsupported) {
		t.Errorf("Detect = %v", err)
	}
}

func TestItFailsWhenTheRootCannotBeWatchedOrListed(t *testing.T) {
	r := start(bundle(), "/b", changetest.NewNotifier(map[string]error{"/b": iofs.ErrNotExist}), nil)
	if err := r.failed(t); !errors.Is(err, iofs.ErrNotExist) {
		t.Errorf("Detect of a missing root = %v", err)
	}
	r = start(bundle(), "/b/plan.md", changetest.NewNotifier(nil), nil)
	if err := r.failed(t); err.Error() != "list /b/plan.md: readdir /b/plan.md: not a directory" {
		t.Errorf("Detect of a file = %v", err)
	}
}

func TestARootRemovedAfterItsWatchBeginsAndThenFails(t *testing.T) {
	r := start(bundle(), "/gone", changetest.NewNotifier(nil), nil)
	r.begun(t)
	r.notifier.Feed <- fsnotify.Event{Name: "/gone/", Op: fsnotify.Remove}
	if err := r.failed(t); err.Error() != "the watched directory /gone went away" {
		t.Errorf("Detect = %v", err)
	}
	r = start(bundle(), "/b", changetest.NewNotifier(nil), nil)
	r.begun(t)
	r.notifier.Feed <- fsnotify.Event{Name: "/b", Op: fsnotify.Rename}
	r.failed(t)
}

func TestItFailsWhenANewEntryCannotBeInspected(t *testing.T) {
	r := start(bundle(), "/b", changetest.NewNotifier(nil), nil)
	r.begun(t)
	r.notifier.Feed <- fsnotify.Event{Name: "/b/plan.md/x/inside", Op: fsnotify.Create}
	if err := r.failed(t); err.Error() != "inspect /b/plan.md/x/inside: lstat /b/plan.md/x/inside: not a directory" {
		t.Errorf("Detect = %v", err)
	}
}

func TestAnOverflowWatchesTheTreeAgainAndIsAChange(t *testing.T) {
	r := start(bundle(), "/b", changetest.NewNotifier(nil), nil)
	r.begun(t)
	r.host.AddDir("/b/lost")
	r.notifier.Faults <- fsnotify.ErrEventOverflow
	settle, _ := r.timer(t, Settle), r.timer(t, Longest)
	if want := []string{"/b", "/b/work", "/b", "/b/lost", "/b/work"}; !reflect.DeepEqual(r.notifier.Added, want) {
		t.Errorf("watched %v, want %v", r.notifier.Added, want)
	}
	settle.Fire()
	<-r.changes
	r.stop(t)
}

func TestAnOverflowAfterTheRootWentAwayFails(t *testing.T) {
	notifier := changetest.NewNotifier(nil)
	r := start(bundle(), "/b", notifier, nil)
	r.begun(t)
	notifier.Failures = map[string]error{"/b": iofs.ErrNotExist}
	notifier.Faults <- fsnotify.ErrEventOverflow
	if err := r.failed(t); !errors.Is(err, iofs.ErrNotExist) {
		t.Errorf("Detect = %v", err)
	}
}

func TestAnErrorOfTheWatcherFails(t *testing.T) {
	r := start(bundle(), "/b", changetest.NewNotifier(nil), nil)
	r.begun(t)
	r.notifier.Faults <- syscall.EIO
	if err := r.failed(t); !errors.Is(err, syscall.EIO) {
		t.Errorf("Detect = %v", err)
	}
}

func TestAWatcherThatStopsFails(t *testing.T) {
	for name, stop := range map[string]func(*changetest.Notifier){
		"events": func(n *changetest.Notifier) { close(n.Feed) },
		"errors": func(n *changetest.Notifier) { close(n.Faults) },
	} {
		t.Run(name, func(t *testing.T) {
			r := start(bundle(), "/b", changetest.NewNotifier(nil), nil)
			r.begun(t)
			stop(r.notifier)
			if err := r.failed(t); err.Error() != "the watcher stopped" {
				t.Errorf("Detect = %v", err)
			}
		})
	}
}
