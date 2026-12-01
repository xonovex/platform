// Package store keeps eval results on disk as one checkpointed file per run, so
// an interrupted run resumes at the first case it lacks. The run id names the
// protocol, the subject and a digest of the inputs, so a resumer finds only a
// run whose inputs have not changed.
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"iter"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/document"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

// ResultsFile is the name of the checkpoint file inside a run directory.
const ResultsFile = "results.json"

var unsafeName = regexp.MustCompile(`[^a-z0-9]+`)

// DigestPrefix starts every digest, as the results schema requires.
const DigestPrefix = "sha256:"

// Digest hashes the inputs of a run. The parts are length-prefixed so two
// different splits of the same bytes never collide.
func Digest(parts ...string) string {
	h := sha256.New()
	for _, part := range parts {
		h.Write([]byte{byte(len(part) >> 24), byte(len(part) >> 16), byte(len(part) >> 8), byte(len(part))})
		h.Write([]byte(part))
	}
	return DigestPrefix + hex.EncodeToString(h.Sum(nil))
}

// RunID is the common prefix of the attempts with matching inputs.
func RunID(protocol model.Protocol, subject, digest string) string {
	name := strings.Trim(unsafeName.ReplaceAllString(strings.ToLower(subject), "-"), "-")
	if len(name) > 160 {
		name = strings.TrimRight(name[:160], "-")
	}
	if name == "" {
		name = "run"
	}
	short := strings.TrimPrefix(digest, DigestPrefix)
	if len(short) > 8 {
		short = short[:8]
	}
	return string(protocol) + "-" + name + "-" + short
}

// Store reads and writes run results below a directory.
type Store struct {
	FS     fs.FileSystem
	Reader document.Reader
	Dir    string
}

// File returns the checkpoint path of a run.
func (s Store) File(runID string) string { return path.Join(s.Dir, runID, ResultsFile) }

// Load returns the saved results of a run. The bool is false when the run has no
// checkpoint yet.
func (s Store) Load(runID string) (model.Results, bool, error) {
	file := s.File(runID)
	if ok, err := fs.Exists(s.FS, file); err != nil || !ok {
		return model.Results{}, false, err
	}
	results, err := s.Reader.Results(file)
	if err != nil {
		return model.Results{}, false, err
	}
	return results, true, nil
}

// Latest finds the most recent checkpoint with these inputs, including
// checkpoints whose path predates the per-attempt suffix.
func (s Store) Latest(prefix, digest string) (model.Results, bool, error) {
	var latest model.Results
	var latestStart time.Time
	for results, err := range s.checkpoints(prefix) {
		if err != nil {
			return model.Results{}, false, err
		}
		if results.InputsDigest != digest {
			continue
		}
		start, err := time.Parse(time.RFC3339Nano, results.StartedAt)
		if err != nil {
			return model.Results{}, false, err
		}
		if !start.Before(latestStart) {
			latest, latestStart = results, start
		}
	}
	return latest, latest.RunID != "", nil
}

// Checkpoints iterates over saved run results in the store.
func (s Store) Checkpoints() iter.Seq2[model.Results, error] {
	return s.checkpoints("")
}

func (s Store) checkpoints(prefix string) iter.Seq2[model.Results, error] {
	return func(yield func(model.Results, error) bool) {
		children, err := s.FS.ReadDir(s.Dir)
		if errors.Is(err, fs.ErrNotExist) {
			return
		}
		if err != nil {
			yield(model.Results{}, err)
			return
		}
		for _, entry := range children {
			if !entry.IsDir || (prefix != "" && entry.Name != prefix && !strings.HasPrefix(entry.Name, prefix+"-")) {
				continue
			}
			results, found, err := s.Load(entry.Name)
			if err != nil {
				yield(model.Results{}, err)
				return
			}
			if found && results.RunID == entry.Name && !yield(results, nil) {
				return
			}
		}
	}
}

// Save writes the results of a run, replacing the earlier checkpoint.
func (s Store) Save(results model.Results) error {
	if results.RunID == "" {
		return errors.New("results have no run id")
	}
	data, err := model.Encode(results)
	if err != nil {
		return err
	}
	return s.FS.WriteFile(s.File(results.RunID), data)
}
