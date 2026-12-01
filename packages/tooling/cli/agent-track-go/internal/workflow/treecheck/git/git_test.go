package git

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

const (
	bundle     = "/repo/plans/demo"
	scratchDir = "/tmp/agent-track-tree-check-1"
	tree       = "d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4"
	change     = "c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3c3"
	listing    = "worktree /repo\x00HEAD 1111\x00branch refs/heads/main\x00\x00worktree /repo-feature\x00HEAD 2222\x00branch refs/heads/feature\x00\x00worktree /repo-old\x00HEAD 3333\x00detached\x00prunable gitdir file points to non-existent location\x00\x00"
)

var (
	errBroken = errors.New("broken")
	logLine   = oshosttest.PipeLine([]string{"git", "log", "--first-parent", "--diff-merges=first-parent", "-p", "--binary", "--no-color", "--format=commit %H", "refs/remotes/origin/main", "refs/heads/main"}, []string{"git", "patch-id", "--stable"})
)

func line(args ...string) string { return oshosttest.CommandLine("git", args...) }

// host is a repository at /repo with a bundle, a worktree of branch feature
// at /repo-feature and a pruned one at /repo-old, whose content hash git
// prints as tree, and a main line with the change hash change in revision
// 9e8d933d.
func host() *oshosttest.Fake {
	f := oshosttest.New().AddDir(bundle).AddDir("/repo-feature")
	f.Env = map[string]string{"PATH": "/bin", "GIT_DIR": "/elsewhere/.git", "GIT_INDEX_FILE": "/elsewhere/index", "GIT_CONFIG_KEY_0": "x", "GIT_CONFIG_VALUE_0": "y"}
	f.Outcomes[oshosttest.InDir(bundle, line("rev-parse", "--show-toplevel"))] = oshosttest.Outcome{Stdout: "/repo\n"}
	f.Outcomes[oshosttest.InDir("/repo", line("worktree", "list", "--porcelain", "-z"))] = oshosttest.Outcome{Stdout: listing}
	f.Outcomes[oshosttest.InDir("/repo-feature", line("rev-parse", "--path-format=absolute", "--git-path", "objects"))] = oshosttest.Outcome{Stdout: "/repo/.git/objects\n"}
	f.Outcomes[oshosttest.InDir("/repo-feature", line("add", "-A"))] = oshosttest.Outcome{Stderr: "warning: CRLF will be replaced by LF"}
	f.Outcomes[oshosttest.InDir("/repo-feature", line("write-tree"))] = oshosttest.Outcome{Stdout: tree + "\n"}
	f.Outcomes[oshosttest.InDir("/repo", line("symbolic-ref", "--quiet", "refs/remotes/origin/HEAD"))] = oshosttest.Outcome{Stdout: "refs/remotes/origin/main"}
	f.Outcomes[oshosttest.InDir("/repo", line("rev-parse", "--verify", "--quiet", "refs/heads/main"))] = oshosttest.Outcome{Stdout: "1111"}
	f.Outcomes[oshosttest.InDir("/repo", logLine)] = oshosttest.Outcome{Stdout: "aaaa 1111\n" + change + " 9e8d933d\n"}
	return f
}

func worktree(t *testing.T, h Host, path, branch string) (treecheck.Found, error) {
	t.Helper()
	return Adapter{Host: h}.Worktree(context.Background(), treecheck.Worktree{Bundle: bundle, Path: path, Branch: branch})
}

func TestAListedWorktreeIsHashedInIsolation(t *testing.T) {
	f := host()

	found, err := worktree(t, f, "../repo-feature", "feature")

	if err != nil || found != (treecheck.Found{Presence: treecheck.Present, Hash: tree, Path: "/repo-feature"}) {
		t.Fatalf("found = %+v, %v", found, err)
	}
	var add oshosttest.Call
	for _, call := range f.Calls {
		if call.Line() == line("add", "-A") {
			add = call
		}
		if slices.ContainsFunc(call.Env, func(e string) bool {
			return strings.HasPrefix(e, "GIT_DIR=") || e == "GIT_CONFIG_KEY_0=x" || e == "GIT_CONFIG_VALUE_0=y" || e == "GIT_INDEX_FILE=/elsewhere/index"
		}) {
			t.Errorf("%s inherits a variable that points git elsewhere: %v", call.Line(), call.Env)
		}
	}
	for _, want := range []string{
		"PATH=/bin",
		"GIT_INDEX_FILE=" + scratchDir + "/index",
		"GIT_OBJECT_DIRECTORY=" + scratchDir + "/objects",
		"GIT_ALTERNATE_OBJECT_DIRECTORIES=/repo/.git/objects",
		"GIT_CONFIG_COUNT=3",
		"GIT_CONFIG_KEY_0=lfs.storage", "GIT_CONFIG_VALUE_0=" + scratchDir + "/lfs",
		"GIT_CONFIG_KEY_1=core.fsmonitor", "GIT_CONFIG_VALUE_1=false",
		"GIT_CONFIG_KEY_2=core.hooksPath", "GIT_CONFIG_VALUE_2=" + scratchDir + "/hooks",
	} {
		if !slices.Contains(add.Env, want) {
			t.Errorf("git add -A runs without %s: %v", want, add.Env)
		}
	}
	if f.Exists(scratchDir) {
		t.Error("the temporary directory was not removed")
	}
}

