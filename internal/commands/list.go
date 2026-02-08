package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/luizvarela/cwt-cli/internal/git"
	"github.com/luizvarela/cwt-cli/internal/tmux"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all worktrees with status",
	Args:    cobra.NoArgs,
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

		project, err := git.GetProjectName()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		c := ui.Cyan()
		g := ui.Green()
		b := ui.Blue()
		y := ui.Yellow()
		m := ui.Magenta()
		nc := ui.NC()

		fmt.Fprintf(os.Stderr, "%sWorktrees for %s:%s\n\n", c, project, nc)

		worktrees, err := git.ListWorktrees()
		if err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		for _, wt := range worktrees {
			if _, err := os.Stat(wt.Path); os.IsNotExist(err) {
				continue
			}

			status := ""
			changes := git.StatusPorcelain(wt.Path)
			if changes > 0 {
				status = fmt.Sprintf("%s(%d changes)%s", y, changes, nc)
			} else {
				status = fmt.Sprintf("%s(clean)%s", g, nc)
			}

			tmuxStatus := ""
			if wt.Path != mainRepo {
				wtName := extractWtName(wt.Path, project)
				session := tmux.SessionName(project, wtName)
				if tmux.SessionExists(session) {
					tmuxStatus = fmt.Sprintf(" %s[tmux]%s", m, nc)
				}
			}

			if wt.Path == mainRepo {
				fmt.Fprintf(os.Stderr, "  %s[main]%s%s\n", b, nc, tmuxStatus)
				fmt.Fprintf(os.Stderr, "    └─ %s%s%s %s\n", c, wt.Branch, nc, status)
				fmt.Fprintf(os.Stderr, "    └─ %s\n", wt.Path)
			} else {
				name := extractWtName(wt.Path, project)
				fmt.Fprintf(os.Stderr, "  %s%s%s%s\n", g, name, nc, tmuxStatus)
				fmt.Fprintf(os.Stderr, "    └─ %s%s%s %s\n", c, wt.Branch, nc, status)
				fmt.Fprintf(os.Stderr, "    └─ %s\n", wt.Path)
			}
			fmt.Fprintln(os.Stderr)
		}

		printTmuxSessions()
	},
}

func extractWtName(path, project string) string {
	base := filepath.Base(path)
	return strings.TrimPrefix(base, project+"-")
}
