package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Worktree struct {
	Path   string
	Head   string
	Branch string
	Bare   bool
}

func CheckGitRepo() error {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("not in a git repository")
	}
	return nil
}

func GetMainRepo() (string, error) {
	out, err := exec.Command("git", "worktree", "list", "--porcelain").Output()
	if err != nil {
		return "", fmt.Errorf("failed to list worktrees: %w", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "worktree ") {
			return strings.TrimPrefix(line, "worktree "), nil
		}
	}
	return "", fmt.Errorf("could not determine main repo path")
}

func GetProjectName() (string, error) {
	main, err := GetMainRepo()
	if err != nil {
		return "", err
	}
	return filepath.Base(main), nil
}

func GetDefaultBranch() (string, error) {
	if err := exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/main").Run(); err == nil {
		return "main", nil
	}
	if err := exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/master").Run(); err == nil {
		return "master", nil
	}
	return "", fmt.Errorf("could not find main or master branch")
}

func GetWorktreePath(name string) (string, error) {
	main, err := GetMainRepo()
	if err != nil {
		return "", err
	}
	project := filepath.Base(main)
	parent := filepath.Dir(main)
	return filepath.Join(parent, project+"-"+name), nil
}

func ListWorktrees() ([]Worktree, error) {
	out, err := exec.Command("git", "worktree", "list", "--porcelain").Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list worktrees: %w", err)
	}

	var worktrees []Worktree
	var current *Worktree

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "worktree ") {
			if current != nil {
				worktrees = append(worktrees, *current)
			}
			current = &Worktree{Path: strings.TrimPrefix(line, "worktree ")}
		} else if strings.HasPrefix(line, "HEAD ") && current != nil {
			current.Head = strings.TrimPrefix(line, "HEAD ")
		} else if strings.HasPrefix(line, "branch ") && current != nil {
			branch := strings.TrimPrefix(line, "branch ")
			current.Branch = strings.TrimPrefix(branch, "refs/heads/")
		} else if line == "bare" && current != nil {
			current.Bare = true
		}
	}
	if current != nil {
		worktrees = append(worktrees, *current)
	}

	return worktrees, nil
}

func AddWorktree(path, branch, base string) error {
	cmd := exec.Command("git", "worktree", "add", "-b", branch, path, base)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func AddWorktreeExisting(path, branch string) error {
	cmd := exec.Command("git", "worktree", "add", path, branch)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func RemoveWorktree(path string) error {
	cmd := exec.Command("git", "worktree", "remove", path, "--force")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func PruneWorktrees() error {
	cmd := exec.Command("git", "worktree", "prune")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func BranchExists(name string) bool {
	return exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/"+name).Run() == nil
}

func DeleteBranch(name string, force bool) error {
	flag := "-d"
	if force {
		flag = "-D"
	}
	cmd := exec.Command("git", "branch", flag, name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func GetMergedBranches(defaultBranch string) ([]string, error) {
	mainRepo, err := GetMainRepo()
	if err != nil {
		return nil, err
	}

	cmd := exec.Command("git", "branch", "--merged", defaultBranch)
	cmd.Dir = mainRepo
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var branches []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "*") || line == defaultBranch {
			continue
		}
		branches = append(branches, line)
	}
	return branches, nil
}

func StatusPorcelain(path string) int {
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = path
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return 0
	}
	return len(lines)
}

func StatusShort(path string) string {
	cmd := exec.Command("git", "status", "-sb")
	cmd.Dir = path
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) > 8 {
		lines = lines[:8]
	}
	return strings.Join(lines, "\n")
}
