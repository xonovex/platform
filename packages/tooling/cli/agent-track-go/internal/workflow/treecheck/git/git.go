// Package git is the tree-check adapter for hashes made by git. It takes the
// content hash and the change hash as the workflow operations of the using-git
// skill define them, so its values equal the validator's, and it writes
// nothing to the repository: the content hash runs with a temporary index, a
// temporary object directory that reads the repository's objects as an
// alternate, the LFS store in the same temporary directory, fsmonitor off and
// no hooks, and only in a worktree that its repository lists.
package git

import (
	"context"
	"errors"
	"fmt"
	iofs "io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
)

// Host is the machine the adapter runs git on.
type Host interface {
	// Pipe runs commands as one pipeline in dir with the environment env and
	// returns the trimmed standard output of the last, the standard error and
	// the exit code of the last command that failed.
	Pipe(ctx context.Context, dir string, env []string, commands ...[]string) (stdout, stderr string, code int, err error)
	Environ() []string
	MkdirTemp(pattern string) (string, error)
	MkdirAll(path string, perm iofs.FileMode) error
	RemoveAll(path string) error
	Stat(path string) (iofs.FileInfo, error)
	EvalSymlinks(path string) (string, error)
}

// Adapter is the tree-check adapter for the method git.
type Adapter struct{ Host Host }

// localVariables are the variables that `git rev-parse --local-env-vars`
// prints: they point git at another repository, index, object store or
// configuration, so a check drops every one it inherits and sets its own.
var localVariables = map[string]bool{
	"GIT_ALTERNATE_OBJECT_DIRECTORIES": true,
	"GIT_CONFIG":                       true,
	"GIT_CONFIG_PARAMETERS":            true,
	"GIT_CONFIG_COUNT":                 true,
	"GIT_OBJECT_DIRECTORY":             true,
	"GIT_DIR":                          true,
	"GIT_WORK_TREE":                    true,
	"GIT_IMPLICIT_WORK_TREE":           true,
	"GIT_GRAFT_FILE":                   true,
	"GIT_INDEX_FILE":                   true,
	"GIT_NO_REPLACE_OBJECTS":           true,
	"GIT_REPLACE_REF_BASE":             true,
	"GIT_PREFIX":                       true,
	"GIT_SHALLOW_FILE":                 true,
	"GIT_COMMON_DIR":                   true,
}

// Worktree implements treecheck.Adapter.
func (a Adapter) Worktree(ctx context.Context, w treecheck.Worktree) (treecheck.Found, error) {
	env := a.environment()
	root, err := a.git(ctx, w.Bundle, env, "rev-parse", "--show-toplevel")
	if err != nil {
		return treecheck.Found{}, err
	}
	path := w.Path
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	path = a.real(path)
	listing, err := a.git(ctx, root, env, "worktree", "list", "--porcelain")
	if err != nil {
		return treecheck.Found{}, err
	}
	listed := worktrees(listing)
	for _, t := range listed {
		if a.real(t.path) != path {
			continue
		}
		if t.prunable {
			return treecheck.Found{Presence: treecheck.Gone, Path: path}, nil
		}
		hash, err := a.contentHash(ctx, path, env)
		if err != nil {
			return treecheck.Found{}, err
		}
		return treecheck.Found{Presence: treecheck.Present, Hash: hash, Path: path}, nil
	}
	for _, t := range listed {
		if w.Branch != "" && t.branch == "refs/heads/"+w.Branch && !t.prunable {
			return treecheck.Found{Presence: treecheck.Moved, Path: t.path, Reason: "the repository lists the worktree of branch " + w.Branch + " at " + t.path + ", not at " + path}, nil
		}
	}
	_, err = a.Host.Stat(path)
	switch {
	case err == nil:
		return treecheck.Found{Presence: treecheck.Moved, Path: path, Reason: path + " is not a worktree that the repository lists"}, nil
	case errors.Is(err, iofs.ErrNotExist):
		return treecheck.Found{Presence: treecheck.Gone, Path: path}, nil
	}
	return treecheck.Found{}, err
}

