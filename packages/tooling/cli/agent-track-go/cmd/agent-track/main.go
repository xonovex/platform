// Command agent-track is the composition root of the tool: it builds the
// operating-system adapter and the logger, wires the reader and the viewer to
// them, and hands the result to the command tree.
package main

import (
	"crypto/rand"
	"os"
	"time"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin/store"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	sharedworkflow "github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/cmd"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/osnotify"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/polling"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/change/watching"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/html"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/serve"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck"
	treecheckgit "github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/treecheck/git"
)

func main() {
	host := oshost.New(os.Stdin, os.Stdout, os.Stderr)
	log := logging.FromEnvironment(host.Getenv, os.Stdout, os.Stderr)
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
	if err := cmd.NewRootCommand(cmd.Ports{Reader: reader, Server: viewer, Out: os.Stdout}).Execute(); err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}
}
