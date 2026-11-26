package cmd

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/baseline"
	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

// DefaultBaselineFile is where a baseline is kept, below the working directory.
const DefaultBaselineFile = ".agent-eval/baseline.json"

func newBaselineCommand(deps Dependencies) *cobra.Command {
	root := &cobra.Command{Use: "baseline", Short: "Record the trials of the arm under test and compare a later run with them"}
	var file string
	var tolerance float64
	record := &cobra.Command{
		Use:   "record <results.json>...",
		Short: "Record the trials of one or more complete runs of the same inputs as the baseline",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			run, err := collect(deps, args)
			if err != nil {
				return err
			}
			b, err := baseline.Record(run, tolerance, deps.Now().UTC().Format(time.RFC3339))
			if err != nil {
				return err
			}
			target := resolvePath(deps.Dir, file)
			if err := (baseline.Store{FS: deps.FS, Reader: deps.reader()}).Save(target, b); err != nil {
				return err
			}
			_, err = fmt.Fprintf(c.OutOrStdout(), "recorded %d cases in %s\n", len(b.Cases), target)
			return err
		},
	}
	record.Flags().Float64Var(&tolerance, "tolerance", baseline.DefaultTolerance, "drop of the pooled pass rate that the lower bound may reach before the run regresses")
	compare := &cobra.Command{
		Use:   "compare <results.json>...",
		Short: "Compare one or more complete runs of the same inputs with the baseline; exit 1 on a regression",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			run, err := collect(deps, args)
			if err != nil {
				return err
			}
			base, found, err := (baseline.Store{FS: deps.FS, Reader: deps.reader()}).Load(resolvePath(deps.Dir, file))
			if err != nil {
				return err
			}
			if !found {
				return fmt.Errorf("no baseline in %s: run baseline record first", file)
			}
			cmp, err := baseline.Compare(base, run)
			if err != nil {
				return err
			}
			if _, err := io.WriteString(c.OutOrStdout(), strings.Join(cmp.Lines(), "\n")+"\n"); err != nil {
				return err
			}
			if cmp.Regressed() {
				return ExitError{Code: findings.ExitFindings}
			}
			return nil
		},
	}
	root.PersistentFlags().StringVar(&file, "file", DefaultBaselineFile, "baseline file")
	root.AddCommand(record, compare)
	return root
}

// collect reads the results files and pools their arm under test. A file named
// twice would count its trials twice, so it is an error.
func collect(deps Dependencies, args []string) (baseline.Run, error) {
	results := make([]model.Results, 0, len(args))
	seen := map[string]bool{}
	for _, arg := range args {
		file := resolvePath(deps.Dir, arg)
		if seen[file] {
			return baseline.Run{}, fmt.Errorf("results file %s is named twice", file)
		}
		seen[file] = true
		r, err := deps.reader().Results(file)
		if err != nil {
			return baseline.Run{}, err
		}
		results = append(results, r)
	}
	return baseline.Collect(results...)
}