// contentHash runs the content hash operation in the worktree with every
// write redirected into a temporary directory that it removes afterwards.
func (a Adapter) contentHash(ctx context.Context, worktree string, env []string) (hash string, err error) {
	objects, err := a.git(ctx, worktree, env, "rev-parse", "--path-format=absolute", "--git-path", "objects")
	if err != nil {
		return "", err
	}
	scratch, err := a.Host.MkdirTemp("agent-track-tree-check-")
	if err != nil {
		return "", err
	}
	defer func() {
		if removeErr := a.Host.RemoveAll(scratch); err == nil {
			err = removeErr
		}
	}()
	store := filepath.Join(scratch, "objects")
	if err := a.Host.MkdirAll(store, 0o700); err != nil {
		return "", err
	}
	// The LFS filter reads its store from the configuration that git hands
	// it, which a -c option does not reach, so the store is set through the
	// configuration variables; hooks stay off because a post-index-change hook
	// would run on the temporary index.
	isolated := slices.Concat(env, []string{
		"GIT_INDEX_FILE=" + filepath.Join(scratch, "index"),
		"GIT_OBJECT_DIRECTORY=" + store,
		"GIT_ALTERNATE_OBJECT_DIRECTORIES=" + objects,
		"GIT_CONFIG_COUNT=3",
		"GIT_CONFIG_KEY_0=lfs.storage", "GIT_CONFIG_VALUE_0=" + filepath.Join(scratch, "lfs"),
		"GIT_CONFIG_KEY_1=core.fsmonitor", "GIT_CONFIG_VALUE_1=false",
		"GIT_CONFIG_KEY_2=core.hooksPath", "GIT_CONFIG_VALUE_2=" + filepath.Join(scratch, "hooks"),
	})
	if _, err := a.git(ctx, worktree, isolated, "add", "-A"); err != nil {
		return "", err
	}
	return a.git(ctx, worktree, isolated, "write-tree")
}

// Delivered implements treecheck.Adapter. The main line is the default branch
// of the remote origin, both as the remote has it and as the local branch of
// the same name, which holds work delivered and not yet pushed.
func (a Adapter) Delivered(ctx context.Context, bundle, change string) (string, error) {
	env := a.environment()
	root, err := a.git(ctx, bundle, env, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	remote, err := a.git(ctx, root, env, "symbolic-ref", "--quiet", "refs/remotes/origin/HEAD")
	if err != nil {
		return "", errors.New("the repository has no default branch of the remote origin, so its main line is unknown: " + err.Error())
	}
	tips := []string{remote}
	local := "refs/heads/" + strings.TrimPrefix(remote, "refs/remotes/origin/")
	if _, err := a.git(ctx, root, env, "rev-parse", "--verify", "--quiet", local); err == nil {
		tips = append(tips, local)
	}
	// The log prints the diff of each revision against its first parent the
	// way `git diff --binary <parent> <revision>` does, and patch-id reads one
	// change for each commit header, so one pipeline gives the change hash of
	// every revision on the main line.
	log := append([]string{"git", "log", "--first-parent", "--diff-merges=first-parent", "-p", "--binary", "--no-color", "--format=commit %H"}, tips...)
	out, errOut, code, err := a.Host.Pipe(ctx, root, env, log, []string{"git", "patch-id", "--stable"})
	if err != nil {
		return "", fmt.Errorf("git log | git patch-id: %w", err)
	}
	if code != 0 {
		return "", fmt.Errorf("git log | git patch-id exited %d: %s", code, errOut)
	}
	for line := range strings.SplitSeq(out, "\n") {
		if id, revision, found := strings.Cut(line, " "); found && id == change {
			return revision, nil
		}
	}
	return "", nil
}

// git runs git with args in dir and returns its trimmed standard output.
func (a Adapter) git(ctx context.Context, dir string, env []string, args ...string) (string, error) {
	out, errOut, code, err := a.Host.Pipe(ctx, dir, env, append([]string{"git"}, args...))
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	if code != 0 {
		return "", fmt.Errorf("git %s exited %d: %s", strings.Join(args, " "), code, errOut)
	}
	return out, nil
}

// environment is the environment of this process without the variables that
// point git elsewhere.
func (a Adapter) environment() []string {
	var out []string
	for _, entry := range a.Host.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if localVariables[name] || strings.HasPrefix(name, "GIT_CONFIG_KEY_") || strings.HasPrefix(name, "GIT_CONFIG_VALUE_") {
			continue
		}
		out = append(out, entry)
	}
	return out
}

// real is path with its links resolved, or path cleaned when it does not
// exist, so a recorded path and a listed one compare as the same directory.
func (a Adapter) real(path string) string {
	if resolved, err := a.Host.EvalSymlinks(path); err == nil {
		return filepath.Clean(resolved)
	}
	return filepath.Clean(path)
}

// listed is one worktree of `git worktree list --porcelain`.
type listed struct {
	path     string
	branch   string
	prunable bool
}

// worktrees reads the porcelain listing: blocks separated by an empty line,
// each starting with its worktree line.
func worktrees(listing string) []listed {
	var out []listed
	for line := range strings.SplitSeq(listing, "\n") {
		key, value, _ := strings.Cut(line, " ")
		switch {
		case key == "worktree":
			out = append(out, listed{path: value})
		case len(out) == 0:
		case key == "branch":
			out[len(out)-1].branch = value
		case key == "prunable":
			out[len(out)-1].prunable = true
		}
	}
	return out
}
