// Package store is the plugin store on disk: a content-addressed directory of
// installed plugins, a lock file that records each plugin with its source and
// digest, and a registry of marketplaces. Contents is the half that reads and
// Store adds the half that writes, so a tool that only reads installed plugins
// holds nothing that could change them. Both reach the machine through a port.
package store

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact/source"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin"
)

// Files is the port the store reads and writes through.
type Files interface {
	source.Files
	Stat(path string) (fs.FileInfo, error)
	WriteFile(path string, data []byte, perm fs.FileMode) error
	MkdirAll(path string, perm fs.FileMode) error
	LockFile(path string) (io.Closer, error)
	Rename(oldPath, newPath string) error
	RemoveAll(path string) error
}

// Places is the port that names the directories a store is found by.
type Places interface {
	Getenv(key string) string
	Getwd() (string, error)
	UserHomeDir() (string, error)
}

const (
	lockFile         = "lock.json"
	writerLock       = ".write.lock"
	registryFile     = "marketplaces.json"
	contentDirectory = "content"
	stagingPrefix    = ".staging-"
)

// DefaultDir returns the store directory: agentic/plugins below the XDG data
// directory when it is absolute, else below ~/.local/share.
func DefaultDir(getenv func(string) string, home string) string {
	data := getenv("XDG_DATA_HOME")
	if !path.IsAbs(data) {
		data = path.Join(home, ".local", "share")
	}
	return path.Join(data, "agentic", "plugins")
}

// Locate returns the directory of the store named by dir: the default store when
// dir is empty, and a relative dir resolved against the working directory.
func Locate(places Places, dir string) (string, error) {
	cwd, err := places.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve current working directory: %w", err)
	}
	switch {
	case dir == "":
		home, err := places.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve user home directory: %w", err)
		}
		dir = DefaultDir(places.Getenv, home)
	case !path.IsAbs(dir):
		dir = path.Join(cwd, dir)
	}
	return path.Clean(dir), nil
}

// Contents reads the plugin directory on disk.
type Contents struct {
	files source.Files
	dir   string
}

// NewContents returns the contents of the store at dir, which must be absolute.
func NewContents(files source.Files, dir string) (Contents, error) {
	if !path.IsAbs(dir) || path.Clean(dir) != dir {
		return Contents{}, fmt.Errorf("the plugin store %q is not a clean absolute path", dir)
	}
	return Contents{files: files, dir: dir}, nil
}

// Store reads and writes the plugin directory on disk.
type Store struct {
	Contents
	files Files
}

// Edit is a store mutation scoped to the callback of Update.
type Edit struct {
	Contents
	writer Files
}

// New returns the store at dir, which must be absolute.
func New(files Files, dir string) (Store, error) {
	contents, err := NewContents(files, dir)
	if err != nil {
		return Store{}, err
	}
	return Store{Contents: contents, files: files}, nil
}

// Update serializes changes to the lock file, registry and content across
// processes. Reads and dependency checks in change see the latest state.
func (s Store) Update(change func(Edit) error) (err error) {
	if err := s.files.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	guard, err := s.files.LockFile(path.Join(s.dir, writerLock))
	if err != nil {
		return fmt.Errorf("lock plugin store %s: %w", s.dir, err)
	}
	defer func() { err = errors.Join(err, guard.Close()) }()
	return change(Edit{Contents: s.Contents, writer: s.files})
}

// Dir returns the directory of the store.
func (c Contents) Dir() string { return c.dir }

// Lock reads the lock file. A store without a lock file has an empty lock.
func (c Contents) Lock() (plugin.Lock, error) {
	data, err := c.files.ReadFile(path.Join(c.dir, lockFile))
	if errors.Is(err, fs.ErrNotExist) {
		return plugin.EmptyLock(), nil
	}
	if err != nil {
		return plugin.Lock{}, err
	}
	return plugin.DecodeLock(data)
}

// SaveLock replaces the lock file.
func (s Edit) SaveLock(lock plugin.Lock) error {
	data, err := plugin.EncodeLock(lock)
	if err != nil {
		return err
	}
	return s.write(lockFile, data)
}

