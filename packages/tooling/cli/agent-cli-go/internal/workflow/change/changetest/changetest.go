// Package changetest holds the test doubles of the change detectors: a clock
// whose timers the test fires, and a notifier that the test feeds with events
// and errors. Each double hands over on an unbuffered channel, so a test knows
// that the detector waits when the double reaches it, and reads and changes
// the fake host only then.
package changetest

import (
	"time"

	"github.com/fsnotify/fsnotify"
)

// Clock answers After with a Timer that the test receives from Timers.
type Clock struct{ Timers chan Timer }

// NewClock returns a Clock with no timer.
func NewClock() Clock { return Clock{Timers: make(chan Timer)} }

// After hands a new timer of the duration d to the test and returns its
// channel. It blocks until the test receives the timer.
func (c Clock) After(d time.Duration) <-chan time.Time {
	timer := Timer{Duration: d, fire: make(chan time.Time, 1)}
	c.Timers <- timer
	return timer.fire
}

// Timer is one call of After.
type Timer struct {
	// Duration is the duration the detector asked for.
	Duration time.Duration
	fire     chan time.Time
}

// Fire makes the duration of the timer pass.
func (t Timer) Fire() { t.fire <- time.Time{} }

// Notifier is a notifier of the watching detector. Add fails for a path that
// Failures names and records every other path in Added; Close records that it
// was called.
type Notifier struct {
	// Feed carries the events that Events delivers, and Faults the errors
	// that Errors delivers.
	Feed     chan fsnotify.Event
	Faults   chan error
	Failures map[string]error
	Added    []string
	Closed   bool
}

// NewNotifier returns a Notifier whose Add fails for the paths of failures.
func NewNotifier(failures map[string]error) *Notifier {
	return &Notifier{Feed: make(chan fsnotify.Event), Faults: make(chan error), Failures: failures}
}

// Add records path, or returns the failure of path.
func (n *Notifier) Add(path string) error {
	if err := n.Failures[path]; err != nil {
		return err
	}
	n.Added = append(n.Added, path)
	return nil
}

// Events returns Feed.
func (n *Notifier) Events() <-chan fsnotify.Event { return n.Feed }

// Errors returns Faults.
func (n *Notifier) Errors() <-chan error { return n.Faults }

// Close records the call.
func (n *Notifier) Close() error {
	n.Closed = true
	return nil
}
