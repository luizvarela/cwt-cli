package run

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// Exec replaces the current process with the given command (like bash exec).
func Exec(name string, args ...string) error {
	binary, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("command not found: %s", name)
	}

	argv := append([]string{name}, args...)
	return syscall.Exec(binary, argv, os.Environ())
}
