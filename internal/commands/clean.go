package commands

import (
	"fmt"
	"os"

	"github.com/luizvarela/cwt-cli/internal/git"
	"github.com/luizvarela/cwt-cli/internal/tmux"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Remove worktrees for merged branches",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		if err := git.CheckGitRepo(); err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		mainRepo, err := git.GetMainRepo()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		defaultBranch, err := git.GetDefaultBranch()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		project, err := git.GetProjectName()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		ui.Info("Checking for merged/orphaned worktrees...")
		git.PruneWorktrees()

		merged, err := git.GetMergedBranches(defaultBranch)
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		mergedSet := make(map[string]bool, len(merged))
		for _, b := range merged {
			mergedSet[b] = true
		}

		y := ui.Yellow()
		nc := ui.NC()

		worktrees, err := git.ListWorktrees()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		for _, wt := range worktrees {
			if wt.Path == mainRepo {
				continue
			}

			if !mergedSet[wt.Branch] {
				continue
			}

			fmt.Fprintf(os.Stderr, "%sMerged:%s %s\n", y, nc, wt.Branch)

			if !ui.ConfirmYN("  Remove worktree + tmux session? (y/N)") {
				continue
			}

			wtName := extractWtName(wt.Path, project)
			session := tmux.SessionName(project, wtName)
			tmux.KillSession(session)

			if err := git.RemoveWorktree(wt.Path); err != nil {
				ui.Error(fmt.Sprintf("Failed to remove worktree: %v", err))
				continue
			}

			git.DeleteBranch(wt.Branch, false)
			ui.Success("  Removed!")
		}

		ui.Success("Cleanup complete")
	},
}
