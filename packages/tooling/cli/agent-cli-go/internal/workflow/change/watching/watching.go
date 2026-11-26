// Package watching is the change detector that the operating system notifies,
// through fsnotify. fsnotify watches one directory at a time, so the detector
// watches every directory under the root, adds a watch for each new one, and
// reports a burst of events as one change. It fails at the watch or descriptor
// limit of the system, and when the root goes away, so the caller can poll
// instead.
package watching

import (
	"context"
	"errors"
	"fmt"
	iofs "io/fs"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

const (
	// Settle is how long the tree must stay unchanged before the detector
	// reports the events since its last report.
	Settle = 100 * time.Millisecond
	// Longest is the longest time a burst of events defers its report, so a
	// run that writes without a pause is still followed.
	Longest = 500 * time.Millisecond
)

// Dirs is the part of the host the detector reads to find the directories to
// watch.
type Dirs interface {
	ReadDir(path string) ([]iofs.DirEntry, error)
	Lstat(path string) (iofs.FileInfo, error)
}

// Notifier is an open watch of the operating system on a set of directories.
type Notifier interface {
	Add(path string) error
	Events() <-chan fsnotify.Event
	Errors() <-chan error
	Close() error
}

// Detector watches the tree under the root of each Detect call.
type Detector struct {
	Dirs Dirs
	// Open opens the notifier of one Detect call.
	Open func() (Notifier, error)
	// After returns a channel that receives once the duration has passed.
	After func(time.Duration) <-chan time.Time
}

// Detect implements change.Detector.
func (d Detector) Detect(ctx context.Context, root string, changed func()) error {
	notifier, err := d.Open()
	if err != nil {
		return fmt.Errorf("open a watcher: %w", err)
	}
	defer func() { _ = notifier.Close() }()
	if err := d.watch(notifier, root, true); err != nil {
		return err
	}
	changed()
	var settled, longest <-chan time.Time
	pending := func() {
		settled = d.After(Settle)
		if longest == nil {
			longest = d.After(Longest)
		}
	}
	report := func() {
		settled, longest = nil, nil
		changed()
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, open := <-notifier.Events():
			if !open {
				return errors.New("the watcher stopped")
			}
			if err := d.follow(notifier, root, event); err != nil {
				return err
			}
			pending()
		case err, open := <-notifier.Errors():
			if !open {
				return errors.New("the watcher stopped")
			}
			if !errors.Is(err, fsnotify.ErrEventOverflow) {
				return fmt.Errorf("watch %s: %w", root, err)
			}
			// Lost events may have created directories that have no watch yet.
			if err := d.watch(notifier, root, true); err != nil {
				return err
			}
			pending()
		case <-settled:
			report()
		case <-longest:
			report()
		}
	}
}

// follow keeps the watches in step with one event: a new directory and every
// directory below it get a watch, and the loss of the root ends the watch.
func (d Detector) follow(notifier Notifier, root string, event fsnotify.Event) error {
	if filepath.Clean(event.Name) == filepath.Clean(root) && (event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename)) {
		return fmt.Errorf("the watched directory %s went away", root)
	}
	if !event.Has(fsnotify.Create) {
		return nil
	}
	info, err := d.Dirs.Lstat(event.Name)
	if errors.Is(err, iofs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect %s: %w", event.Name, err)
	}
	if !info.IsDir() {
		return nil
	}
	return d.watch(notifier, event.Name, false)
}

// watch adds a watch for dir and for every directory below it, without
// following links. A directory that is removed before its watch is added is
// left out, unless it is the root, which must exist. Once the watch of a
// directory exists, its removal arrives as an event.
func (d Detector) watch(notifier Notifier, dir string, isRoot bool) error {
	err := notifier.Add(dir)
	if !isRoot && errors.Is(err, iofs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("watch %s: %w", dir, err)
	}
	entries, err := d.Dirs.ReadDir(dir)
	if errors.Is(err, iofs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list %s: %w", dir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			if err := d.watch(notifier, filepath.Join(dir, entry.Name()), false); err != nil {
				return err
			}
		}
	}
	return nil
}
