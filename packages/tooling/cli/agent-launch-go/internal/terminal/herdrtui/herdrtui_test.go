package herdrtui

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"
	termshared "github.com/xonovex/platform/packages/tooling/cli/agent-launch-go/internal/terminal/shared"
)

var testLog = logging.New(io.Discard, io.Discard, false, false)

const splitReply = `{"id":"1","result":{"type":"pane_info","pane":{"pane_id":"w1-3","tab_id":"t1"}}}`

func insideHost() *oshosttest.Fake {
	host := oshosttest.New()
	host.Env["HERDR_ENV"] = "1"
	host.Outcomes[oshosttest.CommandLine("herdr", "pane", "split", "--current", "--direction", "right", "--cwd", "/work")] = oshosttest.Outcome{Stdout: splitReply}
	return host
}

func calls(host *oshosttest.Fake) []string {
	var lines []string
	for _, call := range host.Calls {
		lines = append(lines, call.Line())
	}
	return lines
}

func TestExecutorIsAvailableWhenHerdrResolves(t *testing.T) {
	host := oshosttest.New()
	if NewExecutor(host, testLog).IsAvailable() {
		t.Error("IsAvailable() = true without herdr")
	}
	host.AddExecutable("/usr/bin/herdr")
	host.Env["PATH"] = "/usr/bin"
	if !NewExecutor(host, testLog).IsAvailable() {
		t.Error("IsAvailable() = false with herdr on the path")
	}
}

func TestExecutorIsInsideOnlyWhenHerdrSaysSo(t *testing.T) {
	host := oshosttest.New()
	for value, want := range map[string]bool{"": false, "0": false, "1": true} {
		host.Env["HERDR_ENV"] = value
		if got := NewExecutor(host, testLog).IsInside(); got != want {
			t.Errorf("IsInside() with HERDR_ENV=%q = %v, want %v", value, got, want)
		}
	}
}

func TestExecuteRefusesOutsideHerdrWithoutTouchingAnySession(t *testing.T) {
	host := oshosttest.New()

	outcome, err := NewExecutor(host, testLog).Execute(&termshared.TerminalConfig{}, []string{"claude"}, nil, "/work")
	if !errors.Is(err, ErrOutside) || outcome != (termshared.Outcome{Code: 1}) {
		t.Errorf("Execute() = (%+v, %v), want the outside refusal", outcome, err)
	}
	if len(host.Calls) != 0 {
		t.Errorf("calls = %v, want none: never fall back to the focused session", calls(host))
	}
}

func TestExecuteSplitsTheCurrentPaneAndRunsTheLaunchScript(t *testing.T) {
	host := insideHost()
	host.Outcomes[oshosttest.CommandLine("herdr", "pane", "run", "w1-3", "sh '/tmp/xonovex-agent-terminal-1.sh'")] = oshosttest.Outcome{}

	outcome, err := NewExecutor(host, testLog).Execute(&termshared.TerminalConfig{}, []string{"claude", "--model", "opus"}, []string{"TOKEN=s3cret"}, "/work")
	if err != nil || outcome != (termshared.Outcome{}) {
		t.Fatalf("Execute() = (%+v, %v)", outcome, err)
	}
	got := calls(host)
	if len(got) != 2 || strings.Contains(strings.Join(got, "\n"), "s3cret") {
		t.Errorf("calls = %v, want a split and a run with no secret on the command line", got)
	}
	if strings.Contains(strings.Join(got, "\n"), "--no-focus") {
		t.Error("an attached run must keep the focus behaviour of herdr")
	}
	content, _ := host.File("/tmp/xonovex-agent-terminal-1.sh")
	if !strings.Contains(content, "export TOKEN='s3cret'") || !strings.Contains(content, "exec 'claude' '--model' 'opus'") {
		t.Errorf("launch script = %q", content)
	}
}

