//go:build integration
// +build integration

package integration

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func testBinary(t testing.TB) string {
	t.Helper()
	path := os.Getenv("AGENT_TRACK_BINARY")
	if path == "" {
		t.Fatal("AGENT_TRACK_BINARY is required")
	}
	return path
}

// isolatedEnv is the environment of the test process with every directory of
// the user below home, so a run never reads the plugin store of the developer.
// A later value of a variable replaces the inherited one.
func isolatedEnv(home string) []string {
	return append(os.Environ(),
		"HOME="+home,
		"XDG_CONFIG_HOME="+home,
		"XDG_DATA_HOME="+filepath.Join(home, "data"),
		"XDG_STATE_HOME="+filepath.Join(home, "state"),
	)
}

// run runs the binary with every directory of the user below home.
func run(t *testing.T, home string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(testBinary(t), args...)
	cmd.Env = isolatedEnv(home)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func exitCode(err error) int {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	return 0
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

func TestVersion(t *testing.T) {
	output, err := run(t, t.TempDir(), "--version")
	if want := "agent-track version " + os.Getenv("AGENT_TRACK_VERSION"); err != nil || strings.TrimSpace(output) != want {
		t.Errorf("--version = %q, %v; want %q", output, err, want)
	}
}

func TestCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		if output, err := run(t, t.TempDir(), "completion", shell); err != nil || !strings.Contains(output, "agent-track") {
			t.Errorf("completion %s = %v\n%s", shell, err, output)
		}
	}
}
