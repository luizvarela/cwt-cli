package commands

import (
	"fmt"
	"os"

	"github.com/luizvarela/cwt-cli/internal/git"
	"github.com/luizvarela/cwt-cli/internal/run"
	"github.com/luizvarela/cwt-cli/internal/tmux"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/spf13/cobra"
)

var resumeCmd = &cobra.Command{
	Use:     "resume <name>",
	Aliases: []string{"r"},
	Short:   "Resume work: reattach tmux or cd + claude",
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
			ui.Error(fmt.Sprintf("Worktree not found: %s", name))
			ui.Info(fmt.Sprintf("Create it with: cwt new %s", name))
			os.Exit(1)
		}

		project, err := git.GetProjectName()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		session := tmux.SessionName(project, name)

		// If tmux session exists, reattach
		if tmux.SessionExists(session) {
			ui.Info("Reattaching to tmux session...")
			tmux.AttachSession(session)
			return
		}

		// If tmux is available and we're not in tmux, create session
		if cfg.ShouldUseTmux() {
			ui.Info("Creating new tmux session...")
			tmux.CreateSession(session, wtPath, cfg.TmuxLayout, cfg.ClaudeCmdArgs())
			return
		}

		// Otherwise just cd and exec claude
		ui.Info(fmt.Sprintf("Resuming in: %s", wtPath))
		if err := os.Chdir(wtPath); err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		claudeArgs := cfg.ClaudeCmdArgs()
		if err := run.Exec(claudeArgs[0], claudeArgs[1:]...); err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}
	},
}

