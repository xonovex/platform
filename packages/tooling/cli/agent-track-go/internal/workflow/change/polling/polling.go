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
	"hash"
	"io"
	iofs "io/fs"
	"path/filepath"
	"time"
)

// Interval is the time between two comparisons, on every platform.
const Interval = time.Second

// Files is the part of the host the detector reads.
type Files interface {
	ReadDir(path string) ([]iofs.DirEntry, error)
	OpenRead(path string) (io.ReadCloser, error)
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

// fingerprint includes file contents because an edit can preserve both size
// and modification time.
func (d Detector) fingerprint(root string) [sha256.Size]byte {
	listing := sha256.New()
	d.walk(listing, root, "")
	return [sha256.Size]byte(listing.Sum(nil))
}

func (d Detector) walk(listing hash.Hash, root, relative string) {
	entries, err := d.Files.ReadDir(filepath.Join(root, relative))
	if errors.Is(err, iofs.ErrNotExist) {
		_, _ = fmt.Fprintf(listing, "%q missing\n", relative)
		return
	}
	if err != nil {
		_, _ = fmt.Fprintf(listing, "%q unreadable %v\n", relative, err)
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
		_, _ = fmt.Fprintf(listing, "%q %v %d %d\n", name, info.Mode().Type(), info.Size(), info.ModTime().UnixNano())
		if entry.IsDir() {
			d.walk(listing, root, name)
		}
		if info.Mode().IsRegular() {
			digest, err := d.content(filepath.Join(root, name))
			if err != nil {
				_, _ = fmt.Fprintf(listing, "unreadable %q\n", err.Error())
			} else {
				_, _ = fmt.Fprintf(listing, "%x\n", digest)
			}
		}
	}
}

func (d Detector) content(path string) (digest []byte, err error) {
	file, err := d.Files.OpenRead(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return nil, err
	}
	return hash.Sum(nil), nil
}
