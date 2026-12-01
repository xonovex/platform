package record

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/schemas"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/wiring"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"
)

var started = time.Date(2026, time.November, 20, 12, 30, 5, 0, time.UTC)

func exited(code int) Record {
	return Record{
		StartedAt: started,
		EndedAt:   started.Add(2 * time.Second),
		Status:    StatusExited,
		ExitCode:  &code,
		Agent:     Agent{Name: "claude", VersionProbe: "claude --version", Provider: "glm"},
		Axes: Axes{
			Isolation: "bwrap", Provision: "nix", Network: "managed",
			Workspace: Workspace{Mode: ModeCheckout, VCS: "git", Branch: "feature"}, Terminal: "tmux",
		},
		Guarantees:  []Guarantee{{Name: "pinned-provision", Required: true, Provided: true}},
		Overlay:     Overlay{Plugins: []Digest{{Name: "plugin-core", Digest: "sha256:" + strings.Repeat("a", 64)}}},
		Credentials: []string{"TOKEN"},
		WorkDir:     "/work/repo",
		Config:      Config{Sources: []Source{{Layer: "user", Path: "/home/user/.config/agentic/agentic.json"}, {Layer: "flags"}}, Decided: map[string][]string{"isolation": {"flags"}}},
	}
}

// validateRecord checks data against the run record schema and returns the
// violations as one error, or nil.
func validateRecord(t *testing.T, data []byte) error {
	t.Helper()
	validator, err := wiring.NewValidator()
	if err != nil {
		t.Fatalf("compile the contract schemas: %v", err)
	}
	violations, err := validator.Validate(schemas.RunRecord, data)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(violations) > 0 {
		return fmt.Errorf("%+v", violations)
	}
	return nil
}

func TestMarshalProducesADocumentThatSatisfiesTheSchema(t *testing.T) {
	failed := Record{StartedAt: started, EndedAt: started, Status: StatusFailed, Error: "isolation bwrap is not available",
		Agent: Agent{Name: "claude", VersionProbe: "claude --version"}, Axes: Axes{Isolation: "bwrap", Provision: "none", Network: "host", Workspace: Workspace{Mode: ModeInPlace}}, WorkDir: "/work"}
	for name, r := range map[string]Record{"exited": exited(0), "failed to start": failed} {
		r.ID = "20261120T123005Z"
		data, err := Marshal(r)
		if err != nil {
			t.Fatalf("%s: Marshal() error = %v", name, err)
		}
		if err := validateRecord(t, data); err != nil {
			t.Errorf("%s: the record violates the schema: %v\n%s", name, err, data)
		}
		if !strings.HasSuffix(string(data), "}\n") {
			t.Errorf("%s: the record must end with a newline", name)
		}
	}
}

func TestSchemaRejectsABrokenRecord(t *testing.T) {
	good := exited(0)
	good.ID = "20261120T123005Z"
	data, err := Marshal(good)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("the record is not JSON: %v", err)
	}
	broken := map[string]func(map[string]any){
		"unknown member":          func(d map[string]any) { d["secret"] = "x" },
		"bad id":                  func(d map[string]any) { d["id"] = "../x" },
		"bad status":              func(d map[string]any) { d["status"] = "crashed" },
		"exited without a code":   func(d map[string]any) { delete(d, "exitCode") },
		"failed with a code":      func(d map[string]any) { d["status"] = "failed-to-start"; d["error"] = "x" },
		"failed without an error": func(d map[string]any) { d["status"] = "failed-to-start"; delete(d, "exitCode") },
		"a digest that is no digest": func(d map[string]any) {
			d["overlay"].(map[string]any)["plugins"] = []any{map[string]any{"name": "p", "digest": "abc"}}
		},
		"credential as an object": func(d map[string]any) { d["credentials"] = []any{map[string]any{"TOKEN": "value"}} },
		"bad layer": func(d map[string]any) {
			d["config"].(map[string]any)["decided"] = map[string]any{"agent": []any{"cloud"}}
		},
		"missing agent": func(d map[string]any) { delete(d, "agent") },
	}
	for name, mutate := range broken {
		var copyOf map[string]any
		if err := json.Unmarshal(data, &copyOf); err != nil {
			t.Fatalf("copy: %v", err)
		}
		mutate(copyOf)
		mutated, _ := json.Marshal(copyOf)
		if err := validateRecord(t, mutated); err == nil {
			t.Errorf("%s: the schema accepted the document", name)
		}
	}
}

