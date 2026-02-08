package commands

import (
	"fmt"
	"os"

	"github.com/luizvarela/cwt-cli/internal/config"
	"github.com/luizvarela/cwt-cli/internal/git"
	"github.com/luizvarela/cwt-cli/internal/pkg"
	"github.com/luizvarela/cwt-cli/internal/run"
	"github.com/luizvarela/cwt-cli/internal/tmux"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new <name> [base-branch]",
	Short: "Create worktree + branch + start Claude Code",
	Args:  cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		base := ""
		if len(args) > 1 {
			base = args[1]
		}

		flags := getSessionFlags(cmd)
		noInstall, _ := cmd.Flags().GetBool("no-install")

		if err := git.CheckGitRepo(); err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		if base == "" {
			var err error
			base, err = git.GetDefaultBranch()
			if err != nil {
				ui.Error(err.Error())
				os.Exit(1)
			}
		}

		c := resolveConfig(flags)

		wtPath, err := git.GetWorktreePath(name)
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		branchName := "feature/" + name

		if _, err := os.Stat(wtPath); err == nil {
			ui.Error(fmt.Sprintf("Worktree already exists: %s", wtPath))
			ui.Info(fmt.Sprintf("Use 'cwt open %s' to open it", name))
			os.Exit(1)
		}

		if git.BranchExists(branchName) {
			ui.Warn(fmt.Sprintf("Branch %s already exists, using it", branchName))
			if err := git.AddWorktreeExisting(wtPath, branchName); err != nil {
				ui.Error(fmt.Sprintf("Failed to add worktree: %v", err))
				os.Exit(1)
			}
		} else {
			ui.Info(fmt.Sprintf("Creating branch: %s (from %s)", branchName, base))
			if err := git.AddWorktree(wtPath, branchName, base); err != nil {
				ui.Error(fmt.Sprintf("Failed to create worktree: %v", err))
				os.Exit(1)
			}
		}

		ui.Success(fmt.Sprintf("Worktree created: %s", wtPath))

		if !noInstall {
			pkg.RunInstall(wtPath)
		}

		if flags.noClaude {
			ui.Success(fmt.Sprintf("Ready! Run: cd %s && claude", wtPath))
			return
		}

		launchSession(name, wtPath, flags, c)
	},
}

func init() {
	addSessionFlags(newCmd)
	newCmd.Flags().Bool("no-install", false, "Don't run package manager install")
}

func launchSession(name, wtPath string, flags sessionFlags, c *config.Config) {
	claudeCmd := c.ClaudeCmdArgs()
	inTmux := config.InsideTmux()
	doTmux := shouldDoTmux(flags)

	if inTmux {
		ui.Info("Splitting current tmux window...")
		tmux.CreateSplitsHere(wtPath, c.TmuxLayout, claudeCmd)
		return
	}

	if doTmux {
		project, err := git.GetProjectName()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}
		session := tmux.SessionName(project, name)
		tmux.CreateSession(session, wtPath, c.TmuxLayout, claudeCmd)
		return
	}

	ui.Info("Starting Claude Code...")
	if err := os.Chdir(wtPath); err != nil {
		ui.Error(err.Error())
		os.Exit(1)
	}
	if err := run.Exec(claudeCmd[0], claudeCmd[1:]...); err != nil {
		ui.Error(err.Error())
		os.Exit(1)
	}
}
