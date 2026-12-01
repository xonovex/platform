//go:build integration

// The cases here drive the real git and git-lfs binaries in scratch
// repositories under the temporary directory of each test, so they carry the
// integration build tag and run in `npx moon run agent-track-go:ci-integration`.
package git

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/progress"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck/treechecktest"
)

// scratch isolates git from the configuration of the machine and points the
// temporary directory of the adapter at a directory the test can inspect,
// which it returns.
func scratch(t *testing.T) (root, temp string) {
	t.Helper()
	root = t.TempDir()
	config := filepath.Join(root, "gitconfig")
	write(t, config, "[user]\n\tname = Xonovex Tests\n\temail = tests@xonovex.com\n[init]\n\tdefaultBranch = main\n[commit]\n\tgpgsign = false\n[advice]\n\tdetachedHead = false\n")
	for name := range localVariables {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	temp = filepath.Join(root, "tmp")
	if err := os.Mkdir(temp, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", temp)
	return root, temp
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var errOut strings.Builder
	cmd.Stderr = &errOut
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %s: %v: %s%s", name, strings.Join(args, " "), err, out, errOut.String())
	}
	return strings.TrimSpace(string(out))
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	return run(t, dir, "git", args...)
}

// operations is the reference of the using-git skill that serves the
// version-control operations of the workflow skills for git.
var operations = filepath.Join("..", "..", "..", "..", "..", "..", "..", "runtime", "plugin", "plugin-core", "skills", "using-git", "references", "workflow-operations.md")

// referenceCommand returns the command of an operation of the reference: the
// one line of the one fenced block under the heading of the operation. The
// tests run the command as the reference gives it, so a change to the
// reference changes what they run; a section of another shape fails the test.
func referenceCommand(t *testing.T, operation string) string {
	t.Helper()
	data, err := os.ReadFile(operations)
	if err != nil {
		t.Fatal(err)
	}
	var blocks [][]string
	inSection, inBlock := false, false
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case inBlock && line == "```":
			inBlock = false
		case inBlock:
			blocks[len(blocks)-1] = append(blocks[len(blocks)-1], line)
		case strings.HasPrefix(line, "## "):
			inSection = line == "## "+operation
		case inSection && strings.HasPrefix(line, "```"):
			inBlock = true
			blocks = append(blocks, nil)
		}
	}
	if len(blocks) != 1 || len(blocks[0]) != 1 {
		t.Fatalf("%s: the section %q holds %d fenced blocks %q; want one block of one command", operations, operation, len(blocks), blocks)
	}
	return blocks[0][0]
}

// validatorHash runs the content hash routine of the reference at the
// worktree root, as the validator does.
func validatorHash(t *testing.T, worktree string) string {
	t.Helper()
	return run(t, worktree, "sh", "-c", referenceCommand(t, "content hash"))
}

// validatorChange runs the change hash routine of the reference and returns
// its first field.
func validatorChange(t *testing.T, worktree, base, tip string) string {
	t.Helper()
	command := strings.NewReplacer("<worktree>", `"$0"`, "<base>", `"$1"`, "<tip>", `"$2"`).Replace(referenceCommand(t, "change hash"))
	out := run(t, worktree, "sh", "-c", command, worktree, base, tip)
	id, _, _ := strings.Cut(out, " ")
	return id
}

func adapter() Adapter { return Adapter{Host: oshost.New(os.Stdin, os.Stdout, os.Stderr)} }

