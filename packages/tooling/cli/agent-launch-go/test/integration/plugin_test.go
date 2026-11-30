//go:build integration
// +build integration

package integration

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost"
)

// pluginEnvironment runs the binary with a private home and store.
type pluginEnvironment struct {
	t     *testing.T
	home  string
	store string
}

func newPluginEnvironment(t *testing.T) pluginEnvironment {
	t.Helper()
	home := t.TempDir()
	return pluginEnvironment{t: t, home: home, store: filepath.Join(home, "store")}
}

func (e pluginEnvironment) run(args ...string) (string, error) {
	e.t.Helper()
	cmd := exec.Command(testBinary(e.t), args...)
	cmd.Env = isolatedEnv(e.home)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func makePlugin(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "hello")
	writeFile(t, filepath.Join(dir, ".claude-plugin", "plugin.json"), `{"name":"hello","version":"1.0.0"}`, 0o644)
	writeFile(t, filepath.Join(dir, "skills", "greet", "SKILL.md"), "---\nname: greet\ndescription: Use when greeting.\n---\n# Greet\n", 0o644)
	writeFile(t, filepath.Join(dir, "skills", "greet", "run.sh"), "#!/bin/sh\n", 0o755)
	return dir
}

func digestOf(t *testing.T, output string) string {
	t.Helper()
	_, after, found := strings.Cut(output, "--approve-config-digest ")
	if !found {
		t.Fatalf("no digest in %q", output)
	}
	return strings.Fields(after)[0]
}

func TestConcurrentPluginInstallsKeepBothPluginsAndApprovals(t *testing.T) {
	env := newPluginEnvironment(t)
	names := []string{"alpha", "beta"}
	digests := make([]string, len(names))
	sources := make([]string, len(names))
	for i, name := range names {
		sources[i] = filepath.Join(env.home, name)
		writeFile(t, filepath.Join(sources[i], "plugin.json"), `{"name":"`+name+`","version":"1.0.0"}`, 0o644)
		output, err := env.run("plugin", "install", sources[i], "--store", env.store)
		if err == nil {
			t.Fatalf("preview installed %s", name)
		}
		digests[i] = digestOf(t, output)
	}

	if err := os.MkdirAll(env.store, 0o700); err != nil {
		t.Fatal(err)
	}
	guard, err := (oshost.System{}).LockFile(filepath.Join(env.store, ".write.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if guard != nil {
			_ = guard.Close()
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	type install struct {
		command *exec.Cmd
		output  *bytes.Buffer
	}
	installs := make([]install, len(names))
	for i, source := range sources {
		command := exec.CommandContext(ctx, testBinary(t), "plugin", "install", source,
			"--store", env.store, "--approve-config-digest", digests[i])
		command.Env = isolatedEnv(env.home)
		var output bytes.Buffer
		command.Stdout, command.Stderr = &output, &output
		if err := command.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if command.ProcessState == nil {
				cancel()
				_ = command.Wait()
			}
		}()
		installs[i] = install{command: command, output: &output}
	}
	ledger := filepath.Join(env.home, "state", "agentic", "trust.json")
	for {
		data, err := os.ReadFile(ledger)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte(digests[0])) && bytes.Contains(data, []byte(digests[1])) {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("the ledger did not record both approvals: %s", data)
		case <-time.After(10 * time.Millisecond):
		}
	}
	if _, err := os.Stat(filepath.Join(env.store, "lock.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the store changed while its writer lock was held: %v", err)
	}
	if err := guard.Close(); err != nil {
		t.Fatal(err)
	}
	guard = nil
	for _, install := range installs {
		if err := install.command.Wait(); err != nil {
			t.Fatalf("install: %v\n%s", err, install.output)
		}
	}
	output, err := env.run("plugin", "list", "--store", env.store)
	if err != nil {
		t.Fatal(err, output)
	}
	for i, name := range names {
		if !strings.Contains(output, name+" 1.0.0 "+digests[i]) {
			t.Errorf("missing installed plugin %s: %s", name, output)
		}
	}
}