func TestUnmarshalRoundTripsAndRefusesAnotherVersion(t *testing.T) {
	r := exited(3)
	r.ID = "20261120T123005Z"
	data, err := Marshal(r)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	got, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	want := r.normalize()
	want.Overlay.Directories = []Digest{}
	if !reflect.DeepEqual(got.Agent, want.Agent) || got.ID != want.ID || *got.ExitCode != 3 || got.Status != StatusExited {
		t.Errorf("round trip = %+v, want %+v", got, want)
	}
	if _, err := Unmarshal([]byte(`{"schemaVersion": 2}`)); err == nil || !strings.Contains(err.Error(), "version 2") {
		t.Errorf("Unmarshal(version 2) error = %v, want a version refusal", err)
	}
	if _, err := Unmarshal([]byte(`not json`)); err == nil {
		t.Error("Unmarshal(garbage) error = nil, want a decode error")
	}
}

func TestMarshalNeverEmitsNullCollections(t *testing.T) {
	data, err := Marshal(Record{StartedAt: started, EndedAt: started, Status: StatusFailed, Error: "x"})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if strings.Contains(string(data), "null") {
		t.Errorf("the record has a null member:\n%s", data)
	}
}

func newStore(t *testing.T) (Store, *oshosttest.Fake) {
	t.Helper()
	files := oshosttest.New()
	store, err := NewStore(files, "/state/agentic/runs")
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	return store, files
}

func TestStoreWritesPrivateRecordsWithDistinctIDs(t *testing.T) {
	store, files := newStore(t)
	first, err := store.Write(exited(0))
	if err != nil || first != "20261120T123005Z" {
		t.Fatalf("Write() = (%q, %v), want the id of the start second", first, err)
	}
	second, err := store.Write(exited(1))
	if err != nil || second != "20261120T123005Z-2" {
		t.Fatalf("Write(same second) = (%q, %v), want a suffixed id", second, err)
	}
	info, err := files.Stat("/state/agentic/runs/" + first + ".json")
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("record file = (%v, %v), want a private file", info, err)
	}
	if store.Dir() != "/state/agentic/runs" {
		t.Errorf("Dir() = %q", store.Dir())
	}
	read, err := store.Read(second)
	if err != nil || read.ID != second || *read.ExitCode != 1 {
		t.Errorf("Read() = (%+v, %v), want the second record", read, err)
	}
}

func TestStoreKeepsTheIDARunCarriesWhileItIsFree(t *testing.T) {
	store, _ := newStore(t)
	carried := exited(0)
	carried.ID = "20261120T123005Z-7"
	if got, err := store.Write(carried); err != nil || got != "20261120T123005Z-7" {
		t.Errorf("Write(carried id) = (%q, %v), want the carried id", got, err)
	}
	if got, err := store.Write(carried); err != nil || got != "20261120T123005Z" {
		t.Errorf("Write(taken id) = (%q, %v), want the first free id", got, err)
	}
	carried.ID = "../escape"
	if got, err := store.Write(carried); err != nil || got != "20261120T123005Z-2" {
		t.Errorf("Write(invalid id) = (%q, %v), want a free id", got, err)
	}
}

