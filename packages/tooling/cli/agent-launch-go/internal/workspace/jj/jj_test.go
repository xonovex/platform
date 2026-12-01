package jj

import (
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"
	wsshared "github.com/xonovex/platform/packages/tooling/cli/agent-launch-go/internal/workspace/shared"
)

const (
	repoDir = "/src/repo"
	target  = "/src/workspace"
)

// onBranch is a host with jj on PATH whose repository at repoDir is on branch.
func onBranch(branch string) *oshosttest.Fake {
	host := oshosttest.New().AddExecutable("/usr/bin/jj")
	host.Env["PATH"] = "/usr/bin"
	host.Outcomes[oshosttest.InDir(repoDir, "git rev-parse --abbrev-ref HEAD")] = oshosttest.Outcome{Stdout: branch + "\n"}
	return host
}

func addLine(dir, revision string) string {
	return oshosttest.InDir(repoDir, "jj workspace add "+dir+" --revision "+revision)
}

func streamed(host *oshosttest.Fake) []string {
	var lines []string
	for _, call := range host.Calls {
		if call.Kind == "stream" {
			lines = append(lines, oshosttest.InDir(call.Dir, call.Line()))
		}
	}
	return lines
}

func TestSetup_CreatesAWorkspaceFromTheCurrentBranch(t *testing.T) {
	for _, verbose := range []bool{false, true} {
		host := onBranch("main")
		host.Outcomes[addLine(target, "main")] = oshosttest.Outcome{}

		dir, err := New(host, testLog).Setup(wsshared.Config{Dir: target}, repoDir, verbose)

		if err != nil {
			t.Fatalf("Setup() error = %v", err)
		}
		if dir != target {
			t.Errorf("Setup() = %q, want %q", dir, target)
		}
		if got := streamed(host); !slices.Equal(got, []string{addLine(target, "main")}) {
			t.Errorf("Setup() ran %v, want a jj workspace add at revision main", got)
		}
	}
}

func TestSetup_ResolvesARelativeDirectoryAgainstTheRepository(t *testing.T) {
	host := onBranch("main")
	host.Outcomes[addLine(repoDir+"/checkout", "main")] = oshosttest.Outcome{}

	dir, err := New(host, testLog).Setup(wsshared.Config{Dir: "checkout"}, repoDir, false)

	if err != nil {
		t.Fatalf("Setup() error = %v", err)
	}
	if want := repoDir + "/checkout"; dir != want {
		t.Errorf("Setup() = %q, want %q", dir, want)
	}
}

func TestSetup_ReusesAWorkspaceOfTheSourceRepository(t *testing.T) {
	for _, verbose := range []bool{false, true} {
		host := onBranch("main").AddDir(repoDir+"/.jj/repo").
			AddFile(target+"/.jj/repo", "../../repo/.jj/repo", 0o644)
		host.Outcomes[oshosttest.InDir(repoDir, "jj --ignore-working-copy root")] = oshosttest.Outcome{Stdout: repoDir + "\n"}
		host.Outcomes[oshosttest.InDir(target, `jj --ignore-working-copy log --no-graph -r @ -T ""`)] = oshosttest.Outcome{}

		dir, err := New(host, testLog).Setup(wsshared.Config{Dir: target}, repoDir, verbose)

		if err != nil {
			t.Fatalf("Setup() error = %v", err)
		}
		if dir != target {
			t.Errorf("Setup() = %q, want the existing directory %q", dir, target)
		}
		if got := streamed(host); len(got) != 0 {
			t.Errorf("Setup() modified an existing workspace: %v", got)
		}
	}
}