func TestPluginLifecycleOnADisk(t *testing.T) {
	env := newPluginEnvironment(t)
	plugin := makePlugin(t)

	output, err := env.run("plugin", "install", plugin, "--store", env.store)
	if err == nil {
		t.Fatalf("an install without approval passed: %s", output)
	}
	digest := digestOf(t, output)
	if _, err := os.Stat(filepath.Join(env.store, "lock.json")); err == nil {
		t.Error("the preview installed the plugin")
	}

	if output, err := env.run("plugin", "install", plugin, "--store", env.store, "--approve-config-digest", digest); err != nil {
		t.Fatalf("install: %v\n%s", err, output)
	}
	if output, err := env.run("plugin", "list", "--store", env.store); err != nil || !strings.Contains(output, "hello 1.0.0 "+digest) {
		t.Fatalf("list: %v\n%s", err, output)
	}
	info, err := os.Stat(filepath.Join(env.store, "content", strings.TrimPrefix(digest, "sha256:"), "skills", "greet", "run.sh"))
	if err != nil || info.Mode().Perm()&0o111 == 0 {
		t.Errorf("the stored script lost its executable bit: %v", err)
	}

	output, err = env.run("run", "--dry-run", "--agent", "claude", "--plugin", "hello", "--store", env.store, "--work-dir", t.TempDir())
	if err != nil {
		t.Fatalf("dry run: %v\n%s", err, output)
	}
	for _, want := range []string{"Overlay:", "would place", "--add-dir"} {
		if !strings.Contains(output, want) {
			t.Errorf("dry run lacks %q:\n%s", want, output)
		}
	}

	// A stored file that changed on disk stops the run.
	stored := filepath.Join(env.store, "content", strings.TrimPrefix(digest, "sha256:"), "skills", "greet", "SKILL.md")
	writeFile(t, stored, "tampered", 0o644)
	if output, err := env.run("run", "--dry-run", "--plugin", "hello", "--store", env.store); err == nil || !strings.Contains(output, "changed on disk") {
		t.Errorf("a tampered plugin ran: %v\n%s", err, output)
	}

	if output, err := env.run("plugin", "remove", "hello", "--store", env.store); err != nil {
		t.Fatalf("remove: %v\n%s", err, output)
	}
	if _, err := os.Stat(filepath.Join(env.store, "content", strings.TrimPrefix(digest, "sha256:"))); err == nil {
		t.Error("remove left the stored files")
	}
}

func TestPluginFromAGitRepositoryAndAMarketplace(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	env := newPluginEnvironment(t)
	repo := t.TempDir()
	writeFile(t, filepath.Join(repo, ".claude-plugin", "marketplace.json"), `{"name":"main","plugins":[{"name":"hello","source":"./plugins/hello"}]}`, 0o644)
	writeFile(t, filepath.Join(repo, "plugins", "hello", "plugin.json"), `{"name":"hello","version":"1.0.0"}`, 0o644)
	writeFile(t, filepath.Join(repo, "plugins", "hello", "agents", "reviewer.md"), "---\ndescription: Reviews.\n---\nBe strict.\n", 0o644)
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.test", "commit", "-q", "-m", "init"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	url := "file://" + repo + "#main"

	if output, err := env.run("marketplace", "add", url, "--store", env.store); err != nil || !strings.Contains(output, "Registered marketplace main") {
		t.Fatalf("marketplace add: %v\n%s", err, output)
	}
	output, err := env.run("plugin", "install", "hello@main", "--store", env.store)
	if err == nil || !strings.Contains(output, "Revision: ") {
		t.Fatalf("preview: %v\n%s", err, output)
	}
	digest := digestOf(t, output)
	if output, err := env.run("plugin", "install", "hello@main", "--store", env.store, "--approve-config-digest", digest); err != nil {
		t.Fatalf("install: %v\n%s", err, output)
	}
	if output, err := env.run("marketplace", "remove", "main", "--store", env.store); err == nil {
		t.Errorf("a marketplace in use was removed: %s", output)
	}
}

func TestPluginInstallDoesNotTreatPipedInputAsApproval(t *testing.T) {
	env := newPluginEnvironment(t)
	plugin := makePlugin(t)

	cmd := exec.Command(testBinary(t), "plugin", "install", plugin, "--store", env.store)
	cmd.Env = isolatedEnv(env.home)
	cmd.Stdin = strings.NewReader("yes\n")
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("a piped yes installed a plugin: %s", output)
	}
	if strings.Contains(string(output), "Approve this digest?") || !strings.Contains(string(output), "--approve-config-digest ") {
		t.Errorf("output = %q, want the preview and the --approve-config-digest instructions only", output)
	}
	if _, err := os.Stat(filepath.Join(env.store, "lock.json")); err == nil {
		t.Error("a piped yes changed the store")
	}
}
