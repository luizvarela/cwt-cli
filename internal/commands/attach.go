package commands

import (
	"fmt"
	"os"

	"github.com/luizvarela/cwt-cli/internal/git"
	"github.com/luizvarela/cwt-cli/internal/tmux"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/spf13/cobra"
)

var attachCmd = &cobra.Command{
	Use:   "attach <name>",
	Short: "Attach to existing tmux session",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		if err := git.CheckGitRepo(); err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		project, err := git.GetProjectName()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		session := tmux.SessionName(project, name)

		if !tmux.SessionExists(session) {
			ui.Error(fmt.Sprintf("No tmux session found for '%s'", name))
			ui.Info(fmt.Sprintf("Create one with: cwt open %s --tmux", name))
			os.Exit(1)
		}

		tmux.AttachSession(session)
	},
}
