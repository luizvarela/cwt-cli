package commands

import (
	"fmt"
	"os"

	"github.com/luizvarela/cwt-cli/internal/git"
	"github.com/luizvarela/cwt-cli/internal/tmux"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:     "delete <name>",
	Aliases: []string{"rm"},
	Short:   "Delete worktree, branch, and tmux session",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		if err := git.CheckGitRepo(); err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		wtPath, err := git.GetWorktreePath(name)
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		if _, err := os.Stat(wtPath); os.IsNotExist(err) {
			ui.Error(fmt.Sprintf("Worktree not found: %s", wtPath))
			os.Exit(1)
		}

		branchName := "feature/" + name

		project, err := git.GetProjectName()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}
		session := tmux.SessionName(project, name)

		changes := git.StatusPorcelain(wtPath)
		if changes > 0 {
			ui.Warn(fmt.Sprintf("Worktree has %d uncommitted changes!", changes))
		}

		y := ui.Yellow()
		nc := ui.NC()

		fmt.Fprintf(os.Stderr, "%sThis will delete:%s\n", y, nc)
		fmt.Fprintf(os.Stderr, "  Worktree: %s\n", wtPath)
		fmt.Fprintf(os.Stderr, "  Branch:   %s\n", branchName)
		if tmux.SessionExists(session) {
			fmt.Fprintf(os.Stderr, "  Tmux:     %s\n", session)
		}
		fmt.Fprintln(os.Stderr)

		if !ui.ConfirmYN("Are you sure? (y/N)") {
			ui.Info("Cancelled")
			os.Exit(0)
		}

		// Kill tmux session first
		tmux.KillSession(session)

		ui.Info("Removing worktree...")
		if err := git.RemoveWorktree(wtPath); err != nil {
			ui.Error(fmt.Sprintf("Failed to remove worktree: %v", err))
		}

		ui.Info("Deleting branch...")
		if err := git.DeleteBranch(branchName, true); err != nil {
			ui.Warn("Branch already deleted")
		}

		ui.Success("Done!")
	},
}
