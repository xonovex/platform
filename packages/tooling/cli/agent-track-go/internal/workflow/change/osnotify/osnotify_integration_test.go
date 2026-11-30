//go:build integration

package osnotify

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/watching"
)

// bound is the longest time a change may take to be reported.
const bound = 2 * time.Second

// watch runs the watching detector with the notifier of the system on root
// until the test ends, and returns the times of its calls and its result.
func watch(t *testing.T, root string) (<-chan time.Time, <-chan error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	calls, done := make(chan time.Time, 64), make(chan error, 1)
	detector := watching.Detector{Dirs: oshost.New(os.Stdin, os.Stdout, os.Stderr), Open: Open, After: time.After}
	go func() { done <- detector.Detect(ctx, root, func() { calls <- time.Now() }) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Detect = %v", err)
		}
	})
	select {
	case <-calls:
	case err := <-done:
		t.Fatalf("Detect returned %v before it began", err)
	case <-time.After(bound):
		t.Fatal("watching did not begin")
	}
	return calls, done
}

// reportedAfter waits for the first call at or after since and fails when
// none arrives within the bound.
func reportedAfter(t *testing.T, calls <-chan time.Time, since time.Time) {
	t.Helper()
	deadline := time.After(bound)
	for {
		select {
		case at := <-calls:
			if !at.Before(since) {
				t.Logf("reported after %v", at.Sub(since))
				return
			}
		case <-deadline:
			t.Fatalf("no change reported within %v", bound)
		}
	}
}

// bundle writes a small bundle into a new temporary directory.
func bundle(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"plan.md", "work/item.md", "decisions/choice.md"} {
		write(t, filepath.Join(root, name), "# "+name+"\n")
	}
	return root
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAFileWrittenInANewSubdirectoryIsReported(t *testing.T) {
	root := bundle(t)
	calls, _ := watch(t, root)
	created := time.Now()
	if err := os.Mkdir(filepath.Join(root, "critiques"), 0o755); err != nil {
		t.Fatal(err)
	}
	reportedAfter(t, calls, created)
	written := time.Now()
	write(t, filepath.Join(root, "critiques", "plan-review.md"), "# Review\n")
	reportedAfter(t, calls, written)
}

func TestAFileReplacedByARenameIsReported(t *testing.T) {
	root := bundle(t)
	// The new content is written outside the bundle, so only the rename
	// reaches the watched directories.
	staged := filepath.Join(t.TempDir(), "item.md")
	write(t, staged, "# Replaced\n")
	calls, _ := watch(t, root)
	renamed := time.Now()
	if err := os.Rename(staged, filepath.Join(root, "work", "item.md")); err != nil {
		t.Fatal(err)
	}
	reportedAfter(t, calls, renamed)
}

func TestWatchingFailsWhenTheRootGoesAway(t *testing.T) {
	root := bundle(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls, done := make(chan time.Time, 64), make(chan error, 1)
	detector := watching.Detector{Dirs: oshost.New(os.Stdin, os.Stdout, os.Stderr), Open: Open, After: time.After}
	go func() { done <- detector.Detect(ctx, root, func() { calls <- time.Now() }) }()
	<-calls
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Error("Detect returned nil")
		}
		t.Logf("Detect = %v", err)
	case <-time.After(bound):
		t.Fatal("watching went on after its root went away")
	}
}
