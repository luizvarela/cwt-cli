package commands

import (
	"os"

	"github.com/luizvarela/cwt-cli/internal/git"
	"github.com/luizvarela/cwt-cli/internal/tmux"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/spf13/cobra"
)

var sessionsCmd = &cobra.Command{
	Use:   "sessions",
	Short: "List all cwt tmux sessions",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		if err := git.CheckGitRepo(); err != nil {
			ui.Error(err.Error())
			os.Exit(1)
		}

		printTmuxSessions()

		if !tmux.IsAvailable() {
			ui.Warn("tmux is not installed")
		}
	},
}

func printTmuxSessions() {
	project, err := git.GetProjectName()
	if err != nil {
		return
	}

	sessions := tmux.ListCwtSessions(project)
	if len(sessions) == 0 {
		return
	}

	m := ui.Magenta()
	g := ui.Green()
	c := ui.Cyan()
	nc := ui.NC()

	ui.Info("")
	os.Stderr.WriteString(m + "Active tmux sessions:" + nc + "\n")
	for _, s := range sessions {
		os.Stderr.WriteString("  " + g + "●" + nc + " " + s.WtName +
			" (" + itoa(s.Windows) + " window(s)) - " +
			c + "tmux attach -t " + s.Name + nc + "\n")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
