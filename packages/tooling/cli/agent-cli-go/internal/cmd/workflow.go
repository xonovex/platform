package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xonovex/platform/packages/library/shared-cli-go/pkg/jsonout"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/serve"
)

// WorkflowPorts carries the reader of the workflow commands, the server of the
// viewer and the writer they print to.
type WorkflowPorts struct {
	Reader workflow.Reader
	Server serve.Server
	Out    io.Writer
}

// newWorkflowCommand builds `agent-cli workflow`.
func newWorkflowCommand(ports WorkflowPorts) *cobra.Command {
	command := &cobra.Command{
		Use:   "workflow",
		Short: "Read the Workflow bundles that the workflow skills write",
		Long: `A Workflow bundle is the plans/<change> directory that the workflow skills
write: the plan, its decisions, its work items and what each step recorded. The
workflow commands only read a bundle; the skills stay its only writers.`,
	}
	command.AddCommand(newWorkflowStatusCommand(ports), newWorkflowServeCommand(ports))
	return command
}

func newWorkflowStatusCommand(ports WorkflowPorts) *cobra.Command {
	var request workflow.Request
	var asJSON bool
	command := &cobra.Command{
		Use:   "status <bundle>",
		Short: "Show the work packages of a bundle, what can start and how far each work item has come",
		Long: `Check the bundle, or every bundle of a family directory, against the Workflow
schemas, then list each work package with its work items in depends_on order:
the readiness, the decisions a waiting item waits on, the stage, the
acceptance criteria that the latest verdict passes, and the failed criteria
that a settled decision accepts. A bundle with a finding
that fails shows its findings and no work, and the command exits with 1.

The schemas come from the skills of the installed xonovex-workflow plugin,
read from the plugin store and checked against their digest. --skills reads
them from the skills directory of a checkout instead, and --schemas adds a
directory whose schemas win on a shared name.`,
		Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			reportAfterTheCommandLine(command)
			request.Bundle = args[0]
			status, err := ports.Reader.Status(request)
			if err != nil {
				return err
			}
			if asJSON {
				err = jsonout.Write(ports.Out, status)
			} else {
				err = printStatus(ports.Out, status)
			}
			if err != nil {
				return err
			}
			if !status.Valid() {
				return workflow.ErrInvalid
			}
			return nil
		},
	}
	command.Flags().BoolVar(&asJSON, "json", false, "Print the status as JSON")
	schemaFlags(command, &request)
	return command
}

func newWorkflowServeCommand(ports WorkflowPorts) *cobra.Command {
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
			reportAfterTheCommandLine(command)
			request.Bundle = args[0]
			return ports.Server.Run(command.Context(), request)
		},
	}
	schemaFlags(command, &request)
	return command
}

// reportAfterTheCommandLine leaves an error of a workflow command to the
// caller of the command tree, which prints it once: the command line was read,
// so the usage text would not help.
func reportAfterTheCommandLine(command *cobra.Command) {
	command.SilenceErrors = true
	command.SilenceUsage = true
}

// schemaFlags adds the flags that choose the schemas a bundle is checked
// against.
func schemaFlags(command *cobra.Command, request *workflow.Request) {
	command.Flags().StringVar(&request.Skills, "skills", "", "Skills directory of a workflow plugin checkout to read the schemas from")
	command.Flags().StringArrayVar(&request.Schemas, "schemas", nil, "Add a schema directory that wins on a shared schema name (repeatable)")
	command.Flags().StringVar(&request.Plugin, "plugin", workflow.DefaultPlugin, "Installed plugin whose skills carry the schemas")
	command.Flags().StringVar(&request.Store, "store", "", "Plugin store directory (default: $XDG_DATA_HOME/agentic/plugins)")
}

// printStatus writes the roadmap of a family when it has findings, then each
// bundle with its findings and each package with one aligned row for each work
// item.
func printStatus(out io.Writer, status workflow.Status) error {
	var b strings.Builder
	if roadmap := status.Roadmap; roadmap != nil && len(roadmap.Findings) > 0 {
		if roadmap.Valid {
			fmt.Fprintf(&b, "%s\n", roadmap.Path)
		} else {
			fmt.Fprintf(&b, "%s: not valid\n", roadmap.Path)
		}
		for _, finding := range roadmap.Findings {
			fmt.Fprintf(&b, "  %s\n", finding)
		}
	}
	for index, bundle := range status.Bundles {
		if index > 0 || b.Len() > 0 {
			b.WriteString("\n")
		}
		switch {
		case !bundle.Valid:
			fmt.Fprintf(&b, "%s: not valid\n", bundle.Path)
		case bundle.Title != "":
			fmt.Fprintf(&b, "%s: %s\n", bundle.Path, bundle.Title)
		default:
			fmt.Fprintf(&b, "%s\n", bundle.Path)
		}
		for _, finding := range bundle.Findings {
			fmt.Fprintf(&b, "  %s\n", finding)
		}
		if bundle.Valid && len(bundle.Packages) == 0 {
			b.WriteString("  No work items\n")
		}
		for _, p := range bundle.Packages {
			printPackage(&b, p)
		}
	}
	_, err := io.WriteString(out, b.String())
	return err
}

func printPackage(b *strings.Builder, p workflow.Package) {
	switch {
	case p.ID == "":
		b.WriteString("  Work items without a package\n")
	case p.CloseOut != "":
		fmt.Fprintf(b, "  Package %s: %s (close-out: %s)\n", p.ID, p.Title, p.CloseOut)
	default:
		fmt.Fprintf(b, "  Package %s: %s\n", p.ID, p.Title)
	}
	if len(p.Items) == 0 {
		b.WriteString("    No work items\n")
	}
	idWidth, readinessWidth, stageWidth := 0, 0, 0
	for _, item := range p.Items {
		idWidth = max(idWidth, len(item.ID))
		readinessWidth = max(readinessWidth, len(item.Readiness))
		stageWidth = max(stageWidth, len(item.Stage))
	}
	for _, item := range p.Items {
		fmt.Fprintf(b, "    %-*s  %-*s  %-*s  %d/%d  %s", idWidth, item.ID, readinessWidth, item.Readiness, stageWidth, item.Stage, item.Criteria.Passed, item.Criteria.Total, item.Title)
		if len(item.Accepted) > 0 {
			fmt.Fprintf(b, "  accepted %s", strings.Join(item.Accepted, ", "))
		}
		b.WriteString("\n")
		if len(item.DependsOn) > 0 {
			fmt.Fprintf(b, "      depends on %s\n", strings.Join(item.DependsOn, ", "))
		}
		for _, decision := range item.WaitsOn {
			fmt.Fprintf(b, "      waits on %s (%s): %s\n", decision.ID, decision.State, decision.Title)
		}
	}
}
