package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

var (
	red     = "\033[0;31m"
	green   = "\033[0;32m"
	yellow  = "\033[1;33m"
	blue    = "\033[0;34m"
	cyan    = "\033[0;36m"
	magenta = "\033[0;35m"
	nc      = "\033[0m"
)

func init() {
	if os.Getenv("NO_COLOR") != "" || !term.IsTerminal(int(os.Stdout.Fd())) {
		red = ""
		green = ""
		yellow = ""
		blue = ""
		cyan = ""
		magenta = ""
		nc = ""
	}
}

func Info(msg string)    { fmt.Fprintf(os.Stderr, "%sℹ%s %s\n", blue, nc, msg) }
func Success(msg string) { fmt.Fprintf(os.Stderr, "%s✓%s %s\n", green, nc, msg) }
func Warn(msg string)    { fmt.Fprintf(os.Stderr, "%s⚠%s %s\n", yellow, nc, msg) }
func Error(msg string)   { fmt.Fprintf(os.Stderr, "%s✗%s %s\n", red, nc, msg) }

func Red() string     { return red }
func Green() string   { return green }
func Yellow() string  { return yellow }
func Blue() string    { return blue }
func Cyan() string    { return cyan }
func Magenta() string { return magenta }
func NC() string      { return nc }

func ConfirmYN(prompt string) bool {
	fmt.Fprintf(os.Stderr, "%s ", prompt)

	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		oldState, err := term.MakeRaw(fd)
		if err == nil {
			defer term.Restore(fd, oldState)
			buf := make([]byte, 1)
			n, err := os.Stdin.Read(buf)
			fmt.Fprintln(os.Stderr)
			if err != nil || n == 0 {
				return false
			}
			return buf[0] == 'y' || buf[0] == 'Y'
		}
	}

	// Fallback: line-based input
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	return strings.EqualFold(line, "y")
}
