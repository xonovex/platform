package treecheck_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck/treechecktest"
)

const (
	work        workflow.ConceptID  = "work/refund-email-c5rt"
	bundle                          = "/repo/plans/order-refunds"
	tree                            = "d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4"
	change                          = "c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3"
	worktreeDir                     = "../repo-feature-refund-email-c5rt"
	jj          workflow.HashMethod = "jj"
)

var at = time.Date(2026, time.November, 26, 9, 30, 0, 0, time.UTC)

// model returns a bundle with the work item, its notes when worktree is not
// empty, and its verdict when v is not nil.
func model(v *workflow.Verdict, worktree string) workflow.Model {
	m := workflow.Model{WorkItems: []workflow.WorkItem{{Meta: workflow.Meta{ID: work}, Kind: workflow.Item}}}
	if worktree != "" {
		m.ImplementationNotes = []workflow.ImplementationNotes{{Meta: workflow.Meta{ID: "implementation/refund-email-c5rt/notes"}, Work: work, Worktree: worktree, Branch: "repo/feature/refund-email-c5rt"}}
	}
	if v != nil {
		v.Meta, v.Work = workflow.Meta{ID: "verdicts/refund-email-c5rt"}, work
		m.Verdicts = []workflow.Verdict{*v}
	}
	return m
}

func gitVerdict() *workflow.Verdict {
	return &workflow.Verdict{WorktreeHashMethod: workflow.HashGit, WorktreeHash: tree, ChangeHashMethod: workflow.HashGit, ChangeHash: change, Source: workflow.Independent}
}

func checker(adapters map[workflow.HashMethod]treecheck.Adapter) treecheck.Checker {
	return treecheck.Checker{Adapters: adapters, Clock: treechecktest.Clock{At: at}}
}

func check(t *testing.T, c treecheck.Checker, m workflow.Model) treecheck.Result {
	t.Helper()
	r, found := c.Item(context.Background(), m, bundle, work)
	if !found {
		t.Fatal("the item was not found")
	}
	if !r.At.Equal(at) {
		t.Errorf("at = %v, want the instant of the check", r.At)
	}
	return r
}

// freshness is what the proof of the library derives from the result.
func freshness(m workflow.Model, r treecheck.Result) progress.Freshness {
	return progress.Of(m, m.WorkItems[0]).Proof(r.Current).Freshness
}

func TestAWorktreeTheRepositoryListsIsHashedAndCompared(t *testing.T) {
	for _, tt := range []struct {
		hash string
		want progress.Freshness
	}{{tree, progress.Matches}, {"e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5e5", progress.Differs}} {
		adapter := &treechecktest.Adapter{Worktrees: map[string]treecheck.Found{worktreeDir: {Presence: treecheck.Present, Hash: tt.hash, Path: "/repo-feature-refund-email-c5rt"}}}
		m := model(gitVerdict(), worktreeDir)

		r := check(t, checker(map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: adapter}), m)

		want := progress.Current{Target: progress.Worktree, Method: workflow.HashGit, Hash: tt.hash}
		if r.State != treecheck.Hashed || r.Current != want || r.Path != "/repo-feature-refund-email-c5rt" {
			t.Errorf("result = %+v", r)
		}
		if got := freshness(m, r); got != tt.want {
			t.Errorf("freshness of %s = %s, want %s", tt.hash, got, tt.want)
		}
		if !reflect.DeepEqual(adapter.Asked, []treecheck.Worktree{{Bundle: bundle, Path: worktreeDir, Branch: "repo/feature/refund-email-c5rt"}}) {
			t.Errorf("asked = %+v", adapter.Asked)
		}
	}
}

