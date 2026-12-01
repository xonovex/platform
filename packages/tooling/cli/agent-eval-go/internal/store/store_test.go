package store_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/memfs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/wiring"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/document"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/store"
)

func newStore(t *testing.T) store.Store {
	t.Helper()
	v, err := wiring.NewValidator()
	if err != nil {
		t.Fatal(err)
	}
	fsys := memfs.New(nil)
	return store.Store{FS: fsys, Reader: document.Reader{FS: fsys, Validator: v}, Dir: "/results"}
}

func TestDigestIsStableAndSplitSensitive(t *testing.T) {
	first, second := store.Digest("a", "b"), store.Digest("a", "b")
	if first != second {
		t.Fatal("unstable")
	}
	if !strings.HasPrefix(store.Digest("a"), "sha256:") {
		t.Fatal("prefix")
	}
	if store.Digest("ab", "c") == store.Digest("a", "bc") {
		t.Fatal("split changes the digest")
	}
}

func TestRunID(t *testing.T) {
	id := store.RunID(model.Trigger, "my skill/x", "sha256:0123456789abcdef")
	if id != "trigger-my-skill-x-01234567" {
		t.Fatal(id)
	}
	if store.RunID(model.Output, "///", "ab") != "output-run-ab" {
		t.Fatal("an empty subject gets a placeholder")
	}
	if id := store.RunID(model.Instruction, strings.Repeat("x", 159)+"_AGENTS.md", "ab"); id != "instruction-"+strings.Repeat("x", 159)+"-ab" {
		t.Fatal(id)
	}
}

func TestSaveThenLoad(t *testing.T) {
	s := newStore(t)
	if _, found, err := s.Load("none"); err != nil || found {
		t.Fatalf("%v %v", found, err)
	}
	r := model.Results{
		Version: 1, RunID: "trigger-x-aaaaaaaa", Protocol: model.Trigger, Profile: "default",
		InputsDigest: store.Digest("d"), StartedAt: "2026-11-20T10:00:00Z", Status: model.Incomplete,
		Cases: []model.CaseResult{{ID: "q1", Outcome: model.Passed, Trials: &model.Trials{Passed: 1, Total: 1}}},
	}
	if err := s.Save(r); err != nil {
		t.Fatal(err)
	}
	got, found, err := s.Load(r.RunID)
	if err != nil || !found || got.RunID != r.RunID || len(got.Cases) != 1 {
		t.Fatalf("%v %v %+v", found, err, got)
	}
	if !strings.HasSuffix(s.File(r.RunID), "/trigger-x-aaaaaaaa/results.json") {
		t.Fatal(s.File(r.RunID))
	}
	if err := s.Save(model.Results{}); err == nil {
		t.Fatal("a run id is required")
	}
	r.Usage = &model.Usage{CostUSD: math.NaN()}
	if err := s.Save(r); err == nil {
		t.Fatal("an invalid charge must not replace the checkpoint")
	}
	if got, found, err := s.Load(r.RunID); err != nil || !found || got.Usage != nil {
		t.Fatalf("the previous checkpoint was lost: %+v, %t, %v", got, found, err)
	}
}

func TestLoadRejectsAnInvalidCheckpoint(t *testing.T) {
	s := newStore(t)
	_ = s.FS.WriteFile(s.File("bad"), []byte(`{"version":1}`))
	if _, _, err := s.Load("bad"); err == nil {
		t.Fatal("want an error")
	}
}

func TestLatestMatchesTheFullDigestAndUsesTheStartTime(t *testing.T) {
	s := newStore(t)
	digest := store.Digest("d")
	prefix := store.RunID(model.Trigger, "x", digest)
	if _, found, err := s.Latest(prefix, digest); found || err != nil {
		t.Fatalf("found = %t, error = %v", found, err)
	}
	results := model.Results{
		Version: 1, Protocol: model.Trigger, Profile: "default",
		InputsDigest: digest, Status: model.Incomplete, Cases: []model.CaseResult{},
	}
	for _, start := range []struct{ suffix, time string }{
		{"", "2026-11-20T10:00:00Z"},
		{"-z", "2026-11-20T10:00:00.000000001Z"},
		{"-a", "2026-11-20T10:00:00.000000002Z"},
	} {
		results.RunID, results.StartedAt = prefix+start.suffix, start.time
		if err := s.Save(results); err != nil {
			t.Fatal(err)
		}
	}
	results.RunID, results.InputsDigest, results.StartedAt = prefix+"-other", store.Digest("other"), "2026-11-20T10:10:00Z"
	if err := s.Save(results); err != nil {
		t.Fatal(err)
	}
	if err := s.FS.MkdirAll(s.Dir + "/" + prefix + "-empty"); err != nil {
		t.Fatal(err)
	}
	if err := s.FS.MkdirAll(s.Dir + "/unrelated"); err != nil {
		t.Fatal(err)
	}
	if got, found, err := s.Latest(prefix, digest); !found || err != nil || got.RunID != prefix+"-a" {
		t.Fatalf("run = %q, found = %t, error = %v", got.RunID, found, err)
	}
	if err := s.FS.WriteFile(s.File(prefix+"-bad"), []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Latest(prefix, digest); err == nil {
		t.Fatal("want an error for a malformed checkpoint")
	}
}

func TestCheckpointsUsesTheRunDirectoryIdentity(t *testing.T) {
	s := newStore(t)
	results := model.Results{
		Version: 1, Protocol: model.Trigger, Profile: "default",
		RunID: "trigger-x-aaaaaaaa", InputsDigest: store.Digest("d"),
		StartedAt: "2026-11-20T10:00:00Z", Status: model.Incomplete, Cases: []model.CaseResult{},
	}
	if err := s.Save(results); err != nil {
		t.Fatal(err)
	}
	data, err := s.FS.ReadFile(s.File(results.RunID))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.FS.WriteFile(s.File("copied"), data); err != nil {
		t.Fatal(err)
	}
	if err := s.FS.WriteFile(s.Dir+"/readme.txt", nil); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for checkpoint, err := range s.Checkpoints() {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, checkpoint.RunID)
	}
	if len(ids) != 1 || ids[0] != results.RunID {
		t.Fatalf("run ids = %v, want %q", ids, results.RunID)
	}
	for range s.Checkpoints() {
		break
	}
}

type unreadableDirectory struct{ fs.FileSystem }

func (unreadableDirectory) ReadDir(string) ([]fs.Entry, error) {
	return nil, errors.New("access denied")
}

func TestLatestReportsDirectoryReadErrors(t *testing.T) {
	s := newStore(t)
	s.FS = unreadableDirectory{s.FS}
	if _, _, err := s.Latest("trigger-x-aaaaaaaa", store.Digest("d")); err == nil {
		t.Fatal("want a directory read error")
	}
}
