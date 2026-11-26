package workflow

import (
	iofs "io/fs"
	"path/filepath"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
)

// Host is the machine the workflow commands read: files with their
// modification times, the start of a file, directories sorted by name, the
// working directory a relative path resolves against, and the clock.
type Host interface {
	ReadFile(path string) ([]byte, error)
	ReadPrefix(path string, limit int) ([]byte, error)
	ReadDir(path string) ([]iofs.DirEntry, error)
	Stat(path string) (iofs.FileInfo, error)
	Getwd() (string, error)
	Now() time.Time
}

// files adapts the host to the read-only file-system port of the workflow
// library, whose paths are slash-separated.
type files struct{ host Host }

func (f files) ReadFile(p string) ([]byte, error) { return f.host.ReadFile(filepath.FromSlash(p)) }

func (f files) ReadDir(p string) ([]fs.Entry, error) {
	items, err := f.host.ReadDir(filepath.FromSlash(p))
	if err != nil {
		return nil, err
	}
	entries := make([]fs.Entry, 0, len(items))
	for _, item := range items {
		entries = append(entries, fs.Entry{Name: item.Name(), IsDir: item.IsDir(), IsLink: item.Type()&iofs.ModeSymlink != 0})
	}
	return entries, nil
}

func (f files) Stat(p string) (fs.Info, error) {
	info, err := f.host.Stat(filepath.FromSlash(p))
	if err != nil {
		return fs.Info{}, err
	}
	return fs.Info{Size: info.Size(), IsDir: info.IsDir()}, nil
}
