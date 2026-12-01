//go:build integration

// The cases here drive the real git or jj binary in a temporary repository, so
// they carry the integration build tag and stay out of ci-check. Run them with
// `npx moon run agent-launch-go:go-integration`.
package jj

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost"
	wsshared "github.com/xonovex/platform/packages/tooling/cli/agent-launch-go/internal/workspace/shared"
)

func installFakeJJ(t *testing.T, body string) {
	t.Helper()

	binDir := t.TempDir()
	path := filepath.Join(binDir, "jj")
	script := "#!/bin/sh\n" + body + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake jj: %v", err)
	}
	t.Setenv("PATH", binDir)
}

func TestSetup_ReusesOnlyARegisteredWorkspaceOfTheSourceRepository(t *testing.T) {
	binary, err := exec.LookPath("jj")
	if err != nil {
		t.Skip("jj is not on PATH")
	}
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(name, t.TempDir())
	}
	t.Setenv("JJ_USER", "Workspace test")
	t.Setenv("JJ_EMAIL", "workspace@example.invalid")
	root := t.TempDir()
	repoDir := filepath.Join(root, "repo")
	foreign := filepath.Join(root, "foreign")
	runJJ := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Dir = dir
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("jj %v: %v\n%s", args, err, output)
		}
	}
	runJJ(root, "git", "init", repoDir)
	runJJ(root, "git", "init", foreign)
	plain := filepath.Join(repoDir, "plain")
	if err := os.Mkdir(plain, 0o700); err != nil {
		t.Fatal(err)
	}
	workspace := New(realHost(), testLog)
	target := filepath.Join(root, "checkout")
	config := wsshared.Config{Dir: target, SourceBranch: "root()"}
	if got, err := workspace.Setup(config, repoDir, false); err != nil || got != target {
		t.Fatalf("create workspace = %q, %v, want %q", got, err, target)
	}
	if got, err := workspace.Setup(config, plain, true); err != nil || got != target {
		t.Errorf("reuse workspace = %q, %v, want %q", got, err, target)
	}
	for _, dir := range []string{plain, foreign} {
		if got, err := workspace.Setup(wsshared.Config{Dir: dir}, repoDir, false); err == nil || got != "" {
			t.Errorf("reuse %q = %q, %v, want refusal", dir, got, err)
		}
	}
	runJJ(repoDir, "workspace", "forget", filepath.Base(target))
	if got, err := workspace.Setup(config, repoDir, false); err == nil || got != "" {
		t.Errorf("reuse forgotten workspace = %q, %v, want refusal", got, err)
	}
}

func TestSetup_CreatesWorkspace(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "jj.log")
	t.Setenv("JJ_TEST_LOG", logPath)
	// installFakeJJ leaves only the fake on PATH, and mkdir has no fixed path on
	// every host, so the fake calls the mkdir that PATH held before.
	mkdir, err := exec.LookPath("mkdir")
	if err != nil {
		t.Fatalf("find mkdir: %v", err)
	}
	installFakeJJ(t, `printf '%s\n' "$*" > "$JJ_TEST_LOG"
"`+mkdir+`" -p "$3"`)
	repoDir := t.TempDir()
	target := "workspace"

	result, err := New(realHost(), testLog).Setup(wsshared.Config{SourceBranch: "main", Dir: target}, repoDir, true)
	if err != nil {
		t.Fatalf("Setup() error = %v", err)
	}
	want := filepath.Join(repoDir, target)
	if result != want {
		t.Errorf("Setup() = %q, want %q", result, want)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read fake jj log: %v", err)
	}
	if got := strings.TrimSpace(string(log)); got != "workspace add "+want+" --revision main" {
		t.Errorf("jj arguments = %q", got)
	}
}

func TestSetup_ReportsWorkspaceCommandFailure(t *testing.T) {
	installFakeJJ(t, "exit 7")

	_, err := New(realHost(), testLog).Setup(
		wsshared.Config{SourceBranch: "main", Dir: "workspace"},
		t.TempDir(),
		false,
	)
	if err == nil || !strings.Contains(err.Error(), "jj workspace add failed") {
		t.Fatalf("Setup() error = %v, want command failure", err)
	}
}

func TestSetup_RequiresJJ(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	_, err := New(realHost(), testLog).Setup(
		wsshared.Config{SourceBranch: "main", Dir: "workspace"},
		t.TempDir(),
		false,
	)
	if err == nil || !strings.Contains(err.Error(), "jj is not installed") {
		t.Fatalf("Setup() error = %v, want unavailable-jj error", err)
	}
}

func TestSetup_RequiresSourceRevision(t *testing.T) {
	installFakeJJ(t, "exit 0")

	_, err := New(realHost(), testLog).Setup(wsshared.Config{Dir: "workspace"}, t.TempDir(), false)
	if err == nil || !strings.Contains(err.Error(), "failed to determine source revision") {
		t.Fatalf("Setup() error = %v, want source-revision error", err)
	}
}

func TestAvailable_ResolvesTheRealJJOnPath(t *testing.T) {
	installFakeJJ(t, "exit 0")
	if !New(realHost(), testLog).Available() {
		t.Error("Available() = false, want true")
	}

	t.Setenv("PATH", t.TempDir())
	if New(realHost(), testLog).Available() {
		t.Error("Available() = true without jj, want false")
	}
}

// realHost is the operating-system adapter, so these cases run the real git and
// jj binaries.
func realHost() oshost.System { return oshost.New(os.Stdin, os.Stdout, os.Stderr) }