func TestStoreReservesDistinctIDsAndPublishesRecordsInAnyOrder(t *testing.T) {
	first, files := newStore(t)
	second, err := NewStore(files, first.Dir())
	if err != nil {
		t.Fatal(err)
	}
	firstID, finishFirst, err := first.Reserve(started)
	if err != nil || firstID != "20261120T123005Z" {
		t.Fatalf("first Reserve() = (%q, %v)", firstID, err)
	}
	secondID, finishSecond, err := second.Reserve(started)
	if err != nil || secondID != firstID+"-2" {
		t.Fatalf("second Reserve() = (%q, %v)", secondID, err)
	}
	if records, err := first.List(); err != nil || len(records) != 0 {
		t.Fatalf("List() during runs = (%+v, %v), want no records", records, err)
	}
	if err := finishSecond(exited(2)); err != nil {
		t.Fatal(err)
	}
	third := exited(3)
	third.ID = firstID
	if id, err := second.Write(third); err != nil || id != firstID+"-3" {
		t.Fatalf("Write() = (%q, %v), want the next unreserved id", id, err)
	}
	if err := finishFirst(exited(1)); err != nil {
		t.Fatal(err)
	}
	if err := finishFirst(exited(99)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("publishing the same reservation twice = %v", err)
	}
	for id, code := range map[string]int{firstID: 1, secondID: 2, firstID + "-3": 3} {
		r, err := first.Read(id)
		if err != nil || r.ID != id || r.ExitCode == nil || *r.ExitCode != code {
			t.Errorf("Read(%q) = (%+v, %v), want exit code %d", id, r, err, code)
		}
	}
}

func TestStoreListsNewestFirst(t *testing.T) {
	store, _ := newStore(t)
	older := exited(0)
	older.StartedAt = started.Add(-time.Hour)
	for _, r := range []Record{older, exited(1), exited(2)} {
		if _, err := store.Write(r); err != nil {
			t.Fatalf("Write() error = %v", err)
		}
	}
	records, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	var ids []string
	for _, r := range records {
		ids = append(ids, r.ID)
	}
	want := []string{"20261120T123005Z-2", "20261120T123005Z", "20261120T113005Z"}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("List() ids = %v, want %v", ids, want)
	}
}

func TestStoreListIgnoresForeignFilesAndAnAbsentDirectory(t *testing.T) {
	store, files := newStore(t)
	if records, err := store.List(); err != nil || len(records) != 0 {
		t.Fatalf("List(absent) = (%v, %v), want none", records, err)
	}
	files.AddFile("/state/agentic/runs/notes.txt", "x", 0o600).AddDir("/state/agentic/runs/20261120T123005Z.json")
	if records, err := store.List(); err != nil || len(records) != 0 {
		t.Fatalf("List(foreign files) = (%v, %v), want none", records, err)
	}
}

func TestStoreReadRefusesABadIDAndAMissingOrBrokenRecord(t *testing.T) {
	store, files := newStore(t)
	for _, id := range []string{"../../etc/passwd", "", "latest", "20261120T123005Z/x"} {
		if _, err := store.Read(id); err == nil || !strings.Contains(err.Error(), "not a run record id") {
			t.Errorf("Read(%q) error = %v, want an id refusal", id, err)
		}
	}
	if _, err := store.Read("20261120T123005Z"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Read(missing) error = %v, want a missing-file error", err)
	}
	files.AddFile("/state/agentic/runs/20261120T123005Z.json", "not json", 0o600)
	if _, err := store.Read("20261120T123005Z"); err == nil || !strings.Contains(err.Error(), "20261120T123005Z") {
		t.Errorf("Read(broken) error = %v, want the record named", err)
	}
	if _, err := store.List(); err == nil {
		t.Error("List() with a broken record error = nil, want it reported")
	}
}

func TestNewStoreRefusesARelativeDirectory(t *testing.T) {
	for _, dir := range []string{"runs", "/a/../b", "/a/"} {
		if _, err := NewStore(oshosttest.New(), dir); err == nil {
			t.Errorf("NewStore(%q) error = nil, want a refusal", dir)
		}
	}
}

