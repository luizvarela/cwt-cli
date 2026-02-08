package config

import (
	"os"
	"os/exec"
	"strings"
)

type Config struct {
	UseTmux         string // auto, always, never
	TmuxLayout      string // claude-only, claude-main, claude-split
	SkipPermissions bool
}

func Load() *Config {
	c := &Config{
		UseTmux:    "auto",
		TmuxLayout: "claude-main",
	}

	if v := os.Getenv("CWT_USE_TMUX"); v != "" {
		c.UseTmux = v
	}
	if v := os.Getenv("CWT_TMUX_LAYOUT"); v != "" {
		c.TmuxLayout = v
	}
	if strings.EqualFold(os.Getenv("CWT_SKIP_PERMISSIONS"), "true") {
		c.SkipPermissions = true
	}

	return c
}

func (c *Config) ClaudeCmdArgs() []string {
	if c.SkipPermissions {
		return []string{"claude", "--dangerously-skip-permissions"}
	}
	return []string{"claude"}
}

func (c *Config) ShouldUseTmux() bool {
	switch c.UseTmux {
	case "always":
		return true
	case "never":
		return false
	default: // auto
		if _, err := exec.LookPath("tmux"); err != nil {
			return false
		}
		return !InsideTmux()
	}
}

func InsideTmux() bool {
	return os.Getenv("TMUX") != ""
}
