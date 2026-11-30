package cmd

import (
	"github.com/spf13/cobra"

	"github.com/xonovex/platform/packages/library/shared-cli-go/pkg/completion"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/launch"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/plugin"
)

// Name is the name of the binary.
const Name = "agent-cli"

// version is set at link time through -ldflags -X.
var version = "dev"

// NewRootCommand builds the agent-cli command tree; every run executes through
// deps, the plugin and marketplace commands through plugins, the runs command
// through records, the workflow commands through workflows, and the hidden
// egress-bridge command through bridge.
func NewRootCommand(deps launch.Dependencies, plugins plugin.Manager, records RecordPorts, workflows WorkflowPorts, bridge EgressBridge) *cobra.Command {
	root := &cobra.Command{
		Use:   Name,
		Short: "Unified CLI for running AI coding agents",
		Long: `agent-cli is a unified CLI tool for running AI coding agents
with multiple model providers and sandbox options.`,
		Version: version,
	}
	root.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose output")
	root.AddCommand(newRunCommand(deps), newPreflightCommand(deps), newProvidersCommand(deps), newConfigCommand(deps), newRunsCommand(records), newWorkflowCommand(workflows), newSchemaCommand(deps.Out), newPluginCommand(plugins), newMarketplaceCommand(plugins), completion.New(Name), newEgressBridgeCommand(bridge))
	return root
}
