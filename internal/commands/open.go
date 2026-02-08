package commands

import (
	"fmt"
	"os"

	"github.com/luizvarela/cwt-cli/internal/git"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/spf13/cobra"
)

var openCmd = &cobra.Command{
	Use:   "open <name>",
	Short: "Open existing worktree with Claude Code",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		flags := getSessionFlags(cmd)

		if err := git.CheckGitRepo(); err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		c := resolveConfig(flags)

		wtPath, err := git.GetWorktreePath(name)
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		if _, err := os.Stat(wtPath); os.IsNotExist(err) {
			ui.Error(fmt.Sprintf("Worktree not found: %s", wtPath))
			// Show list
			listCmd.Run(listCmd, nil)
			os.Exit(1)
		}

		if flags.noClaude {
			fmt.Println(wtPath)
			return
		}

		launchSession(name, wtPath, flags, c)
	},
}

func init() {
	addSessionFlags(openCmd)
}
