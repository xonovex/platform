// Package polling is the change detector that works on every file system: it
// compares a fingerprint of the entries under a directory tree once each
// Interval. It reads the tree through the host and waits through the clock it
// is given, so it detects the changes that a watch of the operating system
// does not report, such as those of a network or FUSE file system.
package polling

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	iofs "io/fs"
	"path/filepath"
	"strings"
	"time"
)

// Interval is the time between two comparisons, on every platform.
const Interval = time.Second

// Files is the part of the host the detector reads.
type Files interface {
	ReadDir(path string) ([]iofs.DirEntry, error)
}

// Detector polls the tree under the root of each Detect call.
type Detector struct {
	Files Files
	// After returns a channel that receives once the duration has passed.
	After func(time.Duration) <-chan time.Time
}

// Detect implements change.Detector. It never fails: an entry it cannot read
// enters the fingerprint as unreadable, so its recovery is a change too.
func (d Detector) Detect(ctx context.Context, root string, changed func()) error {
	last := d.fingerprint(root)
	changed()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-d.After(Interval):
		}
		if next := d.fingerprint(root); next != last {
			last = next
			changed()
		}
	}
}

// fingerprint is a digest of the path, type, size and modification time of
// every entry under root, without following links. A rename that replaces a
// file changes its modification time or size, and a new directory adds its
// entries.
func (d Detector) fingerprint(root string) [sha256.Size]byte {
	var listing strings.Builder
	d.walk(&listing, root, "")
	return sha256.Sum256([]byte(listing.String()))
}

func (d Detector) walk(listing *strings.Builder, root, relative string) {
	entries, err := d.Files.ReadDir(filepath.Join(root, relative))
	if errors.Is(err, iofs.ErrNotExist) {
		fmt.Fprintf(listing, "%q missing\n", relative)
		return
	}
	if err != nil {
		fmt.Fprintf(listing, "%q unreadable %v\n", relative, err)
		return
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			// The entry was removed after the directory was read; the next
			// comparison sees the tree without it.
			continue
		}
		name := filepath.Join(relative, entry.Name())
		fmt.Fprintf(listing, "%q %v %d %d\n", name, info.Mode().Type(), info.Size(), info.ModTime().UnixNano())
		if entry.IsDir() {
			d.walk(listing, root, name)
		}
	}
}
