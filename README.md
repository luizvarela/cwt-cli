# cwt - Claude Worktree CLI

A CLI tool to manage parallel development workflows using git worktrees, tmux, and Claude Code.

## Why?

Work on multiple features/bugs simultaneously without context switching hell. Each task gets its own:
- Isolated git worktree (separate working directory)
- Dedicated Claude Code session (maintains conversation context)
- Optional tmux panes (for tests, logs, servers)

## Installation

### From source (requires Go 1.21+)

```bash
go install github.com/luizvarela/cwt-cli/cmd/cwt@latest
```

### From binary releases

Download the latest release for your platform from the [releases page](https://github.com/luizvarela/cwt-cli/releases):

```bash
# macOS (Apple Silicon)
curl -Lo cwt https://github.com/luizvarela/cwt-cli/releases/latest/download/cwt_darwin_arm64.tar.gz
tar xzf cwt_darwin_arm64.tar.gz
chmod +x cwt
sudo mv cwt /usr/local/bin/

# macOS (Intel)
curl -Lo cwt https://github.com/luizvarela/cwt-cli/releases/latest/download/cwt_darwin_amd64.tar.gz
tar xzf cwt_darwin_amd64.tar.gz
chmod +x cwt
sudo mv cwt /usr/local/bin/

# Linux (x86_64)
curl -Lo cwt https://github.com/luizvarela/cwt-cli/releases/latest/download/cwt_linux_amd64.tar.gz
tar xzf cwt_linux_amd64.tar.gz
chmod +x cwt
sudo mv cwt /usr/local/bin/
```

### Build from source

```bash
git clone https://github.com/luizvarela/cwt-cli.git
cd cwt-cli
make build
# Binary at bin/cwt
```

## Quick Start

```bash
# Start working on a new feature
cwt new auth-feature

# In another terminal, start a second task
cwt new bugfix-123

# List all worktrees
cwt list

# Resume work on a feature (reattach tmux or restart claude)
cwt resume auth-feature

# Done with a feature? Clean up
cwt delete auth-feature
```

## Commands

### Core Commands

| Command | Description |
|---------|-------------|
| `cwt new <name> [base]` | Create worktree + branch + start Claude Code |
| `cwt open <name>` | Open existing worktree with Claude Code |
| `cwt resume <name>` | Smart resume: reattach tmux or cd + claude |
| `cwt list` | List all worktrees with status |
| `cwt status` | Show git status for all worktrees |
| `cwt delete <name>` | Delete worktree, branch, and tmux session |
| `cwt clean` | Remove worktrees for merged branches |
| `cwt cd <name>` | Print worktree path (for shell navigation) |

### Tmux Commands

| Command | Description |
|---------|-------------|
| `cwt attach <name>` | Attach to existing tmux session |
| `cwt sessions` | List all active cwt tmux sessions |
| `cwt kill-session <name>` | Kill tmux session for a worktree |

## Usage Examples

### Create a new feature worktree

```bash
# From main branch (default)
cwt new user-authentication

# From a specific branch
cwt new hotfix-123 develop

# With specific tmux layout
cwt new api-refactor --layout claude-split

# Without tmux
cwt new quick-fix --no-tmux

# Without auto-installing dependencies
cwt new experiment --no-install

# With Claude's permission prompts disabled
cwt new fast-task --skip-permissions
```

### Resume work

```bash
# Best way - handles everything automatically
cwt resume auth-feature

# Or use shorthand
cwt r auth-feature

# Just reattach to tmux (if session exists)
cwt attach auth-feature

# Just get the path
cd $(cwt cd auth-feature)
```

### Delete a worktree

```bash
cwt delete auth-feature
# or
cwt rm auth-feature
```

This will:
1. Show uncommitted changes warning (if any)
2. Ask for confirmation
3. Kill the tmux session (if exists)
4. Remove the worktree directory
5. Delete the git branch

### Clean up merged branches

```bash
cwt clean
```

This finds worktrees whose branches have been merged into main/master and offers to delete them.

### List and status

```bash
# List all worktrees
cwt list

# Show detailed git status for each
cwt status

# Show active tmux sessions
cwt sessions
```

## Tmux Layouts

Use `--layout <name>` to specify pane arrangement:

### `claude-only` (default when not in tmux)
```
┌─────────────────────────┐
│                         │
│      Claude Code        │
│                         │
└─────────────────────────┘
```

### `claude-main`
```
┌─────────────────┬───────┐
│                 │       │
│   Claude Code   │ Shell │
│     (70%)       │ (30%) │
│                 │       │
└─────────────────┴───────┘
```
Good for running tests alongside Claude.

### `claude-split`
```
┌─────────────────┬───────┐
│   Claude Code   │ Shell │
│     (65%)       │ (35%) │
├─────────────────┴───────┤
│      Logs / Tests       │
│         (30%)           │
└─────────────────────────┘
```
Best for full development setup with logs/server output.

## Options

| Option | Description |
|--------|-------------|
| `--no-claude` | Don't start Claude Code |
| `--no-install` | Don't run package manager install |
| `--no-tmux` | Don't use tmux (this invocation only) |
| `--tmux` | Force tmux usage |
| `--skip-permissions` | Pass `--dangerously-skip-permissions` to Claude Code |
| `--layout <name>` | Tmux layout: `claude-only`, `claude-main`, `claude-split` |
| `-h, --help` | Show help |
| `-v, --version` | Show version |

## Environment Variables

Add to your `.bashrc` or `.zshrc`:

```bash
# Tmux behavior: auto (default), always, or never
export CWT_USE_TMUX=auto

# Default layout: claude-only, claude-main, or claude-split
export CWT_TMUX_LAYOUT=claude-main

# Always skip Claude's permission prompts (default: false)
export CWT_SKIP_PERMISSIONS=true
```

## How It Works

### Directory Structure

When you run `cwt new auth-feature` in `/projects/myapp`:

```
/projects/
├── myapp/                    # Main repo (main branch)
├── myapp-auth-feature/       # Worktree (feature/auth-feature branch)
├── myapp-bugfix-123/         # Worktree (feature/bugfix-123 branch)
└── myapp-api-refactor/       # Worktree (feature/api-refactor branch)
```

### Branch Naming

Branches are auto-created with `feature/` prefix:
- `cwt new auth` → branch `feature/auth`
- `cwt new bugfix-123` → branch `feature/bugfix-123`

### Tmux Session Naming

Sessions are named `cwt-<project>-<name>`:
- `cwt-myapp-auth-feature`
- `cwt-myapp-bugfix-123`

### Auto-Detected Package Managers

The tool automatically runs install for:
- npm (package-lock.json)
- yarn (yarn.lock)
- pnpm (pnpm-lock.yaml)
- bun (bun.lockb)
- bundler (Gemfile.lock)
- go mod (go.mod)
- cargo (Cargo.toml)

## Tips & Tricks

### Shell Aliases

```bash
# Add to .bashrc/.zshrc
alias cw='cwt'
alias cwn='cwt new'
alias cwr='cwt resume'
alias cwl='cwt list'
alias cwd='cwt delete'
```

### Workflow Example

```bash
# Morning: Start on main feature
cwt new user-dashboard --layout claude-main

# Urgent bug comes in - open new terminal/pane
cwt new hotfix-login-crash

# Switch between them easily
cwt resume user-dashboard
cwt resume hotfix-login-crash

# Bug fixed and merged, clean up
cwt delete hotfix-login-crash

# End of week: clean all merged branches
cwt clean
```

### Multiple Monitors

Open different terminals on different monitors:
- Monitor 1: `cwt resume feature-a`
- Monitor 2: `cwt resume feature-b`
- Monitor 3: `cwt resume bugfix-c`

Each has its own Claude session with full context!

## Troubleshooting

### "Not in a git repository"
Run cwt from inside a git repository.

### Tmux splits not working
If you're already inside tmux, cwt will split your current window. If outside tmux, it creates a new session.

### Worktree already exists
Use `cwt open <name>` to open existing worktrees, or `cwt delete <name>` to remove it first.

### Branch already exists
cwt will use the existing branch instead of creating a new one.

## License

MIT