// lfsRepository makes a repository at root/repo with a bundle directory, LFS
// and line-ending rules, an ignored file and a committed LFS file, and a
// linked worktree of branch feature at root/repo-feature. It needs git-lfs.
func lfsRepository(t *testing.T, root string) (repo, worktree string) {
	t.Helper()
	if _, err := exec.LookPath("git-lfs"); err != nil {
		t.Fatalf("git-lfs is not installed: %v", err)
	}
	repo, worktree = filepath.Join(root, "repo"), filepath.Join(root, "repo-feature")
	gitIn(t, root, "init", "repo")
	gitIn(t, repo, "lfs", "install", "--local")
	write(t, filepath.Join(repo, ".gitattributes"), "*.bin filter=lfs diff=lfs merge=lfs -text\n*.txt text eol=lf\n")
	write(t, filepath.Join(repo, ".gitignore"), "*.log\n")
	write(t, filepath.Join(repo, "kept.txt"), "kept\n")
	write(t, filepath.Join(repo, "modified.txt"), "before\n")
	write(t, filepath.Join(repo, "deleted.txt"), "deleted\n")
	write(t, filepath.Join(repo, "asset.bin"), "\x00\x01 first asset\n")
	write(t, filepath.Join(repo, "plans", "demo", "plan.md"), "# Plan\n")
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-m", "initial")
	gitIn(t, repo, "worktree", "add", "-b", "feature", worktree)
	return repo, worktree
}