func TestAnAbsolutePathThroughALinkIsTheListedWorktree(t *testing.T) {
	f := host().AddLink("/links/feature", "/repo-feature")
	if found, err := worktree(t, f, "/links/feature", "feature"); err != nil || found.Presence != treecheck.Present || found.Path != "/repo-feature" {
		t.Errorf("found = %+v, %v", found, err)
	}
}

func TestAWorktreeThatIsNotListedIsGoneOrElsewhere(t *testing.T) {
	for _, tt := range []struct {
		name, path, branch string
		want               treecheck.Found
	}{
		{"pruned", "../repo-old", "old", treecheck.Found{Presence: treecheck.Gone, Path: "/repo-old"}},
		{"removed", "../repo-removed", "removed", treecheck.Found{Presence: treecheck.Gone, Path: "/repo-removed"}},
		{"moved", "../repo-renamed", "feature", treecheck.Found{Presence: treecheck.Moved, Path: "/repo-feature", Reason: "the repository lists the worktree of branch feature at /repo-feature, not at /repo-renamed"}},
		{"plain", "../plans", "", treecheck.Found{Presence: treecheck.Moved, Path: "/plans", Reason: "/plans is not a worktree that the repository lists"}},
	} {
		f := host().AddDir("/plans")
		found, err := worktree(t, f, tt.path, tt.branch)
		if err != nil || found != tt.want {
			t.Errorf("%s: found = %+v, %v; want %+v", tt.name, found, err, tt.want)
		}
		if slices.ContainsFunc(f.Calls, func(c oshosttest.Call) bool { return c.Line() == line("add", "-A") }) {
			t.Errorf("%s: a worktree that is not listed was hashed", tt.name)
		}
	}
}

func TestTheListingPreservesPathBytesAndIgnoresAttributesBeforeTheFirstWorktree(t *testing.T) {
	got := worktrees("locked\x00worktree /a\nfeature \x00branch refs/heads/a\x00locked reason\x00\x00worktree /b\x00bare\x00\x00")
	if len(got) != 2 || got[0] != (listed{path: "/a\nfeature ", branch: "refs/heads/a"}) || got[1] != (listed{path: "/b"}) {
		t.Errorf("worktrees = %+v", got)
	}
}

// failing makes one operation of the fake host fail.
type failing struct {
	*oshosttest.Fake
	op string
}

func (h failing) MkdirTemp(pattern string) (string, error) {
	if h.op == "mkdirtemp" {
		return "", errBroken
	}
	return h.Fake.MkdirTemp(pattern)
}

func (h failing) MkdirAll(path string, perm fs.FileMode) error {
	if h.op == "mkdirall" {
		return errBroken
	}
	return h.Fake.MkdirAll(path, perm)
}

func (h failing) RemoveAll(path string) error {
	if h.op == "removeall" {
		return errBroken
	}
	return h.Fake.RemoveAll(path)
}

func (h failing) Stat(path string) (fs.FileInfo, error) {
	if h.op == "stat" {
		return nil, errBroken
	}
	return h.Fake.Stat(path)
}

