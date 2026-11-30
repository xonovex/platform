// Package cmd is the driving adapter of the tool: it turns command-line input
// into a request, hands it to the reader or the server, and prints the outcome.
package cmd

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/xonovex/platform/packages/library/shared-cli-go/pkg/completion"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow/serve"
)

// Name is the name of the binary.
const Name = "agent-track"

// version is set at link time through -ldflags -X.
var version = "dev"

// Ports carries the reader of the bundles, the server of the viewer and the
// writer the commands print to.
type Ports struct {
	Reader workflow.Reader
	Server serve.Server
	Out    io.Writer
}

// NewRootCommand builds the command tree. The caller prints the error of a
// command, so the tree prints none.
func NewRootCommand(ports Ports) *cobra.Command {
	root := &cobra.Command{
		Use:   Name,
		Short: "Follow the Workflow bundles that the workflow skills write",
		Long: `A Workflow bundle is the plans/<change> directory that the workflow skills
write: the plan, its decisions, its work items and what each step recorded.
agent-track only reads a bundle; the skills stay its only writers.`,
		Version:       version,
		SilenceErrors: true,
	}
	root.AddCommand(newStatusCommand(ports), newServeCommand(ports), completion.New(Name))
	return root
}

// schemaFlags adds the flags that choose the schemas a bundle is checked
// against.
func schemaFlags(command *cobra.Command, request *workflow.Request) {
	command.Flags().StringVar(&request.Skills, "skills", "", "Skills directory of a workflow plugin checkout to read the schemas from")
	command.Flags().StringArrayVar(&request.Schemas, "schemas", nil, "Add a schema directory that wins on a shared schema name (repeatable)")
	command.Flags().StringVar(&request.Plugin, "plugin", workflow.DefaultPlugin, "Installed plugin whose skills carry the schemas")
	command.Flags().StringVar(&request.Store, "store", "", "Plugin store directory (default: $XDG_DATA_HOME/agentic/plugins)")
}
