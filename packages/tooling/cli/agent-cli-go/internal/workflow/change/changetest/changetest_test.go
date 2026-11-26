package changetest

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestTheClockHandsOverATimerThatFires(t *testing.T) {
	clock := NewClock()
	fired := make(chan (<-chan time.Time))
	go func() { fired <- clock.After(time.Second) }()
	timer := <-clock.Timers
	if timer.Duration != time.Second {
		t.Errorf("duration = %v", timer.Duration)
	}
	timer.Fire()
	<-<-fired
}

func TestTheNotifierRecordsWhatItIsAsked(t *testing.T) {
	limit := errors.New("no space left on device")
	n := NewNotifier(map[string]error{"/full": limit})
	if err := n.Add("/full"); !errors.Is(err, limit) {
		t.Errorf("add of a failing path = %v", err)
	}
	if err := n.Add("/b"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(n.Added, []string{"/b"}) {
		t.Errorf("added = %v", n.Added)
	}
	go func() {
		n.Feed <- fsnotify.Event{Name: "/b/plan.md", Op: fsnotify.Write}
		n.Faults <- limit
	}()
	if event := <-n.Events(); event.Name != "/b/plan.md" {
		t.Errorf("event = %v", event)
	}
	if err := <-n.Errors(); !errors.Is(err, limit) {
		t.Errorf("error = %v", err)
	}
	if err := n.Close(); err != nil || !n.Closed {
		t.Errorf("close = %v, closed %v", err, n.Closed)
	}
}