// TestAHashOfAnotherMethodIsNotCheckedWithTheReason is criterion c3 for a
// verdict whose hashes another technology made: no adapter serves them, so the
// check gives no hash and names the method.
func TestAHashOfAnotherMethodIsNotCheckedWithTheReason(t *testing.T) {
	gitAdapter := &treechecktest.Adapter{}
	v := gitVerdict()
	v.WorktreeHashMethod, v.ChangeHashMethod = jj, jj
	m := model(v, worktreeDir)

	r := check(t, checker(map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: gitAdapter}), m)

	if r.State != treecheck.NotChecked || r.Current != (progress.Current{}) || !strings.Contains(r.Reason, `no tree-check adapter serves hashes made by "jj"`) {
		t.Errorf("result = %+v", r)
	}
	if got := freshness(m, r); got != progress.NotChecked {
		t.Errorf("freshness = %s", got)
	}
	if len(gitAdapter.Asked) != 0 {
		t.Errorf("the git adapter was asked %+v", gitAdapter.Asked)
	}
}

// TestAHashOfTheMethodNoneIsNotCheckableWithTheReason is criterion c3 for
// work without version control: no adapter is asked, and the proof agrees.
func TestAHashOfTheMethodNoneIsNotCheckableWithTheReason(t *testing.T) {
	adapter := &treechecktest.Adapter{}
	v := &workflow.Verdict{WorktreeHashMethod: workflow.HashNone, ChangeHashMethod: workflow.HashNone, Source: workflow.Independent}
	m := model(v, "/plain/directory")

	r := check(t, checker(map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: adapter, workflow.HashNone: adapter}), m)

	if r.State != treecheck.NotCheckable || !strings.Contains(r.Reason, "no version control served the work") {
		t.Errorf("result = %+v", r)
	}
	if got := freshness(m, r); got != progress.NotCheckable {
		t.Errorf("freshness = %s", got)
	}
	if len(adapter.Asked)+len(adapter.Searched) != 0 {
		t.Errorf("an adapter was asked for the method none: %+v %+v", adapter.Asked, adapter.Searched)
	}
}

func TestAWorktreeThatIsGoneAndAnEmptyChangeIsNotCheckable(t *testing.T) {
	adapter := &treechecktest.Adapter{}
	v := gitVerdict()
	v.ChangeHashMethod, v.ChangeHash = workflow.HashNone, ""
	m := model(v, worktreeDir)

	r := check(t, checker(map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: adapter}), m)

	if r.State != treecheck.NotCheckable || !strings.Contains(r.Reason, "records no change hash") || len(adapter.Searched) != 0 {
		t.Errorf("result = %+v, searched %+v", r, adapter.Searched)
	}
	if got := freshness(m, r); got != progress.NotCheckable {
		t.Errorf("freshness = %s", got)
	}
}

func TestAnItemWithoutAVerdictIsNotCheckable(t *testing.T) {
	r := check(t, checker(nil), model(nil, worktreeDir))
	if r.State != treecheck.NotCheckable || r.Reason != "the item has no verdict" {
		t.Errorf("result = %+v", r)
	}
}

func TestAVerdictWithoutAMethodOrNotesIsNotChecked(t *testing.T) {
	adapters := map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: &treechecktest.Adapter{}}
	v := gitVerdict()
	v.WorktreeHashMethod = ""
	if r := check(t, checker(adapters), model(v, worktreeDir)); r.State != treecheck.NotChecked || r.Reason != "the verdict names no hash method" {
		t.Errorf("no method: %+v", r)
	}
	if r := check(t, checker(adapters), model(gitVerdict(), "")); r.State != treecheck.NotChecked || !strings.Contains(r.Reason, "no implementation notes record the worktree") {
		t.Errorf("no notes: %+v", r)
	}
}

func TestAWorktreeElsewhereIsReportedWithItsPath(t *testing.T) {
	adapter := &treechecktest.Adapter{Worktrees: map[string]treecheck.Found{worktreeDir: {Presence: treecheck.Moved, Path: "/moved", Reason: "listed at /moved"}}}
	m := model(gitVerdict(), worktreeDir)

	r := check(t, checker(map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: adapter}), m)

	if r.State != treecheck.Elsewhere || r.Path != "/moved" || r.Reason != "listed at /moved" || r.Current != (progress.Current{}) || len(adapter.Searched) != 0 {
		t.Errorf("result = %+v", r)
	}
}