func TestExecuteKeepsTheFocusOfTheUserWhenDetached(t *testing.T) {
	host := oshosttest.New()
	host.Env["HERDR_ENV"] = "1"
	host.Outcomes[oshosttest.CommandLine("herdr", "pane", "split", "--current", "--direction", "right", "--cwd", "/work", "--no-focus")] = oshosttest.Outcome{Stdout: splitReply}
	host.Outcomes[oshosttest.CommandLine("herdr", "pane", "run", "w1-3", "sh '/tmp/xonovex-agent-terminal-1.sh'")] = oshosttest.Outcome{}

	if outcome, err := NewExecutor(host, testLog).Execute(&termshared.TerminalConfig{Detach: true}, []string{"claude"}, nil, "/work"); err != nil || outcome != (termshared.Outcome{}) {
		t.Fatalf("Execute() = (%+v, %v), want a running program", outcome, err)
	}
}

func TestExecuteOmitsTheDirectoryWhenThereIsNone(t *testing.T) {
	host := oshosttest.New()
	host.Env["HERDR_ENV"] = "1"
	host.Outcomes[oshosttest.CommandLine("herdr", "pane", "split", "--current", "--direction", "right")] = oshosttest.Outcome{Stdout: splitReply}
	host.Outcomes[oshosttest.CommandLine("herdr", "pane", "run", "w1-3", "sh '/tmp/xonovex-agent-terminal-1.sh'")] = oshosttest.Outcome{}

	if _, err := NewExecutor(host, testLog).Execute(&termshared.TerminalConfig{}, []string{"claude"}, nil, ""); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
}

func TestExecuteRemovesTheScriptWhenTheSplitFails(t *testing.T) {
	host := insideHost()
	host.Outcomes[oshosttest.CommandLine("herdr", "pane", "split", "--current", "--direction", "right", "--cwd", "/work")] = oshosttest.Outcome{Err: errors.New("no server")}

	outcome, err := NewExecutor(host, testLog).Execute(&termshared.TerminalConfig{}, []string{"claude"}, nil, "/work")
	if err == nil || outcome != (termshared.Outcome{Code: 1}) || !strings.Contains(err.Error(), "herdr pane split") {
		t.Errorf("Execute() = (%+v, %v), want the split failure", outcome, err)
	}
	if host.Exists("/tmp/xonovex-agent-terminal-1.sh") {
		t.Error("the launch script remains after a failed split")
	}
}

func TestExecuteRejectsAReplyWithoutAPane(t *testing.T) {
	for name, reply := range map[string]string{"not json": "ok", "no pane": `{"result":{}}`} {
		host := oshosttest.New()
		host.Env["HERDR_ENV"] = "1"
		host.Outcomes[oshosttest.CommandLine("herdr", "pane", "split", "--current", "--direction", "right", "--cwd", "/work")] = oshosttest.Outcome{Stdout: reply}

		if _, err := NewExecutor(host, testLog).Execute(&termshared.TerminalConfig{}, []string{"claude"}, nil, "/work"); err == nil || !strings.Contains(err.Error(), "named no pane") {
			t.Errorf("%s: Execute() error = %v, want a missing pane", name, err)
		}
	}
}

func TestExecuteClosesThePaneThatCannotRunTheCommand(t *testing.T) {
	host := insideHost()
	host.Outcomes[oshosttest.CommandLine("herdr", "pane", "run", "w1-3", "sh '/tmp/xonovex-agent-terminal-1.sh'")] = oshosttest.Outcome{Err: errors.New("pane gone")}

	outcome, err := NewExecutor(host, testLog).Execute(&termshared.TerminalConfig{}, []string{"claude"}, nil, "/work")
	if err == nil || outcome != (termshared.Outcome{Code: 1}) {
		t.Fatalf("Execute() = (%+v, %v), want the run failure", outcome, err)
	}
	if !slices.Contains(calls(host), "herdr pane close w1-3") {
		t.Errorf("calls = %v, want the new pane closed", calls(host))
	}
	if host.Exists("/tmp/xonovex-agent-terminal-1.sh") {
		t.Error("the launch script remains after a failed run")
	}
}

func TestExecuteReportsALaunchScriptFailure(t *testing.T) {
	host := insideHost()

	if outcome, err := NewExecutor(host, testLog).Execute(&termshared.TerminalConfig{}, nil, nil, "/work"); err == nil || outcome.Code != 1 {
		t.Errorf("Execute() = (%+v, %v), want the missing command refused", outcome, err)
	}
	if len(calls(host)) != 0 {
		t.Errorf("calls = %v, want no herdr call without a script", calls(host))
	}
}
