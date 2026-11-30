package workflow

import (
	"errors"
	iofs "io/fs"
	"path"
	"path/filepath"
	"slices"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/snapshot"
)

// Snapshot reads the bundle of the request, or the roadmap and every bundle
// of a family, and folds the read into previous, the Snapshot of the read
// before, or the zero Snapshot for the first one. checks holds the tree checks
// the caller made of the work of each item, by the path a bundle has in the
// Snapshot. A bundle with a finding that fails keeps the facts of its last
// valid read in previous; an error is outdated schemas or a bundle that cannot
// be read, and leaves previous as the latest Snapshot.
func (r Reader) Snapshot(request Request, previous snapshot.Snapshot, checks snapshot.Checks) (snapshot.Snapshot, error) {
	s, err := r.scope(request)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	now := r.Host.Now()
	root, at := s.resolve(request.Bundle), filepath.ToSlash(request.Bundle)
	family, isFamily, err := open.Family(s.disk, r.Decoder, root, s.registry)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	if !isFamily {
		source, result, err := open.Bundle(s.disk, r.Decoder, root, s.registry)
		if err != nil {
			return snapshot.Snapshot{}, err
		}
		read := snapshot.Read{Path: at, Source: source, Result: result, Checks: checks[at]}
		if err := r.files(&read, root); err != nil {
			return snapshot.Snapshot{}, err
		}
		return snapshot.OfBundle(previous, read, now), nil
	}
	read := snapshot.FamilyRead{Path: at, Roadmap: family.Roadmap, Findings: family.RoadmapFindings}
	for _, member := range family.Members {
		bundle := snapshot.Read{Path: path.Join(at, member.Name), Name: member.Name, Source: member.Source, Result: member.Result}
		bundle.Checks = checks[bundle.Path]
		if err := r.files(&bundle, path.Join(root, member.Name)); err != nil {
			return snapshot.Snapshot{}, err
		}
		read.Members = append(read.Members, bundle)
	}
	return snapshot.OfFamily(previous, read, now), nil
}

// files adds to the read of the bundle at root the times of its files and its
// diagram files.
func (r Reader) files(read *snapshot.Read, root string) error {
	var err error
	if read.Times, err = r.times(root, read.Source); err != nil {
		return err
	}
	read.Diagrams, err = r.diagrams(root, read.Source)
	return err
}

// times returns the modification time of every regular file in the
// directories of the bundle, the files a run writes beside the Markdown files
// included. A file removed since the bundle was read is left out, because a
// run that replaces a file removes it for a moment.
func (r Reader) times(root string, source okf.Source) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	for _, directory := range source.Directories {
		entries, err := r.Host.ReadDir(filepath.FromSlash(path.Join(root, directory)))
		if errors.Is(err, iofs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() || entry.Type()&iofs.ModeSymlink != 0 {
				continue
			}
			file := path.Join(directory, entry.Name())
			info, err := r.Host.Stat(filepath.FromSlash(path.Join(root, file)))
			if errors.Is(err, iofs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			out[file] = info.ModTime()
		}
	}
	return out, nil
}

// lfsPointer is the first line of every Git LFS pointer file.
const lfsPointer = "version https://git-lfs.github.com/spec/v1\n"

// diagrams lists the regular files directly inside the diagrams directory of
// the bundle at root, in name order, and marks each Git LFS pointer by the
// start of the file alone. A link is left out, because the server does not
// follow one either, and a file removed since the bundle was read is left
// out as in times.
func (r Reader) diagrams(root string, source okf.Source) ([]snapshot.Diagram, error) {
	if !slices.Contains(source.Directories, snapshot.DiagramsDirectory) {
		return nil, nil
	}
	directory := path.Join(root, snapshot.DiagramsDirectory)
	entries, err := r.Host.ReadDir(filepath.FromSlash(directory))
	if err != nil {
		return nil, gone(err)
	}
	var out []snapshot.Diagram
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		start, err := r.Host.ReadPrefix(filepath.FromSlash(path.Join(directory, entry.Name())), len(lfsPointer))
		if err != nil {
			if err = gone(err); err != nil {
				return nil, err
			}
			continue
		}
		out = append(out, snapshot.Diagram{Name: entry.Name(), Pointer: string(start) == lfsPointer})
	}
	return out, nil
}

// gone drops an error that only says a file was removed while it was read.
func gone(err error) error {
	if errors.Is(err, iofs.ErrNotExist) {
		return nil
	}
	return err
}
