package tree

import (
	"path"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
)

// listing returns the file system that the walks and the listings of the tree
// read: FS without the ignored entries.
func (t Tree) listing() fs.FileSystem {
	if len(t.Ignored) == 0 {
		return t.FS
	}
	return ignoring{FileSystem: t.FS, tree: t}
}

// ignoring leaves the ignored entries of the tree out of every directory
// listing, so a walk never enters an ignored directory.
type ignoring struct {
	fs.FileSystem
	tree Tree
}

// ReadDir lists the entries of the directory that the tree does not ignore.
func (f ignoring) ReadDir(dir string) ([]fs.Entry, error) {
	entries, err := f.FileSystem.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	parent := f.tree.Rel(dir)
	var kept []fs.Entry
	for _, entry := range entries {
		name := path.Join(parent, entry.Name)
		if entry.IsDir {
			name += "/"
		}
		if !f.tree.Ignored[name] {
			kept = append(kept, entry)
		}
	}
	return kept, nil
}
