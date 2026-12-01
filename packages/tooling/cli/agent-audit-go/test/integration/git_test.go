//go:build integration

package integration

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.test", "-c", "commit.gpgsign=false"}, args...)...)
	command.Dir = dir
	command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestBinaryComparesWithABaseRef(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init", "--quiet", "--initial-branch=main")
	write(t, root, "skill/references/a.md", "# A\n")
	write(t, root, "skill/sources.json", catalog("2099-01-01", ""))
	git(t, root, "add", ".")
	git(t, root, "commit", "--quiet", "-m", "base")

	// Nothing changed since the base.
	if same := run(t, root, "sources", "skill", "--base", "HEAD"); same.code != 0 {
		t.Fatalf("unchanged: %+v", same)
	}

	// A fed file changes without a new review of the source.
	write(t, root, "skill/references/a.md", "# A changed\n")
	edited := run(t, root, "sources", "skill", "--base", "HEAD")
	if edited.code != 1 || !strings.Contains(edited.stdout, "audit.git-file-changed") {
		t.Fatalf("fed file: %+v", edited)
	}

	// A pin changes without a new review.
	write(t, root, "skill/references/a.md", "# A\n")
	write(t, root, "skill/sources.json", catalog("2099-01-01", `,"version":"2.0.0"`))
	pinned := run(t, root, "sources", "skill", "--base", "HEAD")
	if pinned.code != 1 || !strings.Contains(pinned.stdout, "audit.metadata-changed") {
		t.Fatalf("pin: %+v", pinned)
	}

	// A new review date explains the change.
	write(t, root, "skill/sources.json", catalog("2099-02-01", `,"version":"2.0.0"`))
	if reviewed := run(t, root, "sources", "skill", "--base", "HEAD"); reviewed.code != 0 {
		t.Fatalf("reviewed: %+v", reviewed)
	}

	// A ref the repository does not have is a fault.
	if unknown := run(t, root, "sources", "skill", "--base", "no-such-ref"); unknown.code != 2 {
		t.Fatalf("unknown ref: %+v", unknown)
	}
}

func TestBinaryDetectsChangesToAFeedWithAUnicodeName(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init", "--quiet", "--initial-branch=main")
	const feed = "references/référence.md"
	write(t, root, "skill/"+feed, "# Original\n")
	write(t, root, "skill/sources.json", strings.Replace(catalog("2099-01-01", ""), "references/a.md", feed, 1))
	git(t, root, "add", ".")
	git(t, root, "commit", "--quiet", "-m", "base")

	write(t, root, "skill/"+feed, "# Changed\n")
	result := run(t, root, "sources", "skill", "--base", "HEAD")
	if result.code != 1 || !strings.Contains(result.stdout, "audit.git-file-changed") || !strings.Contains(result.stdout, feed) {
		t.Fatalf("changed feed: %+v", result)
	}
}

func TestBinaryReportsAMalformedBaseCatalog(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init", "--quiet", "--initial-branch=main")
	write(t, root, "skill/references/a.md", "# A\n")
	write(t, root, "skill/sources.json", `{"version":1,"sources":[`)
	git(t, root, "add", ".")
	git(t, root, "commit", "--quiet", "-m", "malformed base")

	write(t, root, "skill/sources.json", catalog("2099-01-01", ""))
	result := run(t, root, "sources", "skill", "--base", "HEAD")
	if result.code != 1 || !strings.Contains(result.stdout, "sources.schema") ||
		!strings.Contains(result.stdout, "skill/sources.json") || !strings.Contains(result.stdout, `base ref "HEAD"`) {
		t.Fatalf("malformed base: %+v", result)
	}
}

func TestBinaryAuditsAGitCheckoutSource(t *testing.T) {
	root := t.TempDir()
	upstream := root + "/upstream"
	const watched = "src/référence.go"
	git(t, root, "init", "--quiet", "--initial-branch=main", "upstream")
	git(t, upstream, "config", "core.quotePath", "true")
	write(t, root, "upstream/"+watched, "package cli\n")
	git(t, upstream, "add", ".")
	git(t, upstream, "commit", "--quiet", "-m", "one")
	write(t, root, "upstream/"+watched, "package cli // v2\n")
	git(t, upstream, "commit", "--quiet", "-am", "two")

	out, err := exec.Command("git", "-C", upstream, "rev-parse", "--short=12", "HEAD~1").Output()
	if err != nil {
		t.Fatal(err)
	}
	pin := strings.TrimSpace(string(out))

	write(t, root, "skill/references/cli.md", "# CLI\n")
	write(t, root, "skill/sources.json", `{"version":1,"sources":[{"id":"up","kind":"git","title":"Upstream","checkout":"../upstream","commit":"`+pin+`","watch":[{"path":"src","feeds":["references/cli.md"]}],"reviewedAt":"2099-01-01","feeds":["references/cli.md"]}]}`)
	checkDrift := func(t *testing.T) {
		t.Helper()
		got := run(t, root, "sources", "skill", "--json")
		if got.code != 1 || !strings.Contains(got.stdout, "audit.git-file-changed") ||
			!strings.Contains(got.stdout, watched) || !strings.Contains(got.stdout, "review references/cli.md") {
			t.Fatalf("drift: %+v", got)
		}
	}
	t.Run("changed path and its feed", checkDrift)
	t.Run("version tag that points to a blob", func(t *testing.T) {
		git(t, upstream, "tag", "v2.0.0", "HEAD:"+watched)
		checkDrift(t)
	})
	t.Run("failed Git comparison", func(t *testing.T) {
		git(t, upstream, "update-ref", "-d", "refs/heads/main")
		got := run(t, root, "sources", "skill")
		if got.code != 1 || !strings.Contains(got.stdout, "audit.provider-error") ||
			!strings.Contains(got.stdout, "git log exited") {
			t.Fatalf("failed Git comparison: %+v", got)
		}
	})
}
