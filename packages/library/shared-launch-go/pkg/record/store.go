package record

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Files is the port the store reaches the disk through.
type Files interface {
	ReadFile(path string) ([]byte, error)
	ReadDir(path string) ([]fs.DirEntry, error)
	Stat(path string) (fs.FileInfo, error)
	MkdirAll(path string, perm fs.FileMode) error
	WriteFile(path string, data []byte, perm fs.FileMode) error
	LockFile(path string) (io.Closer, error)
	Rename(oldPath, newPath string) error
}

var idPattern = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}Z(-[0-9]+)?$`)

// ValidID reports whether id has the form Write assigns, so that an id read from
// the command line cannot name a path.
func ValidID(id string) bool { return idPattern.MatchString(id) }

const (
	extension = ".json"
	// maxSuffix bounds the search for a free id among runs that started in one second.
	maxSuffix = 1000
)

// Store is the directory of run records.
type Store struct {
	files Files
	dir   string
}

// NewStore returns the store at dir, which must be a clean absolute path.
func NewStore(files Files, dir string) (Store, error) {
	if !path.IsAbs(dir) || path.Clean(dir) != dir {
		return Store{}, fmt.Errorf("the run record directory %q is not a clean absolute path", dir)
	}
	return Store{files: files, dir: dir}, nil
}

// Dir returns the directory of the store.
func (s Store) Dir() string { return s.dir }

// Reserve claims an id at the start of a run and returns the function that
// publishes its finished record. Unfinished runs reserve their ids without
// appearing in the run history.
func (s Store) Reserve(at time.Time) (string, func(Record) error, error) {
	id, err := s.reserve("", at)
	if err != nil {
		return "", nil, err
	}
	return id, func(r Record) error { return s.publish(id, r) }, nil
}

// Write writes the record as a private file and returns its id. A record keeps
// the id it carries while no other record uses it, and otherwise gets the first
// free id of its start time, so two runs that start in one second get distinct
// ids.
func (s Store) Write(r Record) (string, error) {
	id, err := s.reserve(r.ID, r.StartedAt)
	if err != nil {
		return "", err
	}
	if err := s.publish(id, r); err != nil {
		return "", err
	}
	return id, nil
}

func (s Store) reserve(preferred string, at time.Time) (id string, err error) {
	if err := s.files.MkdirAll(s.dir, 0o700); err != nil {
		return "", fmt.Errorf("create the run record directory: %w", err)
	}
	guard, err := s.lock()
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, guard.Close()) }()

	id, err = s.freeID(preferred, at)
	if err != nil {
		return "", err
	}
	if err := s.files.WriteFile(s.pending(id), nil, 0o600); err != nil {
		return "", fmt.Errorf("reserve run record %s: %w", id, err)
	}
	return id, nil
}

func (s Store) publish(id string, r Record) (err error) {
	r.ID = id
	data, err := Marshal(r)
	if err != nil {
		return err
	}
	guard, err := s.lock()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, guard.Close()) }()

	pending := s.pending(id)
	if _, err := s.files.Stat(pending); err != nil {
		return fmt.Errorf("check the reservation for run record %s: %w", id, err)
	}
	if err := s.files.WriteFile(pending, data, 0o600); err != nil {
		return fmt.Errorf("write the run record: %w", err)
	}
	if err := s.files.Rename(pending, s.file(id)); err != nil {
		return fmt.Errorf("publish run record %s: %w", id, err)
	}
	return nil
}

func (s Store) lock() (io.Closer, error) {
	guard, err := s.files.LockFile(path.Join(s.dir, ".lock"))
	if err != nil {
		return nil, fmt.Errorf("lock the run record directory: %w", err)
	}
	return guard, nil
}

// freeID keeps the preferred id if available, then looks at the run's start second.
func (s Store) freeID(preferred string, at time.Time) (string, error) {
	if ValidID(preferred) {
		if free, err := s.free(preferred); err != nil || free {
			return preferred, err
		}
	}
	base := at.UTC().Format("20060102T150405Z")
	for suffix := 1; suffix <= maxSuffix; suffix++ {
		id := base
		if suffix > 1 {
			id = fmt.Sprintf("%s-%d", base, suffix)
		}
		if free, err := s.free(id); err != nil || free {
			return id, err
		}
	}
	return "", fmt.Errorf("no free run record id for %s", base)
}

// free checks published records and reservations under the same lock as publication.
func (s Store) free(id string) (bool, error) {
	for _, file := range []string{s.file(id), s.pending(id)} {
		_, err := s.files.Stat(file)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return false, fmt.Errorf("check the run record %s: %w", id, err)
		}
		return false, nil
	}
	return true, nil
}

func (s Store) file(id string) string { return path.Join(s.dir, id+extension) }

func (s Store) pending(id string) string { return path.Join(s.dir, "."+id+".pending") }

// Read returns the record with the id.
func (s Store) Read(id string) (Record, error) {
	if !ValidID(id) {
		return Record{}, fmt.Errorf("%q is not a run record id", id)
	}
	data, err := s.files.ReadFile(s.file(id))
	if err != nil {
		return Record{}, fmt.Errorf("read the run record %s: %w", id, err)
	}
	r, err := Unmarshal(data)
	if err != nil {
		return Record{}, fmt.Errorf("run record %s: %w", id, err)
	}
	return r, nil
}

// List returns the records, newest first. A store that does not exist yet has none.
func (s Store) List() ([]Record, error) {
	entries, err := s.files.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the run records: %w", err)
	}
	var ids []string
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), extension)
		if ok && !entry.IsDir() && ValidID(id) {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return newer(ids[i], ids[j]) })
	records := make([]Record, 0, len(ids))
	for _, id := range ids {
		r, err := s.Read(id)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, nil
}

// newer orders ids by their start second, then by their suffix, newest first.
func newer(a, b string) bool {
	baseA, suffixA, _ := strings.Cut(a, "-")
	baseB, suffixB, _ := strings.Cut(b, "-")
	if baseA != baseB {
		return baseA > baseB
	}
	return len(suffixA) > len(suffixB) || len(suffixA) == len(suffixB) && suffixA > suffixB
}
