package change

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/changetest"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/polling"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/watching"
)

// detector is a Detector that records its calls, reports one change and
// returns err.
type detector struct {
	name  string
	calls *[]string
	err   error
}

func (d detector) Detect(_ context.Context, root string, changed func()) error {
	*d.calls = append(*d.calls, d.name+" "+root)
	changed()
	return d.err
}

func quiet() (logging.Logger, *bytes.Buffer) {
	var out bytes.Buffer
	return logging.New(&out, &out, false, false), &out
}

func TestFallbackKeepsAPrimaryThatEnds(t *testing.T) {
	var calls []string
	log, out := quiet()
	f := Fallback{Primary: detector{"watching", &calls, nil}, Secondary: detector{"polling", &calls, nil}, Log: log}
	changes := 0
	if err := f.Detect(context.Background(), "/b", func() { changes++ }); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{"watching /b"}) || changes != 1 || out.Len() != 0 {
		t.Errorf("calls %v, %d changes, log %q", calls, changes, out)
	}
}

func TestFallbackPollsWhenWatchingFails(t *testing.T) {
	var calls []string
	log, out := quiet()
	stopped := errors.New("polling stopped")
	f := Fallback{Primary: detector{"watching", &calls, errors.New("no space left on device")}, Secondary: detector{"polling", &calls, stopped}, Log: log}
	changes := 0
	if err := f.Detect(context.Background(), "/b", func() { changes++ }); !errors.Is(err, stopped) {
		t.Errorf("Detect = %v, want the error of polling", err)
	}
	if !reflect.DeepEqual(calls, []string{"watching /b", "polling /b"}) || changes != 2 {
		t.Errorf("calls %v, %d changes", calls, changes)
	}
	if want := "Watching /b for changes failed, polling instead: no space left on device"; !strings.Contains(out.String(), want) {
		t.Errorf("log %q, want %q", out, want)
	}
}

func TestFallbackDoesNotPollOnceTheContextEnded(t *testing.T) {
	var calls []string
	log, out := quiet()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f := Fallback{Primary: detector{"watching", &calls, context.Canceled}, Secondary: detector{"polling", &calls, nil}, Log: log}
	if err := f.Detect(ctx, "/b", func() {}); err != nil {
		t.Errorf("Detect = %v", err)
	}
	if !reflect.DeepEqual(calls, []string{"watching /b"}) || out.Len() != 0 {
		t.Errorf("calls %v, log %q", calls, out)
	}
}

func TestLinuxAndMacOSWatchAndFallBackToPolling(t *testing.T) {
	var calls []string
	log, _ := quiet()
	watch, poll := detector{"watching", &calls, nil}, detector{"polling", &calls, nil}
	for _, platform := range []string{"linux", "darwin"} {
		if got, want := ForPlatform(platform, watch, poll, log), (Fallback{Primary: watch, Secondary: poll, Log: log}); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %#v, want %#v", platform, got, want)
		}
	}
}

func TestWindowsOnlyPolls(t *testing.T) {
	var calls []string
	log, _ := quiet()
	watch, poll := detector{"watching", &calls, nil}, detector{"polling", &calls, nil}
	if got := ForPlatform("windows", watch, poll, log); !reflect.DeepEqual(got, poll) {
		t.Errorf("windows: %#v, want polling alone", got)
	}
}

// detection is one Detect call of the detector that ForPlatform selects from
// the watching and polling adapters over a fake host, in its own goroutine.
type detection struct {
	host     *oshosttest.Fake
	notifier *changetest.Notifier
	clock    changetest.Clock
	opened   int
	log      *bytes.Buffer
	changes  chan struct{}
	done     chan error
	cancel   context.CancelFunc
}

func detect(platform string, failures map[string]error) *detection {
	host := oshosttest.New()
	host.AddFile("/b/plan.md", "plan", 0o644)
	host.AddFile("/b/work/item.md", "item", 0o644)
	log, out := quiet()
	d := &detection{host: host, notifier: changetest.NewNotifier(failures), clock: changetest.NewClock(), log: out, changes: make(chan struct{}, 16), done: make(chan error, 1)}
	watch := watching.Detector{Dirs: host, After: d.clock.After, Open: func() (watching.Notifier, error) {
		d.opened++
		return d.notifier, nil
	}}
	poll := polling.Detector{Files: host, After: d.clock.After}
	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel
	selected := ForPlatform(platform, watch, poll, log)
	go func() { d.done <- selected.Detect(ctx, "/b", func() { d.changes <- struct{}{} }) }()
	return d
}

// polls receives the timer of the next comparison of the polling adapter and
// checks that it is one second.
func (d *detection) polls(t *testing.T) changetest.Timer {
	t.Helper()
	timer := <-d.clock.Timers
	if timer.Duration != time.Second {
		t.Fatalf("a timer of %v, want the polling interval of one second", timer.Duration)
	}
	return timer
}

// reported takes the changes reported so far and checks their number.
func (d *detection) reported(t *testing.T, want int) {
	t.Helper()
	if len(d.changes) != want {
		t.Fatalf("%d changes, want %d", len(d.changes), want)
	}
	for range want {
		<-d.changes
	}
}

// pollsTheNextChange writes a file in a new subdirectory while polling waits,
// and checks that the next comparison reports it.
func (d *detection) pollsTheNextChange(t *testing.T, timer changetest.Timer) {
	t.Helper()
	d.host.AddFile("/b/decisions/choice.md", "choice", 0o644)
	timer.Fire()
	d.polls(t)
	d.reported(t, 1)
	d.cancel()
	if err := <-d.done; err != nil {
		t.Errorf("Detect = %v", err)
	}
}

func TestAtTheWatchLimitPollingTakesOverAndReportsTheNextChange(t *testing.T) {
	d := detect("linux", map[string]error{"/b/work": syscall.ENOSPC})
	timer := d.polls(t)
	// The first call of polling stands for what watching may have missed.
	d.reported(t, 1)
	if want := "Watching /b for changes failed, polling instead: watch /b/work: " + syscall.ENOSPC.Error(); !strings.Contains(d.log.String(), want) {
		t.Errorf("log %q, want %q", d.log, want)
	}
	d.pollsTheNextChange(t, timer)
}

func TestAtTheDescriptorLimitForANewDirectoryPollingTakesOver(t *testing.T) {
	d := detect("darwin", map[string]error{"/b/new": syscall.EMFILE})
	// Watching begins, and then cannot watch a new directory.
	<-d.changes
	d.host.AddDir("/b/new")
	d.notifier.Feed <- fsnotify.Event{Name: "/b/new", Op: fsnotify.Create}
	timer := d.polls(t)
	d.reported(t, 1)
	if !strings.Contains(d.log.String(), syscall.EMFILE.Error()) {
		t.Errorf("log %q, want the descriptor limit", d.log)
	}
	d.pollsTheNextChange(t, timer)
}

func TestWindowsPollsOnceASecondAndOpensNoWatcher(t *testing.T) {
	d := detect("windows", nil)
	timer := d.polls(t)
	d.reported(t, 1)
	if d.opened != 0 || d.log.Len() != 0 {
		t.Errorf("%d watchers opened, log %q", d.opened, d.log)
	}
	d.pollsTheNextChange(t, timer)
}
