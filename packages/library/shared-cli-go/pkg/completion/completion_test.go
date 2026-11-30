package completion

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func run(out io.Writer, args ...string) error {
	root := &cobra.Command{Use: "some-tool", SilenceErrors: true, SilenceUsage: true}
	root.SetOut(out)
	root.SetErr(io.Discard)
	root.AddCommand(New("some-tool"))
	root.SetArgs(append([]string{"completion"}, args...))
	return root.Execute()
}

func TestEachShellGetsAScriptOfTheTool(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		var out bytes.Buffer
		if err := run(&out, shell); err != nil || !strings.Contains(out.String(), "some-tool") {
			t.Errorf("%s: %d bytes, %v", shell, out.Len(), err)
		}
	}
}

func TestOnlyOneKnownShellIsAccepted(t *testing.T) {
	for _, args := range [][]string{{}, {"tcsh"}, {"bash", "zsh"}} {
		if err := run(io.Discard, args...); err == nil {
			t.Errorf("completion %v passed", args)
		}
	}
}

func TestTheHelpNamesTheTool(t *testing.T) {
	if long := New("some-tool").Long; !strings.Contains(long, "source <(some-tool completion bash)") {
		t.Errorf("Long = %q", long)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("output unavailable") }

func TestAWriteErrorIsReported(t *testing.T) {
	if err := run(failingWriter{}, "bash"); err == nil {
		t.Error("the output error was ignored")
	}
}
