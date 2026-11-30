// Package osnotify opens the notifier of the operating system through
// fsnotify for the watching detector. It is the only package of the change
// detectors that touches the host, so the integration tier covers it.
package osnotify

import (
	"github.com/fsnotify/fsnotify"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/watching"
)

// Open opens a notifier with no watch.
func Open() (watching.Notifier, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	return notifier{watcher: watcher}, nil
}

type notifier struct{ watcher *fsnotify.Watcher }

func (n notifier) Add(path string) error         { return n.watcher.Add(path) }
func (n notifier) Events() <-chan fsnotify.Event { return n.watcher.Events }
func (n notifier) Errors() <-chan error          { return n.watcher.Errors }
func (n notifier) Close() error                  { return n.watcher.Close() }