func TestAGoneWorktreeIsFoundDeliveredByItsChangeHash(t *testing.T) {
	adapter := &treechecktest.Adapter{Revisions: map[string]string{change: "9e8d933d"}}
	m := model(gitVerdict(), worktreeDir)

	r := check(t, checker(map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: adapter}), m)

	if r.State != treecheck.Delivered || r.Revision != "9e8d933d" || r.Current != (progress.Current{Target: progress.Change, Method: workflow.HashGit, Hash: change}) {
		t.Errorf("result = %+v", r)
	}
	if got := progress.Of(m, m.WorkItems[0]).Proof(r.Current); !got.Proven() {
		t.Errorf("proof = %+v, want proven by the delivered change", got)
	}
	if !reflect.DeepEqual(adapter.Searched, []treechecktest.Search{{Bundle: bundle, Change: change}}) {
		t.Errorf("searched = %+v", adapter.Searched)
	}
}

func TestAGoneWorktreeWithoutItsChangeOnTheMainLineIsNotProvable(t *testing.T) {
	m := model(gitVerdict(), worktreeDir)

	r := check(t, checker(map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: &treechecktest.Adapter{}}), m)

	if r.State != treecheck.NotProvable || r.Revision != "" || !strings.Contains(r.Reason, "no revision on the main line") {
		t.Errorf("result = %+v", r)
	}
	if got := progress.Of(m, m.WorkItems[0]).Proof(r.Current); got.Proven() || got.Freshness != progress.NotChecked {
		t.Errorf("proof = %+v, want not proven", got)
	}
}

func TestAChangeHashOfAnotherMethodIsNotSearched(t *testing.T) {
	adapter := &treechecktest.Adapter{}
	v := gitVerdict()
	v.ChangeHashMethod = jj

	r := check(t, checker(map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: adapter}), model(v, worktreeDir))

	if r.State != treecheck.NotChecked || !strings.Contains(r.Reason, `the worktree no longer exists and no tree-check adapter serves hashes made by "jj"`) || len(adapter.Searched) != 0 {
		t.Errorf("result = %+v", r)
	}
}

func TestAFailingAdapterGivesTheReason(t *testing.T) {
	broken := errors.New("git is not installed")
	m := model(gitVerdict(), worktreeDir)
	for _, tt := range []struct {
		adapter *treechecktest.Adapter
		reason  string
	}{
		{&treechecktest.Adapter{WorktreeErr: broken}, "the worktree could not be checked: git is not installed"},
		{&treechecktest.Adapter{DeliveredErr: broken}, "the worktree no longer exists and the main line could not be searched: git is not installed"},
		{&treechecktest.Adapter{Worktrees: map[string]treecheck.Found{worktreeDir: {Presence: "lost"}}}, `the adapter for "git" found the worktree in the unknown presence "lost"`},
	} {
		r := check(t, checker(map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: tt.adapter}), m)
		if r.State != treecheck.NotChecked || r.Reason != tt.reason || r.Current != (progress.Current{}) {
			t.Errorf("result = %+v, want the reason %q", r, tt.reason)
		}
	}
}

func TestABundleCheckCoversEveryCurrentWorkItem(t *testing.T) {
	m := model(gitVerdict(), worktreeDir)
	m.WorkItems = append(m.WorkItems,
		workflow.WorkItem{Meta: workflow.Meta{ID: "work/old-flow-a1b2", Header: workflow.Header{Status: workflow.Deprecated}}, Kind: workflow.Item},
		workflow.WorkItem{Meta: workflow.Meta{ID: "work/refunds-p9q8"}, Kind: workflow.WorkPackage},
		workflow.WorkItem{Meta: workflow.Meta{ID: "work/refund-api-x7y6"}, Kind: workflow.Item},
	)
	adapter := &treechecktest.Adapter{Worktrees: map[string]treecheck.Found{worktreeDir: {Presence: treecheck.Present, Hash: tree}}}

	results := checker(map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: adapter}).Bundle(context.Background(), m, bundle)

	if len(results) != 2 || results[work].State != treecheck.Hashed || results["work/refund-api-x7y6"].State != treecheck.NotCheckable {
		t.Errorf("results = %+v", results)
	}
	if _, found := checker(nil).Item(context.Background(), m, bundle, "work/refunds-p9q8"); found {
		t.Error("a work package was checked as a work item")
	}
}
