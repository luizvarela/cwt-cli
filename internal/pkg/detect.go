package pkg

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/luizvarela/cwt-cli/internal/ui"
)

type pkgManager struct {
	lockFile string
	name     string
	cmd      string
	args     []string
}

var managers = []pkgManager{
	{"package-lock.json", "npm", "npm", []string{"install", "--silent"}},
	{"yarn.lock", "yarn", "yarn", []string{"install", "--silent"}},
	{"pnpm-lock.yaml", "pnpm", "pnpm", []string{"install", "--silent"}},
	{"bun.lockb", "bun", "bun", []string{"install"}},
	{"Gemfile.lock", "bundle", "bundle", []string{"install", "--quiet"}},
	{"go.mod", "go mod", "go", []string{"mod", "download"}},
	{"Cargo.toml", "cargo", "cargo", []string{"fetch", "--quiet"}},
}

func RunInstall(wtPath string) {
	for _, m := range managers {
		if _, err := os.Stat(filepath.Join(wtPath, m.lockFile)); err == nil {
			ui.Info(fmt.Sprintf("Running %s install...", m.name))
			cmd := exec.Command(m.cmd, m.args...)
			cmd.Dir = wtPath
			cmd.Stdout = nil
			cmd.Stderr = nil
			cmd.Run() // errors swallowed (matches || true)
			return
		}
	}
}
