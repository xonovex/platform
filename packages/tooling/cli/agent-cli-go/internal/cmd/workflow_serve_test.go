package cmd

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-launch-go/pkg/oshost/oshosttest"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/serve"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// unreadable records the request of the first read and fails it, so the
// server stops before it listens.
type unreadable struct{ request workflow.Request }

var errUnreadable = errors.New("the bundle cannot be read")

func (u *unreadable) Snapshot(request workflow.Request, _ snapshot.Snapshot, _ snapshot.Checks) (snapshot.Snapshot, error) {
	u.request = request
	return snapshot.Snapshot{}, errUnreadable
}

func TestWorkflowServeHandsTheBundleAndTheFlagsToTheServer(t *testing.T) {
	host := oshosttest.New()
	snapshots := &unreadable{}
	ports := WorkflowPorts{Server: serve.Server{Host: host, Snapshots: snapshots, Out: io.Discard}, Out: io.Discard}
	root := NewRootCommand(newTestRoot().deps, newTestRoot().ports, RecordPorts{}, ports, &recordingBridge{})
	root.SetArgs([]string{"workflow", "serve", "--skills", "checkout/skills", "--schemas", "a", "--schemas", "b", "--plugin", "other", "--store", "/s", "plans/feed"})
	var output strings.Builder
	root.SetOut(&output)
	root.SetErr(&output)
	if err := root.Execute(); !errors.Is(err, errUnreadable) {
		t.Fatalf("serve = %v", err)
	}
	if output.Len() != 0 {
		t.Errorf("serve printed %q; the caller of the command tree prints the error once", output.String())
	}
	got := snapshots.request
	if got.Bundle != "plans/feed" || got.Skills != "checkout/skills" || len(got.Schemas) != 2 || got.Schemas[1] != "b" || got.Plugin != "other" || got.Store != "/s" {
		t.Errorf("request %+v", got)
	}
	if _, listened := host.Listener("tcp", "127.0.0.1:40000"); listened {
		t.Error("the server listened after a read that failed")
	}
}

func TestWorkflowServeNeedsOneBundle(t *testing.T) {
	root := NewRootCommand(newTestRoot().deps, newTestRoot().ports, RecordPorts{}, WorkflowPorts{Out: io.Discard}, &recordingBridge{})
	root.SetArgs([]string{"workflow", "serve"})
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	if err := root.Execute(); err == nil {
		t.Error("serve without a bundle ran")
	}
}
