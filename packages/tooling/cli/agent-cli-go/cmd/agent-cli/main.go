// Command agent-cli is the composition root of the CLI: it builds the
// operating-system adapter and the logger, wires every plugin to them, and
// hands the result to the command tree.
package main

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin/store"
	wsp "github.com/xonovex/platform/packages/library/shared-agent-go/pkg/workspace"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/wiring"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost"
	"github.com/xonovex/platform/packages/library/shared-launch-go/pkg/egress/managed"
	"github.com/xonovex/platform/packages/library/shared-launch-go/pkg/record"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	sharedworkflow "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/cmd"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/launch"
	originplugins "github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/origin/plugins"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/overlay"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/plugin"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/runconfig"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/sandbox/plugins"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/terminal/herdrcore"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/terminal/herdrtui"
	termshared "github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/terminal/shared"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/terminal/tmux"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/change"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/change/osnotify"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/change/polling"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/change/watching"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/html"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/serve"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/treecheck"
	treecheckgit "github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/treecheck/git"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workspace/git"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workspace/jj"
	wsshared "github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workspace/shared"
)

func main() {
	host := oshost.New(os.Stdin, os.Stdout, os.Stderr)
	log := logging.FromEnvironment(host.Getenv, os.Stdout, os.Stderr)
	origins := originplugins.DefaultRegistry(host)
	deps := launch.Dependencies{
		Host:        host,
		Log:         log,
		Out:         os.Stdout,
		Sandboxes:   plugins.DefaultRegistry(host, log),
		Egress:      managed.Service{Host: host, Log: log},
		Credentials: plugins.DefaultCredentials(host),
		Overlays:    overlay.Builder{Host: host, Origins: origins},
		Workspaces: map[wsp.VCSType]wsshared.VCS{
			wsp.VCSGit:     git.New(host, log),
			wsp.VCSJujutsu: jj.New(host, log),
		},
		Terminals: map[termshared.TerminalType]termshared.TerminalExecutor{
			tmux.Name:      tmux.NewExecutor(host, log),
			herdrtui.Name:  herdrtui.NewExecutor(host, log),
			herdrcore.Name: herdrcore.NewExecutor(host, log),
		},
		// tmux is left out: it attaches to a session the CLI need not run in.
		AutoTerminals: []termshared.TerminalType{herdrcore.Name, herdrtui.Name},
	}
	validator, err := wiring.NewValidator()
	if err != nil {
		log.Error("The embedded schemas do not compile: " + err.Error())
		os.Exit(1)
	}
	deps.Validator = validator
	var records launch.RecordReader
	if store, err := runStore(host); err != nil {
		log.Warning("Run records are off: " + err.Error())
	} else {
		deps.Records = store
		records = store
	}

	plugins := plugin.Manager{Host: host, Origins: origins, Out: os.Stdout}
	reader := workflow.Reader{Host: host, Decoder: goyaml.New(), Plugins: store.Reader{Host: host}}
	viewer := serve.Server{
		Host:      host,
		Snapshots: reader,
		Detector: change.ForPlatform(host.GOOS(),
			watching.Detector{Dirs: host, Open: osnotify.Open, After: time.After},
			polling.Detector{Files: host, After: time.After},
			log),
		Pages: html.Renderer{},
		Checker: treecheck.Checker{
			Adapters: map[sharedworkflow.HashMethod]treecheck.Adapter{sharedworkflow.HashGit: treecheckgit.Adapter{Host: host}},
			Clock:    host,
		},
		Random: rand.Reader,
		Log:    log,
		Out:    os.Stdout,
	}
	workflows := cmd.WorkflowPorts{Reader: reader, Server: viewer, Out: os.Stdout}
	err = cmd.NewRootCommand(deps, plugins, cmd.RecordPorts{Records: records, Out: os.Stdout}, workflows, managed.Bridge{Host: host}).Execute()
	var exit launch.ExitError
	var usage cmd.UsageError
	switch {
	case errors.As(err, &exit):
		os.Exit(exit.Code)
	case errors.As(err, &usage):
		log.Error(err.Error())
		os.Exit(cmd.ExitUsage)
	case err != nil:
		log.Error(err.Error())
		os.Exit(1)
	}
}

// runStore opens the run record store in the agentic state directory of the
// user, beside the approval ledger.
func runStore(host oshost.System) (record.Store, error) {
	state, err := runconfig.Places{Host: host}.StateDir()
	if err != nil {
		return record.Store{}, err
	}
	return record.NewStore(host, filepath.Join(state, "runs"))
}
