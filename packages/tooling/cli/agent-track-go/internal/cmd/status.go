package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xonovex/platform/packages/library/shared-cli-go/pkg/jsonout"
	"github.com/xonovex/platform/packages/tooling/cli/agent-track-go/internal/workflow"
)

func newStatusCommand(ports Ports) *cobra.Command {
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
			command.SilenceUsage = true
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