// Registry reads the marketplace registry. A store without one has an empty one.
func (c Contents) Registry() (plugin.Registry, error) {
	data, err := c.files.ReadFile(path.Join(c.dir, registryFile))
	if errors.Is(err, fs.ErrNotExist) {
		return plugin.EmptyRegistry(), nil
	}
	if err != nil {
		return plugin.Registry{}, err
	}
	return plugin.DecodeRegistry(data)
}

// SaveRegistry replaces the marketplace registry.
func (s Edit) SaveRegistry(registry plugin.Registry) error {
	data, err := plugin.EncodeRegistry(registry)
	if err != nil {
		return err
	}
	return s.write(registryFile, data)
}

// write replaces a file of the store through a rename, so a reader sees the old
// file or the new one and never a part of it.
func (s Edit) write(name string, data []byte) error {
	staged := path.Join(s.dir, name+".tmp")
	if err := s.writer.WriteFile(staged, data, 0o600); err != nil {
		return err
	}
	return s.writer.Rename(staged, path.Join(s.dir, name))
}

func (c Contents) contentDir(digest string) string {
	return path.Join(c.dir, contentDirectory, strings.TrimPrefix(digest, artifact.DigestPrefix))
}

// Put writes the tree below the directory of its digest. A tree that is already
// there is kept. The files go into a staging directory first and move into place
// in one rename.
func (s Edit) Put(tree artifact.Tree) error {
	digest := tree.Digest()
	target := s.contentDir(digest)
	if _, err := s.writer.Stat(target); err == nil {
		return nil
	}
	staging := path.Join(path.Dir(target), stagingPrefix+path.Base(target))
	if err := s.writer.RemoveAll(staging); err != nil {
		return err
	}
	if err := s.writer.MkdirAll(staging, 0o700); err != nil {
		return err
	}
	for _, file := range tree {
		full := path.Join(staging, file.Path)
		if err := s.writer.MkdirAll(path.Dir(full), 0o700); err != nil {
			return err
		}
		perm := fs.FileMode(0o644)
		if file.Executable {
			perm = 0o755
		}
		if err := s.writer.WriteFile(full, file.Content, perm); err != nil {
			return err
		}
	}
	return s.writer.Rename(staging, target)
}

// Get reads the tree stored for digest and fails closed when the files on disk no
// longer have that digest.
func (c Contents) Get(digest string) (artifact.Tree, error) {
	tree, err := source.ReadTree(c.files, c.contentDir(digest))
	if err != nil {
		return nil, fmt.Errorf("read the stored plugin %s: %w", digest, err)
	}
	if actual := tree.Digest(); actual != digest {
		return nil, fmt.Errorf("the stored plugin %s changed on disk: its files have the digest %s; remove the plugin and install it again", digest, actual)
	}
	return tree, nil
}

// Delete removes the tree stored for digest.
func (s Edit) Delete(digest string) error { return s.writer.RemoveAll(s.contentDir(digest)) }

// Tree returns the stored files of an installed plugin, checked against the
// digest its lock record holds. It authorizes nothing: a caller that only reads
// data files of the plugin, such as schemas, runs none of its capabilities.
func (c Contents) Tree(name string) (artifact.Tree, error) {
	lock, err := c.Lock()
	if err != nil {
		return nil, err
	}
	record, found := lock.Find(name)
	if !found {
		return nil, fmt.Errorf("plugin %q is not installed in %s", name, c.dir)
	}
	return c.Get(record.Digest)
}

// ReadHost is the machine a Reader reaches. It can write nothing.
type ReadHost interface {
	source.Files
	Places
}

// Reader reads installed plugins from the store a request names.
type Reader struct{ Host ReadHost }

// Tree returns the stored files of the named plugin in the store at dir, or in
// the default store when dir is empty, checked against their digest.
func (r Reader) Tree(dir, name string) (artifact.Tree, error) {
	located, err := Locate(r.Host, dir)
	if err != nil {
		return nil, err
	}
	contents, err := NewContents(r.Host, located)
	if err != nil {
		return nil, err
	}
	return contents.Tree(name)
}
