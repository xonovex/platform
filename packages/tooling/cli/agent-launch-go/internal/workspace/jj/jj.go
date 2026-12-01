// Package jj is the workspace=jj leaf: Jujutsu workspaces layered on a git repo.
package jj

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"
	wsshared "github.com/xonovex/platform/packages/tooling/cli/agent-launch-go/internal/workspace/shared"
)

// Workspace is the jj VCS variant: it creates or reuses a jj workspace.
type Workspace struct {
	host wsshared.Host
	log  logging.Logger
}

// New creates the jj workspace variant over host, writing through log.
func New(host wsshared.Host, log logging.Logger) *Workspace {
	return &Workspace{host: host, log: log}
}

// Available reports whether the jj binary is on PATH.
func (w Workspace) Available() bool {
	_, err := w.host.LookPath("jj")
	return err == nil
}

// Setup creates or reuses a jj workspace at config.Dir, branching from the source
// revision (defaulting to the repo's current git branch).
func (w Workspace) Setup(config wsshared.Config, repoDir string, verbose bool) (string, error) {
	resolvedDir := config.Dir
	if !filepath.IsAbs(config.Dir) {
		resolvedDir = filepath.Join(repoDir, config.Dir)
	}

	info, err := w.host.Stat(resolvedDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("inspect workspace destination %q: %w", resolvedDir, err)
	}
	if !w.Available() {
		return "", fmt.Errorf("jj is not installed or not on PATH; install from https://jj-vcs.dev/")
	}
	if err == nil {
		if !info.IsDir() {
			return "", fmt.Errorf("workspace destination %q is not a directory", resolvedDir)
		}
		if err := checkWorkspace(w.host, repoDir, resolvedDir); err != nil {
			return "", fmt.Errorf("cannot reuse jj workspace %q: %w", resolvedDir, err)
		}
		if verbose {
			w.log.Info(fmt.Sprintf("Reusing existing jj workspace at %s", config.Dir))
		}
		return resolvedDir, nil
	}

	sourceBranch := config.SourceBranch
	if sourceBranch == "" {
		sourceBranch = wsshared.GetCurrentBranchSync(w.host, repoDir)
		if sourceBranch == "" {
			return "", fmt.Errorf("failed to determine source revision")
		}
	}

	if verbose {
		w.log.Info(fmt.Sprintf("Creating jj workspace at %s from %s", config.Dir, sourceBranch))
	}

	if err := w.host.Stream("jj", []string{"workspace", "add", resolvedDir, "--revision", sourceBranch}, repoDir); err != nil {
		return "", fmt.Errorf("jj workspace add failed: %w", err)
	}

	if verbose {
		w.log.Success("jj workspace created successfully")
	}
	return resolvedDir, nil
}

func checkWorkspace(host wsshared.Host, source, target string) error {
	targetRepo, err := workspaceRepo(host, target)
	if err != nil {
		return err
	}
	root, err := host.Capture("jj", []string{"--ignore-working-copy", "root"}, source)
	if err != nil {
		return fmt.Errorf("find source jj workspace: %w", err)
	}
	sourceRepo, err := workspaceRepo(host, root)
	if err != nil {
		return fmt.Errorf("find source jj repository: %w", err)
	}
	if sourceRepo != targetRepo {
		return fmt.Errorf("destination belongs to a different jj repository")
	}
	// A forgotten workspace still has a repository pointer on disk, but its
	// working-copy revision no longer resolves.
	if _, err := host.Capture("jj", []string{"--ignore-working-copy", "log", "--no-graph", "-r", "@", "-T", `""`}, target); err != nil {
		return fmt.Errorf("resolve destination working copy: %w", err)
	}
	return nil
}

// Secondary workspaces store a path to the shared repository in .jj/repo.
func workspaceRepo(host wsshared.Host, root string) (string, error) {
	metadata := filepath.Join(root, ".jj")
	repo := filepath.Join(metadata, "repo")
	info, err := host.Stat(repo)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("invalid jj repository pointer %q", repo)
		}
		data, err := host.ReadFile(repo)
		if err != nil {
			return "", err
		}
		repo = string(data)
		if !filepath.IsAbs(repo) {
			repo = filepath.Join(metadata, repo)
		}
	}
	return host.EvalSymlinks(repo)
}
