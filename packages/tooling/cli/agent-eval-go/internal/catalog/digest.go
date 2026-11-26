package catalog

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"path"
	"sort"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
)

// digestPrefix starts every content digest, as the results schema requires of
// a digest.
const digestPrefix = "sha256:"

// linkMarker stands for the content of a symbolic link: a walk never follows a
// link, so only its name counts.
const linkMarker = "link"

// digestDir hashes the relative path and the bytes of every file below dir, in
// path order. The directory itself does not take part, so two directories with
// the same files give one digest wherever they live. A file or directory that
// cannot be read is an error, as it is for the rest of the catalog.
func digestDir(fsys fs.Reader, dir string) (string, error) {
	files, err := walk(fsys, dir, "")
	if err != nil {
		return "", err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	h := sha256.New()
	for _, f := range files {
		writePart(h, f.rel)
		writePart(h, f.data)
	}
	return digestPrefix + hex.EncodeToString(h.Sum(nil)), nil
}

type member struct {
	rel  string
	data string
}

// walk lists the files below dir with their path relative to the walk root.
func walk(fsys fs.Reader, dir, rel string) ([]member, error) {
	entries, err := fsys.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("skill digest: %w", err)
	}
	var out []member
	for _, entry := range entries {
		child, childRel := path.Join(dir, entry.Name), path.Join(rel, entry.Name)
		switch {
		case entry.IsLink:
			out = append(out, member{childRel, linkMarker})
		case entry.IsDir:
			sub, err := walk(fsys, child, childRel)
			if err != nil {
				return nil, err
			}
			out = append(out, sub...)
		default:
			data, err := fsys.ReadFile(child)
			if err != nil {
				return nil, fmt.Errorf("skill digest: %w", err)
			}
			out = append(out, member{childRel, string(data)})
		}
	}
	return out, nil
}

// writePart writes a length-prefixed part, so two different splits of the same
// bytes never give one digest.
func writePart(h hash.Hash, part string) {
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(part)))
	h.Write(size[:])
	h.Write([]byte(part))
}