func TestSetup_RejectsAnExistingDestinationItCannotReuse(t *testing.T) {
	rootCommand := oshosttest.InDir(repoDir, "jj --ignore-working-copy root")
	logCommand := oshosttest.InDir(target, `jj --ignore-working-copy log --no-graph -r @ -T ""`)
	tests := []struct {
		name    string
		prepare func(*oshosttest.Fake)
		want    string
	}{
		{"file", func(host *oshosttest.Fake) { host.AddFile(target, "existing", 0o600) }, "is not a directory"},
		{"plain directory", func(host *oshosttest.Fake) { host.AddDir(target) }, "cannot reuse jj workspace"},
		{"different repository", func(host *oshosttest.Fake) { host.AddDir(target + "/.jj/repo") }, "different jj repository"},
		{"special file as pointer", func(host *oshosttest.Fake) {
			host.AddFile(target+"/.jj/repo", "", fs.ModeNamedPipe|0o600)
		}, "invalid jj repository pointer"},
		{"source lookup failed", func(host *oshosttest.Fake) {
			host.AddFile(target+"/.jj/repo", repoDir+"/.jj/repo", 0o644)
			host.Outcomes[rootCommand] = oshosttest.Outcome{Err: errors.New("no jj repository")}
		}, "find source jj workspace"},
		{"source metadata missing", func(host *oshosttest.Fake) {
			host.AddFile(target+"/.jj/repo", repoDir+"/.jj/repo", 0o644)
			host.Outcomes[rootCommand] = oshosttest.Outcome{Stdout: "/missing"}
		}, "find source jj repository"},
		{"forgotten workspace", func(host *oshosttest.Fake) {
			host.AddFile(target+"/.jj/repo", repoDir+"/.jj/repo", 0o644)
			host.Outcomes[logCommand] = oshosttest.Outcome{Err: errors.New("workspace is forgotten")}
		}, "resolve destination working copy"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			host := onBranch("main").AddDir(repoDir + "/.jj/repo")
			host.Outcomes[rootCommand] = oshosttest.Outcome{Stdout: repoDir}
			test.prepare(host)

			dir, err := New(host, testLog).Setup(wsshared.Config{Dir: target}, repoDir, false)
			if err == nil || !strings.Contains(err.Error(), test.want) || dir != "" {
				t.Errorf("Setup() = %q, %v, want %q", dir, err, test.want)
			}
			if got := streamed(host); len(got) != 0 {
				t.Errorf("Setup() modified the destination: %v", got)
			}
		})
	}
}

func TestSetup_ReportsAnUnreadableWorkspacePointer(t *testing.T) {
	pointer := target + "/.jj/repo"
	host := oshosttest.Faulty{
		Fake: onBranch("main").AddFile(pointer, repoDir+"/.jj/repo", 0o644),
		Fail: oshosttest.FailOn("read"),
	}
	if _, err := New(host, testLog).Setup(wsshared.Config{Dir: target}, repoDir, false); !errors.Is(err, oshosttest.ErrInjected) {
		t.Errorf("Setup() error = %v, want the read failure", err)
	}
}

func TestSetup_ReportsAnUninspectableDestination(t *testing.T) {
	host := onBranch("main").AddLink(target, target)
	if _, err := New(host, testLog).Setup(wsshared.Config{Dir: target}, repoDir, false); err == nil || !strings.Contains(err.Error(), "inspect workspace destination") {
		t.Errorf("Setup() error = %v, want the stat failure", err)
	}
}

func TestSetup_PrefersAnExplicitSourceBranch(t *testing.T) {
	host := onBranch("main")
	host.Outcomes[addLine(target, "release")] = oshosttest.Outcome{}

	if _, err := New(host, testLog).Setup(wsshared.Config{Dir: target, SourceBranch: "release"}, repoDir, false); err != nil {
		t.Fatalf("Setup() error = %v", err)
	}
	if got := streamed(host); !slices.Equal(got, []string{addLine(target, "release")}) {
		t.Errorf("Setup() ran %v, want the explicit source branch", got)
	}
}

func TestSetup_RequiresJJOnPath(t *testing.T) {
	host := onBranch("main")
	host.Env["PATH"] = "/opt/bin"

	_, err := New(host, testLog).Setup(wsshared.Config{Dir: target}, repoDir, false)

	if err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("Setup() error = %v, want an unavailable-jj error", err)
	}
}

func TestSetup_RequiresASourceRevision(t *testing.T) {
	// A detached HEAD names no branch, so there is nothing to branch the
	// workspace from.
	host := onBranch("HEAD")

	_, err := New(host, testLog).Setup(wsshared.Config{Dir: target}, repoDir, false)

	if err == nil || !strings.Contains(err.Error(), "source revision") {
		t.Errorf("Setup() error = %v, want a missing-source-revision error", err)
	}
}

func TestSetup_ReportsAFailedWorkspaceAdd(t *testing.T) {
	host := onBranch("main")
	host.Outcomes[addLine(target, "main")] = oshosttest.Outcome{Err: errors.New("exit status 1")}

	_, err := New(host, testLog).Setup(wsshared.Config{Dir: target}, repoDir, false)

	if err == nil || !strings.Contains(err.Error(), "jj workspace add failed") {
		t.Errorf("Setup() error = %v, want a wrapped workspace-add failure", err)
	}
}

func TestAvailable(t *testing.T) {
	if !New(onBranch("main"), testLog).Available() {
		t.Error("Available() must be true when jj resolves on PATH")
	}
	if New(oshosttest.New(), testLog).Available() {
		t.Error("Available() must be false when jj is absent")
	}
}
