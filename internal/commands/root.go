package commands

import (
	"fmt"
	"os"

	"github.com/luizvarela/cwt-cli/internal/config"
	"github.com/luizvarela/cwt-cli/internal/ui"
	"github.com/luizvarela/cwt-cli/internal/version"
	"github.com/spf13/cobra"
)

var cfg *config.Config

var rootCmd = &cobra.Command{
	Use:   "cwt",
	Short: "Claude Worktree CLI",
	Long:  "Manage parallel dev workflows using git worktrees + tmux + Claude Code",
	Run: func(cmd *cobra.Command, args []string) {
		printHelp()
	},
}

func init() {
	cfg = config.Load()

	rootCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		printHelp()
	})

	rootCmd.Version = version.Version
	rootCmd.SetVersionTemplate(fmt.Sprintf("cwt v%s\n", version.Version))

	rootCmd.AddCommand(
		newCmd,
		openCmd,
		listCmd,
		statusCmd,
		deleteCmd,
		cleanCmd,
		cdCmd,
		resumeCmd,
		attachCmd,
		sessionsCmd,
		killSessionCmd,
	)

	// Disable Cobra's default completion command
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func printHelp() {
	c := ui.Cyan()
	y := ui.Yellow()
	g := ui.Green()
	m := ui.Magenta()
	nc := ui.NC()

	fmt.Fprintf(os.Stderr, `%scwt%s - Claude Worktree CLI v%s

%sUSAGE:%s
    cwt <command> [options]

%sCOMMANDS:%s
    %snew%s <n> [base]       Create worktree + branch + start Claude Code
    %sopen%s <n>             Open existing worktree with Claude Code
    %slist%s, %sls%s              List all worktrees with status
    %sdelete%s, %srm%s <n>     Delete worktree, branch, and tmux session
    %sclean%s                 Remove worktrees for merged branches
    %sstatus%s                Show status of all worktrees
    %scd%s <n>             Print path (use: cd $(cwt cd name))

    %sresume%s, %sr%s <n>      Resume work: reattach tmux or cd + claude

    %sTMUX COMMANDS:%s
    %sattach%s <n>           Attach to existing tmux session
    %ssessions%s              List all cwt tmux sessions
    %skill-session%s <n>  Kill tmux session for worktree

%sOPTIONS:%s
    -h, --help           Show this help
    -v, --version        Show version
    --no-claude          Don't start Claude Code
    --no-install         Don't run package manager install
    --no-tmux            Don't use tmux (this invocation only)
    --tmux               Force tmux usage (this invocation only)
    --skip-permissions   Pass --dangerously-skip-permissions to Claude
    --layout <l>      Tmux layout: claude-only, claude-main, claude-split

%sENVIRONMENT:%s
    CWT_USE_TMUX         auto (default), always, or never
    CWT_TMUX_LAYOUT      claude-only, claude-main (default), or claude-split
    CWT_SKIP_PERMISSIONS true to pass --dangerously-skip-permissions to Claude

%sTMUX LAYOUTS:%s
    %sclaude-only%s    Single pane with Claude Code

    %sclaude-main%s    Claude (70%%) | Shell (30%%)
                      Good for running tests alongside

    %sclaude-split%s   Claude    | Shell
                      -------------------
                          Logs/Tests
                      Best for full development setup

%sEXAMPLES:%s
    %scwt new auth-feature%s                    # Create + Claude + tmux
    %scwt new auth-feature --no-tmux%s          # Without tmux
    %scwt new api-refactor --layout claude-split%s
    %scwt attach auth-feature%s                 # Reconnect to session
    %scwt sessions%s                            # Show active sessions
    %scwt delete auth-feature%s                 # Clean up everything

%sWORKFLOW:%s
    Terminal 1: cwt new feature-auth
    Terminal 2: cwt new bugfix-login
    Terminal 3: cwt new refactor-api

    Later: cwt attach feature-auth    # Reconnect
    Done:  cwt clean                  # Remove merged

`,
		c, nc, version.Version,
		y, nc,
		y, nc,
		g, nc, g, nc, g, nc, g, nc, g, nc, g, nc, g, nc, g, nc, g, nc,
		g, nc, g, nc,
		m, nc,
		g, nc, g, nc, g, nc,
		y, nc,
		y, nc,
		y, nc,
		c, nc, c, nc, c, nc,
		y, nc,
		c, nc, c, nc, c, nc, c, nc, c, nc, c, nc,
		y, nc,
	)
}

func addSessionFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("no-claude", false, "Don't start Claude Code")
	cmd.Flags().Bool("no-tmux", false, "Don't use tmux (this invocation only)")
	cmd.Flags().Bool("tmux", false, "Force tmux usage (this invocation only)")
	cmd.Flags().Bool("skip-permissions", false, "Pass --dangerously-skip-permissions to Claude")
	cmd.Flags().String("layout", "", "Tmux layout: claude-only, claude-main, claude-split")
}

type sessionFlags struct {
	noClaude        bool
	noTmux          bool
	forceTmux       bool
	skipPermissions bool
	layout          string
}

func getSessionFlags(cmd *cobra.Command) sessionFlags {
	noClaude, _ := cmd.Flags().GetBool("no-claude")
	noTmux, _ := cmd.Flags().GetBool("no-tmux")
	forceTmux, _ := cmd.Flags().GetBool("tmux")
	skipPerms, _ := cmd.Flags().GetBool("skip-permissions")
	layout, _ := cmd.Flags().GetString("layout")
	return sessionFlags{
		noClaude:        noClaude,
		noTmux:          noTmux,
		forceTmux:       forceTmux,
		skipPermissions: skipPerms,
		layout:          layout,
	}
}

func resolveConfig(flags sessionFlags) *config.Config {
	c := *cfg // copy
	if flags.skipPermissions {
		c.SkipPermissions = true
	}
	if flags.layout != "" {
		c.TmuxLayout = flags.layout
	}
	return &c
}

func shouldDoTmux(flags sessionFlags) bool {
	if flags.forceTmux {
		return true
	}
	if flags.noTmux {
		return false
	}
	return cfg.ShouldUseTmux()
}
