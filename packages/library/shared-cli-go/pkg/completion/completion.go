// Package completion builds the command that prints a shell completion script,
// which every command-line tool offers in the same form.
package completion

import (
	"fmt"

	"github.com/spf13/cobra"
)

// New builds the completion command of the tool with the given binary name.
func New(tool string) *cobra.Command {
	return &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate a shell completion script",
		Long: fmt.Sprintf(`Generate a shell completion script for %[1]s.

Examples:
  # Bash
  source <(%[1]s completion bash)

  # Zsh
  %[1]s completion zsh > "${fpath[1]}/_%[1]s"

  # Fish
  %[1]s completion fish | source

  # PowerShell
  %[1]s completion powershell | Out-String | Invoke-Expression
`, tool),
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(command *cobra.Command, args []string) error {
			root, out := command.Root(), command.OutOrStdout()
			switch args[0] {
			case "bash":
				return root.GenBashCompletion(out)
			case "zsh":
				return root.GenZshCompletion(out)
			case "fish":
				return root.GenFishCompletion(out, true)
			default:
				return root.GenPowerShellCompletionWithDesc(out)
			}
		},
	}
}
