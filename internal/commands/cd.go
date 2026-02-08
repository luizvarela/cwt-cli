package commands

import (
	"fmt"
	"os"

	"github.com/luizvarela/cwt-cli/internal/git"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/spf13/cobra"
)

var cdCmd = &cobra.Command{
	Use:   "cd <name>",
	Short: "Print worktree path (use: cd $(cwt cd name))",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if err := git.CheckGitRepo(); err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		wtPath, err := git.GetWorktreePath(args[0])
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		if _, err := os.Stat(wtPath); os.IsNotExist(err) {
			ui.Error("Worktree not found")
			os.Exit(1)
		}

		fmt.Println(wtPath)
	},
}