// changeWorktree edits the worktree after its verdict: a modified, an
// untracked, a deleted, an ignored, a changed and a new LFS file, and a file
// with CRLF line endings that the attributes normalize. Every content is new
// to the object and LFS stores.
func changeWorktree(t *testing.T, worktree, mark string) {
	t.Helper()
	write(t, filepath.Join(worktree, "modified.txt"), "after "+mark+"\n")
	write(t, filepath.Join(worktree, "untracked.txt"), "untracked "+mark+"\n")
	if err := os.Remove(filepath.Join(worktree, "deleted.txt")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	write(t, filepath.Join(worktree, "build.log"), "ignored "+mark+"\n")
	write(t, filepath.Join(worktree, "asset.bin"), "\x00\x02 changed asset "+mark+"\n")
	write(t, filepath.Join(worktree, "new.bin"), "\x00\x03 new asset "+mark+"\n")
	write(t, filepath.Join(worktree, "crlf.txt"), "one\r\ntwo "+mark+"\r\n")
}

// files lists every file under dir with its size, and every directory, by
// path relative to dir.
func files(t *testing.T, dir string) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if entry.IsDir() {
			out[rel+"/"] = 0
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		out[rel] = info.Size()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func diff(before, after map[string]int64) []string {
	var out []string
	for _, path := range slices.Sorted(maps.Keys(after)) {
		if size, found := before[path]; !found || size != after[path] {
			out = append(out, path)
		}
	}
	for _, path := range slices.Sorted(maps.Keys(before)) {
		if _, found := after[path]; !found {
			out = append(out, "-"+path)
		}
	}
	return out
}

func present(t *testing.T, repo, path, branch string) treecheck.Found {
	t.Helper()
	found, err := adapter().Worktree(context.Background(), treecheck.Worktree{Bundle: filepath.Join(repo, "plans", "demo"), Path: path, Branch: branch})
	if err != nil {
		t.Fatalf("Worktree() error = %v", err)
	}
	return found
}

// TestTheContentHashEqualsTheValidatorsRoutine is criterion c1: modified,
// untracked, deleted, ignored, LFS and line-ending-normalized files hash to
// the value of the validator's routine, through a path relative to the
// checkout of the bundle and through an absolute one.
func TestTheContentHashEqualsTheValidatorsRoutine(t *testing.T) {
	root, _ := scratch(t)
	repo, worktree := lfsRepository(t, root)
	clean := present(t, repo, "../repo-feature", "feature")
	if clean.Presence != treecheck.Present || clean.Hash != gitIn(t, worktree, "rev-parse", "HEAD^{tree}") {
		t.Fatalf("clean worktree = %+v, want the tree of HEAD", clean)
	}
	changeWorktree(t, worktree, "c1")

	found := present(t, repo, "../repo-feature", "feature")
	absolute := present(t, repo, worktree, "feature")

	want := validatorHash(t, worktree)
	if found.Presence != treecheck.Present || found.Hash != want || absolute.Hash != want {
		t.Errorf("hash = %+v and %+v, want the validator's %s", found, absolute, want)
	}
	if real, _ := filepath.EvalSymlinks(worktree); found.Path != real {
		t.Errorf("path = %q, want %q", found.Path, real)
	}
	if found.Hash == clean.Hash {
		t.Error("the changed worktree hashes like the clean one")
	}
	listing := gitIn(t, worktree, "ls-tree", "-r", "--name-only", found.Hash)
	if want := "asset.bin\ncrlf.txt\nkept.txt\nmodified.txt\nnew.bin\nplans/demo/plan.md\nuntracked.txt"; strings.ReplaceAll(listing, ".gitattributes\n.gitignore\n", "") != want {
		t.Errorf("tree lists %q", listing)
	}
	if blob := gitIn(t, worktree, "cat-file", "-p", found.Hash+":crlf.txt"); strings.Contains(blob, "\r") {
		t.Errorf("crlf.txt was not normalized: %q", blob)
	}
	if pointer := gitIn(t, worktree, "cat-file", "-p", found.Hash+":new.bin"); !strings.HasPrefix(pointer, "version https://git-lfs.github.com/spec/v1") {
		t.Errorf("new.bin is not an LFS pointer: %q", pointer)
	}
}

// TestACheckOfAChangedWorktreeWritesNothingToTheRepository is criterion c2:
// the files and sizes of the git directory, its LFS store included, and of the
// worktree are the same before and after a check of a worktree that changed
// after its verdict, the temporary directory is removed, and the validator's
// own routine does change them, so the listing would see a write.
func TestACheckOfAChangedWorktreeWritesNothingToTheRepository(t *testing.T) {
	root, temp := scratch(t)
	repo, worktree := lfsRepository(t, root)
	changeWorktree(t, worktree, "c2")
	gitDir := filepath.Join(repo, ".git")
	before, worktreeBefore := files(t, gitDir), files(t, worktree)
	if _, found := before["lfs/objects/"]; !found {
		t.Fatalf("the repository has no LFS store: %v", slices.Sorted(maps.Keys(before)))
	}

	found := present(t, repo, "../repo-feature", "feature")

	if found.Presence != treecheck.Present {
		t.Fatalf("found = %+v", found)
	}
	if changed := diff(before, files(t, gitDir)); len(changed) != 0 {
		t.Errorf("the check changed the git directory: %v", changed)
	}
	if changed := diff(worktreeBefore, files(t, worktree)); len(changed) != 0 {
		t.Errorf("the check changed the worktree: %v", changed)
	}
	if left, _ := os.ReadDir(temp); len(left) != 0 {
		t.Errorf("the check left %v in the temporary directory", left)
	}
	if validatorHash(t, worktree) != found.Hash {
		t.Fatal("the validator's hash differs")
	}
	changed := diff(before, files(t, gitDir))
	if !slices.ContainsFunc(changed, func(p string) bool { return strings.HasPrefix(p, "objects/") }) || !slices.ContainsFunc(changed, func(p string) bool { return strings.HasPrefix(p, "lfs/objects/") }) {
		t.Errorf("the validator's routine changed only %v; the listing cannot see the writes it must rule out", changed)
	}
}

// deliveryRepository makes a clone at root/repo of a bare origin, with one
// commit pushed, and a linked worktree of branch feature at root/repo-feature
// whose change to shared.txt and new file are uncommitted. It returns the
// verdict of that change as the validator records it.
func deliveryRepository(t *testing.T, root string) (repo, worktree string, verdict workflow.Verdict) {
	t.Helper()
	origin, repo, worktree := filepath.Join(root, "origin.git"), filepath.Join(root, "repo"), filepath.Join(root, "repo-feature")
	gitIn(t, root, "init", "--bare", origin)
	gitIn(t, root, "clone", origin, repo)
	write(t, filepath.Join(repo, "shared.txt"), "one\ntwo\nthree\n")
	write(t, filepath.Join(repo, "other.txt"), "other\n")
	write(t, filepath.Join(repo, "plans", "demo", "plan.md"), "# Plan\n")
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-m", "initial")
	gitIn(t, repo, "push", "origin", "main")
	gitIn(t, repo, "remote", "set-head", "origin", "main")
	gitIn(t, repo, "worktree", "add", "-b", "feature", worktree)
	write(t, filepath.Join(worktree, "shared.txt"), "one\ntwo changed by the feature\nthree\n")
	write(t, filepath.Join(worktree, "feature.txt"), "feature\n")
	tree := validatorHash(t, worktree)
	verdict = workflow.Verdict{
		Meta: workflow.Meta{ID: "verdicts/feature-a1b2"}, Work: "work/feature-a1b2", Source: workflow.Independent,
		WorktreeHashMethod: workflow.HashGit, WorktreeHash: tree,
		ChangeHashMethod: workflow.HashGit, ChangeHash: validatorChange(t, worktree, "HEAD", tree),
	}
	if len(verdict.ChangeHash) != 40 {
		t.Fatalf("change hash %q", verdict.ChangeHash)
	}
	gitIn(t, worktree, "add", "-A")
	gitIn(t, worktree, "commit", "-m", "feature")
	return repo, worktree, verdict
}

// deliver moves the main line with a commit that changes path, rebases the
// feature onto it, resolving a conflict with resolved when it is not empty,
// fast-forwards main to the feature, optionally pushes, and removes the
// worktree and its branch.
func deliver(t *testing.T, repo, worktree, path, content, resolved string, push bool) string {
	t.Helper()
	write(t, filepath.Join(repo, path), content)
	gitIn(t, repo, "commit", "-am", "main moves")
	gitIn(t, repo, "push", "origin", "main")
	if resolved == "" {
		gitIn(t, worktree, "rebase", "main")
	} else {
		cmd := exec.Command("git", "rebase", "main")
		cmd.Dir = worktree
		if out, err := cmd.CombinedOutput(); err == nil {
			t.Fatalf("the rebase did not conflict: %s", out)
		}
		write(t, filepath.Join(worktree, path), resolved)
		gitIn(t, worktree, "add", path)
		gitIn(t, worktree, "-c", "core.editor=true", "rebase", "--continue")
	}
	gitIn(t, repo, "merge", "--ff-only", "feature")
	if push {
		gitIn(t, repo, "push", "origin", "main")
	}
	gitIn(t, repo, "worktree", "remove", worktree)
	gitIn(t, repo, "branch", "-D", "feature")
	return gitIn(t, repo, "rev-parse", "main")
}

func checkItem(t *testing.T, repo string, verdict workflow.Verdict) treecheck.Result {
	t.Helper()
	m := workflow.Model{
		WorkItems:           []workflow.WorkItem{{Meta: workflow.Meta{ID: verdict.Work}, Kind: workflow.Item}},
		ImplementationNotes: []workflow.ImplementationNotes{{Meta: workflow.Meta{ID: "implementation/feature-a1b2/notes"}, Work: verdict.Work, Worktree: "../repo-feature", Branch: "feature"}},
		Verdicts:            []workflow.Verdict{verdict},
	}
	checker := treecheck.Checker{Adapters: map[workflow.HashMethod]treecheck.Adapter{workflow.HashGit: adapter()}, Clock: treechecktest.Clock{At: time.Now()}}
	r, found := checker.Item(context.Background(), m, filepath.Join(repo, "plans", "demo"), verdict.Work)
	if !found {
		t.Fatal("the item was not found")
	}
	return r
}

// TestARebasedDeliveryIsFoundByItsChangeHash is criterion c4 for a rebase
// without conflicts onto a main line that moved: the worktree is gone, and
// the check shows the commit whose change hash equals the verdict's, on the
// local main line before the push and on the remote's after it.
func TestARebasedDeliveryIsFoundByItsChangeHash(t *testing.T) {
	root, _ := scratch(t)
	repo, worktree, verdict := deliveryRepository(t, root)
	if r := checkItem(t, repo, verdict); r.State != treecheck.Hashed || r.Current.Hash != verdict.WorktreeHash {
		t.Fatalf("before delivery = %+v, want the worktree hashed as committed", r)
	}

	delivered := deliver(t, repo, worktree, "other.txt", "other moved\n", "", false)

	if gitIn(t, repo, "rev-parse", "main^") != gitIn(t, repo, "rev-parse", "origin/main") {
		t.Fatal("the delivered commit does not sit on the main line that moved")
	}
	r := checkItem(t, repo, verdict)
	if r.State != treecheck.Delivered || r.Revision != delivered || r.Current != (progress.Current{Target: progress.Change, Method: workflow.HashGit, Hash: verdict.ChangeHash}) {
		t.Errorf("unpushed delivery = %+v, want the commit %s", r, delivered)
	}
	gitIn(t, repo, "push", "origin", "main")
	gitIn(t, repo, "reset", "--hard", "HEAD^")
	if r := checkItem(t, repo, verdict); r.State != treecheck.Delivered || r.Revision != delivered {
		t.Errorf("pushed delivery = %+v, want the commit %s on origin", r, delivered)
	}
}

// TestAConflictResolvedRebaseIsNotProvable is criterion c4 for a rebase that
// resolved a conflict: the landed change differs, so no commit on the main
// line has the verdict's change hash.
func TestAConflictResolvedRebaseIsNotProvable(t *testing.T) {
	root, _ := scratch(t)
	repo, worktree, verdict := deliveryRepository(t, root)

	deliver(t, repo, worktree, "shared.txt", "one\ntwo changed on main\nthree\n", "one\ntwo changed on main and by the feature\nthree\n", true)

	if r := checkItem(t, repo, verdict); r.State != treecheck.NotProvable || r.Revision != "" {
		t.Errorf("result = %+v, want not provable", r)
	}
}

func TestAMovedWorktreeIsElsewhere(t *testing.T) {
	root, _ := scratch(t)
	repo, worktree, verdict := deliveryRepository(t, root)
	moved := filepath.Join(root, "repo-moved")
	gitIn(t, repo, "worktree", "move", worktree, moved)
	real, _ := filepath.EvalSymlinks(moved)

	r := checkItem(t, repo, verdict)

	if r.State != treecheck.Elsewhere || r.Path != real || !strings.Contains(r.Reason, "branch feature") {
		t.Errorf("result = %+v, want elsewhere at %s", r, real)
	}
	write(t, filepath.Join(worktree, "note.txt"), "a plain directory at the recorded path\n")
	gitIn(t, repo, "worktree", "move", moved, filepath.Join(root, "repo-moved-again"))
	gitIn(t, filepath.Join(root, "repo-moved-again"), "switch", "--detach")
	if r := checkItem(t, repo, verdict); r.State != treecheck.Elsewhere || !strings.Contains(r.Reason, "is not a worktree that the repository lists") {
		t.Errorf("plain directory = %+v", r)
	}
}

func TestAWorktreePathCanContainANewline(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows paths cannot contain a newline")
	}
	root, _ := scratch(t)
	repo, worktree := lfsRepository(t, root)
	moved := filepath.Join(root, "repo\nfeature")
	gitIn(t, repo, "worktree", "move", worktree, moved)
	real, err := filepath.EvalSymlinks(moved)
	if err != nil {
		t.Fatal(err)
	}
	found := present(t, repo, moved, "feature")
	if want := gitIn(t, moved, "rev-parse", "HEAD^{tree}"); found.Presence != treecheck.Present || found.Path != real || found.Hash != want {
		t.Fatalf("worktree = %+v, want present at %q with hash %s", found, real, want)
	}
}

func TestARepositoryWithoutAMainLineIsNotChecked(t *testing.T) {
	root, _ := scratch(t)
	repo, worktree := lfsRepository(t, root)
	gitIn(t, repo, "worktree", "remove", "--force", worktree)

	_, err := adapter().Delivered(context.Background(), filepath.Join(repo, "plans", "demo"), "0000000000000000000000000000000000000000")

	if err == nil || !strings.Contains(err.Error(), "no default branch of the remote origin") {
		t.Errorf("error = %v", err)
	}
}