func TestAFailureOfTheHostOrOfGitIsAnError(t *testing.T) {
	exit := func(args ...string) func(*oshosttest.Fake) {
		return func(f *oshosttest.Fake) {
			for key := range f.Outcomes {
				if strings.HasSuffix(key, ": "+line(args...)) {
					f.Outcomes[key] = oshosttest.Outcome{ExitCode: 128, Stderr: "fatal: not a git repository"}
				}
			}
		}
	}
	for _, tt := range []struct {
		name   string
		op     string
		path   string
		breaks func(*oshosttest.Fake)
		want   string
	}{
		{"toplevel", "", "../repo-feature", exit("rev-parse", "--show-toplevel"), "git rev-parse --show-toplevel exited 128: fatal: not a git repository"},
		{"listing", "", "../repo-feature", exit("worktree", "list", "--porcelain", "-z"), "git worktree list --porcelain -z exited 128"},
		{"objects", "", "../repo-feature", exit("rev-parse", "--path-format=absolute", "--git-path", "objects"), "git rev-parse --path-format=absolute --git-path objects exited 128"},
		{"add", "", "../repo-feature", exit("add", "-A"), "git add -A exited 128"},
		{"write-tree", "", "../repo-feature", exit("write-tree"), "git write-tree exited 128"},
		{"start", "", "../repo-feature", func(f *oshosttest.Fake) {
			f.Outcomes[oshosttest.InDir("/repo-feature", line("write-tree"))] = oshosttest.Outcome{Err: errBroken}
		}, "git write-tree: broken"},
		{"mkdirtemp", "mkdirtemp", "../repo-feature", nil, "broken"},
		{"mkdirall", "mkdirall", "../repo-feature", nil, "broken"},
		{"removeall", "removeall", "../repo-feature", nil, "broken"},
		{"stat", "stat", "../repo-removed", nil, "broken"},
	} {
		f := host()
		if tt.breaks != nil {
			tt.breaks(f)
		}
		found, err := worktree(t, failing{Fake: f, op: tt.op}, tt.path, "")
		if err == nil || !strings.Contains(err.Error(), tt.want) || found != (treecheck.Found{}) {
			t.Errorf("%s: found = %+v, error %v; want %q", tt.name, found, err, tt.want)
		}
	}
}

func delivered(f *oshosttest.Fake, hash string) (string, error) {
	return Adapter{Host: f}.Delivered(context.Background(), bundle, hash)
}

func TestTheMainLineIsSearchedForTheChangeHash(t *testing.T) {
	f := host()
	if revision, err := delivered(f, change); err != nil || revision != "9e8d933d" {
		t.Errorf("revision = %q, %v", revision, err)
	}
	if revision, err := delivered(f, "ffff"); err != nil || revision != "" {
		t.Errorf("missing change = %q, %v", revision, err)
	}
}

func TestWithoutALocalBranchOnlyTheRemoteIsSearched(t *testing.T) {
	f := host()
	f.Outcomes[oshosttest.InDir("/repo", line("rev-parse", "--verify", "--quiet", "refs/heads/main"))] = oshosttest.Outcome{ExitCode: 1}
	remoteOnly := oshosttest.PipeLine([]string{"git", "log", "--first-parent", "--diff-merges=first-parent", "-p", "--binary", "--no-color", "--format=commit %H", "refs/remotes/origin/main"}, []string{"git", "patch-id", "--stable"})
	f.Outcomes[oshosttest.InDir("/repo", remoteOnly)] = oshosttest.Outcome{Stdout: change + " 5555"}
	if revision, err := delivered(f, change); err != nil || revision != "5555" {
		t.Errorf("revision = %q, %v", revision, err)
	}
}

func TestASearchThatCannotRunIsAnError(t *testing.T) {
	for _, tt := range []struct {
		name    string
		key     string
		outcome oshosttest.Outcome
		want    string
	}{
		{"toplevel", oshosttest.InDir(bundle, line("rev-parse", "--show-toplevel")), oshosttest.Outcome{ExitCode: 128}, "git rev-parse --show-toplevel exited 128"},
		{"no main line", oshosttest.InDir("/repo", line("symbolic-ref", "--quiet", "refs/remotes/origin/HEAD")), oshosttest.Outcome{ExitCode: 1}, "the repository has no default branch of the remote origin, so its main line is unknown"},
		{"log", oshosttest.InDir("/repo", logLine), oshosttest.Outcome{ExitCode: 128, Stderr: "fatal: bad revision"}, "git log | git patch-id exited 128: fatal: bad revision"},
		{"start", oshosttest.InDir("/repo", logLine), oshosttest.Outcome{Err: errBroken}, "git log | git patch-id: broken"},
	} {
		f := host()
		f.Outcomes[tt.key] = tt.outcome
		if revision, err := delivered(f, change); err == nil || !strings.Contains(err.Error(), tt.want) || revision != "" {
			t.Errorf("%s: revision = %q, error %v; want %q", tt.name, revision, err, tt.want)
		}
	}
}
