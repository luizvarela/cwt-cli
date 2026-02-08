package tmux

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/luizvarela/cwt-cli/internal/run"
	"github.com/luizvarela/cwt-cli/internal/ui"
)

type SessionInfo struct {
	Name    string
	WtName  string
	Windows int
}

func SessionName(project, name string) string {
	return fmt.Sprintf("cwt-%s-%s", project, name)
}

func SessionExists(session string) bool {
	return exec.Command("tmux", "has-session", "-t", session).Run() == nil
}

func IsAvailable() bool {
	_, err := exec.LookPath("tmux")
	return err == nil
}

func CreateSession(session, wtPath, layout string, claudeCmd []string) {
	if SessionExists(session) {
		ui.Info(fmt.Sprintf("Tmux session '%s' already exists, attaching...", session))
		AttachSession(session)
		return
	}

	ui.Info(fmt.Sprintf("Creating tmux session: %s", session))
	claudeCmdStr := strings.Join(claudeCmd, " ")

	switch layout {
	case "claude-only":
		runTmux("new-session", "-d", "-s", session, "-c", wtPath)
		runTmux("send-keys", "-t", session, claudeCmdStr, "Enter")

	case "claude-main":
		runTmux("new-session", "-d", "-s", session, "-c", wtPath, "-x", "200", "-y", "50")
		runTmux("split-window", "-t", session, "-h", "-c", wtPath)
		runTmux("resize-pane", "-t", session+":0.0", "-x", "70%")
		runTmux("send-keys", "-t", session+":0.0", claudeCmdStr, "Enter")
		runTmux("send-keys", "-t", session+":0.1", "git status", "Enter")
		runTmux("select-pane", "-t", session+":0.0")

	case "claude-split":
		runTmux("new-session", "-d", "-s", session, "-c", wtPath, "-x", "200", "-y", "50")
		runTmux("split-window", "-t", session, "-v", "-c", wtPath)
		runTmux("resize-pane", "-t", session+":0.1", "-y", "30%")
		runTmux("split-window", "-t", session+":0.0", "-h", "-c", wtPath)
		runTmux("resize-pane", "-t", session+":0.1", "-x", "35%")
		runTmux("send-keys", "-t", session+":0.0", claudeCmdStr, "Enter")
		runTmux("send-keys", "-t", session+":0.1", "git status", "Enter")
		runTmux("send-keys", "-t", session+":0.2", "# Tests/logs here", "Enter")
		runTmux("select-pane", "-t", session+":0.0")

	default:
		ui.Warn(fmt.Sprintf("Unknown layout: %s, using claude-only", layout))
		runTmux("new-session", "-d", "-s", session, "-c", wtPath)
		runTmux("send-keys", "-t", session, claudeCmdStr, "Enter")
	}

	AttachSession(session)
}

func AttachSession(session string) {
	// Process replacement — does not return on success
	if err := run.Exec("tmux", "attach-session", "-t", session); err != nil {
		ui.Error(fmt.Sprintf("Failed to attach to session: %v", err))
		os.Exit(1)
	}
}

func KillSession(session string) {
	if SessionExists(session) {
		ui.Info(fmt.Sprintf("Killing tmux session: %s", session))
		runTmux("kill-session", "-t", session)
		ui.Success("Session killed")
	}
}

func ListCwtSessions(project string) []SessionInfo {
	if !IsAvailable() {
		return nil
	}

	prefix := "cwt-" + project + "-"

	out, err := exec.Command("tmux", "list-sessions", "-F", "#{session_name}").Output()
	if err != nil {
		return nil
	}

	var sessions []SessionInfo
	for _, line := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		if line == "" || !strings.HasPrefix(line, prefix) {
			continue
		}
		wtName := strings.TrimPrefix(line, prefix)
		windows := countWindows(line)
		sessions = append(sessions, SessionInfo{
			Name:    line,
			WtName:  wtName,
			Windows: windows,
		})
	}
	return sessions
}

// CreateSplitsHere creates tmux splits in the current window and returns
// the claude command to exec (caller does the process replacement).
func CreateSplitsHere(wtPath, layout string, claudeCmd []string) {
	switch layout {
	case "claude-main":
		runTmux("split-window", "-h", "-l", "30%", "-c", wtPath)
		runTmux("send-keys", "git status", "Enter")
		runTmux("select-pane", "-L")

	case "claude-split":
		runTmux("split-window", "-v", "-l", "30%", "-c", wtPath)
		runTmux("send-keys", "# Tests/logs here", "Enter")
		runTmux("select-pane", "-U")
		runTmux("split-window", "-h", "-l", "35%", "-c", wtPath)
		runTmux("send-keys", "git status", "Enter")
		runTmux("select-pane", "-L")
	}

	// cd and exec claude
	if err := os.Chdir(wtPath); err != nil {
		ui.Error(fmt.Sprintf("Failed to cd: %v", err))
		os.Exit(1)
	}
	if err := run.Exec(claudeCmd[0], claudeCmd[1:]...); err != nil {
		ui.Error(fmt.Sprintf("Failed to exec claude: %v", err))
		os.Exit(1)
	}
}

func runTmux(args ...string) {
	cmd := exec.Command("tmux", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}

func countWindows(session string) int {
	out, err := exec.Command("tmux", "list-windows", "-t", session, "-F", "#{window_name}").Output()
	if err != nil {
		return 0
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	count := 0
	for _, l := range lines {
		if l != "" {
			count++
		}
	}
	return count
}
