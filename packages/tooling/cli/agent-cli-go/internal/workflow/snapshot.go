package workflow

import (
	"errors"
	iofs "io/fs"
	"path"
	"path/filepath"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/open"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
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
		if read.Times, err = r.times(root, source); err != nil {
			return snapshot.Snapshot{}, err
		}
		return snapshot.OfBundle(previous, read, now), nil
	}
	read := snapshot.FamilyRead{Path: at, Roadmap: family.Roadmap, Findings: family.RoadmapFindings}
	for _, member := range family.Members {
		bundle := snapshot.Read{Path: path.Join(at, member.Name), Name: member.Name, Source: member.Source, Result: member.Result}
		bundle.Checks = checks[bundle.Path]
		if bundle.Times, err = r.times(path.Join(root, member.Name), member.Source); err != nil {
			return snapshot.Snapshot{}, err
		}
		read.Members = append(read.Members, bundle)
	}
	return snapshot.OfFamily(previous, read, now), nil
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