type brokenFiles struct {
	oshosttest.Faulty
	statErr error
}

func (b brokenFiles) Stat(p string) (fs.FileInfo, error) {
	if b.statErr != nil {
		return nil, b.statErr
	}
	return b.Fake.Stat(p)
}

func TestStoreReportsDiskFailures(t *testing.T) {
	for _, name := range []string{"mkdir", "write", "lock"} {
		files := oshosttest.Faulty{Fake: oshosttest.New(), Fail: oshosttest.FailOn(name)}
		store, err := NewStore(files, "/state/runs")
		if err != nil {
			t.Fatalf("NewStore() error = %v", err)
		}
		if _, err := store.Write(exited(0)); err == nil {
			t.Errorf("%s: Write() error = nil, want the failure reported", name)
		}
	}
	carried := exited(0)
	carried.ID = "20261120T123005Z"
	denied := errors.New("denied")
	broken, _ := NewStore(brokenFiles{Faulty: oshosttest.Faulty{Fake: oshosttest.New()}, statErr: denied}, "/state/runs")
	if _, err := broken.Write(carried); err == nil || !strings.Contains(err.Error(), "denied") {
		t.Errorf("Write(carried id) error = %v, want the failure reported", err)
	}
	if _, _, err := broken.Reserve(started); !errors.Is(err, denied) {
		t.Errorf("Reserve() error = %v, want the failure reported", err)
	}
	store, _ := NewStore(oshosttest.Faulty{Fake: oshosttest.New(), Fail: oshosttest.FailOn("readdir")}, "/state/runs")
	if _, err := store.List(); !errors.Is(err, oshosttest.ErrInjected) {
		t.Errorf("List() error = %v, want the failure reported", err)
	}
}

func TestStoreCanPublishAReservationAfterADiskFailure(t *testing.T) {
	for _, operation := range []string{"lock", "write", "rename"} {
		t.Run(operation, func(t *testing.T) {
			var fail bool
			files := oshosttest.Faulty{Fake: oshosttest.New(), Fail: func(op, _ string) error {
				if fail && op == operation {
					return oshosttest.ErrInjected
				}
				return nil
			}}
			store, _ := NewStore(files, "/state/runs")
			id, finish, err := store.Reserve(started)
			if err != nil {
				t.Fatal(err)
			}
			fail = true
			if err := finish(exited(0)); !errors.Is(err, oshosttest.ErrInjected) {
				t.Fatalf("publish error = %v, want the disk failure", err)
			}
			if _, err := store.Read(id); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("Read() after the failure = %v, want no record", err)
			}
			fail = false
			if err := finish(exited(0)); err != nil {
				t.Fatalf("retry publishing the same reservation: %v", err)
			}
		})
	}
}

func TestStoreGivesUpWhenEveryIDIsTaken(t *testing.T) {
	store, files := newStore(t)
	files.AddFile("/state/agentic/runs/20261120T123005Z.json", "{}", 0o600)
	for suffix := 2; suffix <= maxSuffix; suffix++ {
		files.AddFile("/state/agentic/runs/20261120T123005Z-"+strconv.Itoa(suffix)+".json", "{}", 0o600)
	}
	if _, err := store.Write(exited(0)); err == nil || !strings.Contains(err.Error(), "no free run record id") {
		t.Errorf("Write() error = %v, want the exhaustion reported", err)
	}
}

func TestMarshalReportsATimeJSONCannotEncode(t *testing.T) {
	r := exited(0)
	r.EndedAt = time.Date(10000, time.January, 1, 0, 0, 0, 0, time.UTC)
	if _, err := Marshal(r); err == nil {
		t.Error("Marshal() error = nil, want the encoding failure")
	}
	store, _ := newStore(t)
	if _, err := store.Write(r); err == nil {
		t.Error("Write() error = nil, want the encoding failure")
	}
}
