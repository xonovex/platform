package treechecktest

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

func TestTheAdapterAnswersFromItsMapsAndRecordsTheCalls(t *testing.T) {
	present := treecheck.Found{Presence: treecheck.Present, Hash: "a1", Path: "/w"}
	a := &Adapter{Worktrees: map[string]treecheck.Found{"../w": present}, Revisions: map[string]string{"c1": "r1"}}
	ctx := context.Background()

	if found, err := a.Worktree(ctx, treecheck.Worktree{Bundle: "/b", Path: "../w", Branch: "f"}); err != nil || found != present {
		t.Errorf("held worktree = %+v, %v", found, err)
	}
	if found, err := a.Worktree(ctx, treecheck.Worktree{Bundle: "/b", Path: "../gone"}); err != nil || found.Presence != treecheck.Gone || found.Path != "../gone" {
		t.Errorf("missing worktree = %+v, %v", found, err)
	}
	if revision, err := a.Delivered(ctx, "/b", "c1"); err != nil || revision != "r1" {
		t.Errorf("held change = %q, %v", revision, err)
	}
	if revision, err := a.Delivered(ctx, "/b", "c2"); err != nil || revision != "" {
		t.Errorf("missing change = %q, %v", revision, err)
	}
	if !reflect.DeepEqual(a.Asked, []treecheck.Worktree{{Bundle: "/b", Path: "../w", Branch: "f"}, {Bundle: "/b", Path: "../gone"}}) {
		t.Errorf("asked = %+v", a.Asked)
	}
	if !reflect.DeepEqual(a.Searched, []Search{{Bundle: "/b", Change: "c1"}, {Bundle: "/b", Change: "c2"}}) {
		t.Errorf("searched = %+v", a.Searched)
	}
}

func TestTheAdapterFailsWithItsErrors(t *testing.T) {
	broken := errors.New("broken")
	a := &Adapter{WorktreeErr: broken, DeliveredErr: broken}
	if _, err := a.Worktree(context.Background(), treecheck.Worktree{}); !errors.Is(err, broken) {
		t.Errorf("worktree error = %v", err)
	}
	if _, err := a.Delivered(context.Background(), "", ""); !errors.Is(err, broken) {
		t.Errorf("delivered error = %v", err)
	}
}

func TestTheClockReadsItsInstant(t *testing.T) {
	at := time.Date(2026, time.November, 26, 9, 0, 0, 0, time.UTC)
	if got := (Clock{At: at}).Now(); !got.Equal(at) {
		t.Errorf("now = %v", got)
	}
}
