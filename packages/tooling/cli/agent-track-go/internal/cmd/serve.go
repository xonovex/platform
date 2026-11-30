package cmd

import (
	"github.com/spf13/cobra"

	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow"
)

func newServeCommand(ports Ports) *cobra.Command {
	var request workflow.Request
	command := &cobra.Command{
		Use:   "serve <bundle>",
		Short: "Serve a live, read-only view of a bundle to a browser on this machine",
		Long: `Check the bundle, or every bundle of a family directory, against the Workflow
schemas as status does, then serve a live view of it on 127.0.0.1 and print
the URL to open, which carries a one-time token. The first request with the
token sets a session cookie of this server alone; every other request needs
the cookie. An open page reloads when a file of the bundle changes. The server
only reads the bundle, and it runs until it is interrupted.

The schemas come from the same places as for status.`,
		Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			command.SilenceUsage = true
			request.Bundle = args[0]
			return ports.Server.Run(command.Context(), request)
		},
	}
	schemaFlags(command, &request)
	return command
}
