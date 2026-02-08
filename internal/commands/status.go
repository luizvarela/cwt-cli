package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/luizvarela/cwt-cli/internal/git"
	"github.com/luizvarela/cwt-cli/internal/tmux"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show status of all worktrees",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		if err := git.CheckGitRepo(); err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		project, err := git.GetProjectName()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		c := ui.Cyan()
		b := ui.Blue()
		m := ui.Magenta()
		nc := ui.NC()

		fmt.Fprintf(os.Stderr, "%sWorktree Status:%s\n\n", c, nc)

		worktrees, err := git.ListWorktrees()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		for _, wt := range worktrees {
			if _, err := os.Stat(wt.Path); os.IsNotExist(err) {
				continue
			}

			fmt.Fprintf(os.Stderr, "%s%s%s\n", b, wt.Branch, nc)
			fmt.Fprintf(os.Stderr, "  %sPath:%s %s\n", c, nc, wt.Path)

			wtName := extractWtName(wt.Path, project)
			session := tmux.SessionName(project, wtName)
			if tmux.SessionExists(session) {
				fmt.Fprintf(os.Stderr, "  %sTmux:%s %s (active)\n", m, nc, session)
			}

			fmt.Fprintf(os.Stderr, "  %sGit:%s\n", c, nc)
			statusOutput := git.StatusShort(wt.Path)
			for _, line := range strings.Split(statusOutput, "\n") {
				fmt.Fprintf(os.Stderr, "    %s\n", line)
			}
			fmt.Fprintln(os.Stderr)
		}
	},
}
