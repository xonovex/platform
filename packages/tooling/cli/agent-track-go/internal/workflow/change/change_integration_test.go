//go:build integration

package change

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/osnotify"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/polling"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/watching"
)

// bound is the longest time a change may take to be reported.
const bound = 2 * time.Second

// family writes a family of twenty bundles, each with the directories and
// files the workflow skills write, into a new temporary directory.
func family(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "roadmap.md"), "# Roadmap\n")
	for i := 1; i <= 20; i++ {
		bundle := filepath.Join(root, fmt.Sprintf("change-%02d", i))
		for _, name := range []string{
			"plan.md", "index.md", "log.md",
			"decisions/index.md", "decisions/choice-a2b3.md",
			"work/index.md", "work/item-k3ne.md", "work/item-q7wd.md",
			"log/index.md", "log/2026-11-26-writing-plan-a2b3.md",
		} {
			write(t, filepath.Join(bundle, name), "# "+name+"\n")
		}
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

// detectOnTheHost runs the detector that ForPlatform selects for platform
// from the adapters over the host, on root until the test ends. It returns the
// times of its calls and the log, once the detector has begun.
func detectOnTheHost(t *testing.T, platform, root string) (<-chan time.Time, *bytes.Buffer) {
	t.Helper()
	host := oshost.New(os.Stdin, os.Stdout, os.Stderr)
	var out bytes.Buffer
	log := logging.New(&out, &out, false, false)
	detector := ForPlatform(platform,
		watching.Detector{Dirs: host, Open: osnotify.Open, After: time.After},
		polling.Detector{Files: host, After: time.After},
		log)
	ctx, cancel := context.WithCancel(context.Background())
	calls, done := make(chan time.Time, 64), make(chan error, 1)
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
		t.Fatal("detection did not begin")
	}
	return calls, &out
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

// changesInAFamilyAreReported writes a file in a new subdirectory of the last
// bundle of a family and replaces a file of the first one by a rename, and
// checks that each is reported within the bound.
func changesInAFamilyAreReported(t *testing.T, root string, calls <-chan time.Time) {
	t.Helper()
	written := time.Now()
	write(t, filepath.Join(root, "change-20", "critiques", "plan-review.md"), "# Review\n")
	reportedAfter(t, calls, written)
	staged := filepath.Join(t.TempDir(), "plan.md")
	write(t, staged, "# Replaced\n")
	renamed := time.Now()
	if err := os.Rename(staged, filepath.Join(root, "change-01", "plan.md")); err != nil {
		t.Fatal(err)
	}
	reportedAfter(t, calls, renamed)
}

func TestAChangeInAFamilyOfTwentyBundlesIsReportedWithinTwoSeconds(t *testing.T) {
	root := family(t)
	calls, log := detectOnTheHost(t, runtime.GOOS, root)
	changesInAFamilyAreReported(t, root, calls)
	if log.Len() != 0 {
		t.Errorf("watching fell back without a limit: %s", log)
	}
}

// TestPollingAsOnWindowsFollowsAFamilyOfTwentyBundles selects the detector of
// Windows, polling alone, on the disk of this platform.
func TestPollingAsOnWindowsFollowsAFamilyOfTwentyBundles(t *testing.T) {
	root := family(t)
	calls, _ := detectOnTheHost(t, "windows", root)
	changesInAFamilyAreReported(t, root, calls)
}
