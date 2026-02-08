#!/usr/bin/env bash
set -euo pipefail

# cwt - Claude Worktree CLI
# Automates git worktree + Claude Code + tmux workflow for parallel development

VERSION="2.0.0"
SCRIPT_NAME="cwt"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
MAGENTA='\033[0;35m'
NC='\033[0m'

# Config (can be overridden via environment)
CWT_USE_TMUX="${CWT_USE_TMUX:-auto}"  # auto, always, never
CWT_TMUX_LAYOUT="${CWT_TMUX_LAYOUT:-claude-main}"  # claude-only, claude-main, claude-split
CWT_SKIP_PERMISSIONS="${CWT_SKIP_PERMISSIONS:-false}"  # true to pass --dangerously-skip-permissions

# Build the claude command based on config
get_claude_cmd() {
    if [[ "$CWT_SKIP_PERMISSIONS" == "true" ]]; then
        echo "claude --dangerously-skip-permissions"
    else
        echo "claude"
    fi
}

# Get the main repo root
get_main_repo() {
    git worktree list --porcelain 2>/dev/null | head -1 | cut -d' ' -f2
}

get_project_name() {
    basename "$(get_main_repo)"
}

# Print helpers
info() { echo -e "${BLUE}ℹ${NC} $1"; }
success() { echo -e "${GREEN}✓${NC} $1"; }
warn() { echo -e "${YELLOW}⚠${NC} $1"; }
error() { echo -e "${RED}✗${NC} $1" >&2; }

# Check if tmux is available and should be used
should_use_tmux() {
    case "$CWT_USE_TMUX" in
        always) return 0 ;;
        never) return 1 ;;
        auto)
            if command -v tmux &>/dev/null; then
                if [[ -z "${TMUX:-}" ]]; then
                    return 0
                fi
            fi
            return 1
            ;;
    esac
}

# Check if we're inside a tmux session
inside_tmux() {
    [[ -n "${TMUX:-}" ]]
}

# Create splits in the CURRENT tmux window (when already in tmux)
create_tmux_splits_here() {
    local wt_path="$1"
    
    case "$CWT_TMUX_LAYOUT" in
        claude-only)
            # Just cd and run claude in current pane
            cd "$wt_path"
            exec $(get_claude_cmd)
            ;;
        
        claude-main)
            # Split current window: left for claude, right for shell
            tmux split-window -h -l 30% -c "$wt_path"
            # Right pane (new one) is now selected, run git status
            tmux send-keys "git status" Enter
            # Go back to left pane and run claude
            tmux select-pane -L
            cd "$wt_path"
            exec $(get_claude_cmd)
            ;;
        
        claude-split)
            # Split for 3-pane layout in current window
            # First: create bottom pane
            tmux split-window -v -l 30% -c "$wt_path"
            tmux send-keys "# Tests/logs here" Enter
            # Go back up
            tmux select-pane -U
            # Split top into left/right
            tmux split-window -h -l 35% -c "$wt_path"
            tmux send-keys "git status" Enter
            # Go to left pane for claude
            tmux select-pane -L
            cd "$wt_path"
            exec $(get_claude_cmd)
            ;;
        
        *)
            cd "$wt_path"
            exec $(get_claude_cmd)
            ;;
    esac
}

# Generate tmux session name
get_tmux_session_name() {
    local name="$1"
    local project=$(get_project_name)
    echo "cwt-${project}-${name}"
}

# Check if tmux session exists
tmux_session_exists() {
    local session="$1"
    tmux has-session -t "$session" 2>/dev/null
}

# Create tmux session with layout
create_tmux_session() {
    local name="$1"
    local wt_path="$2"
    local session=$(get_tmux_session_name "$name")
    
    if tmux_session_exists "$session"; then
        info "Tmux session '$session' already exists, attaching..."
        tmux attach-session -t "$session"
        return
    fi
    
    info "Creating tmux session: $session"
    
    case "$CWT_TMUX_LAYOUT" in
        claude-only)
            tmux new-session -d -s "$session" -c "$wt_path"
            tmux send-keys -t "$session" "$(get_claude_cmd)" Enter
            ;;

        claude-main)
            # Main pane (70%) for Claude on left, shell (30%) on right
            tmux new-session -d -s "$session" -c "$wt_path" -x 200 -y 50
            tmux split-window -t "$session" -h -c "$wt_path"
            # Resize: pane 0 gets 70%
            tmux resize-pane -t "$session:0.0" -x 70%
            tmux send-keys -t "$session:0.0" "$(get_claude_cmd)" Enter
            tmux send-keys -t "$session:0.1" "git status" Enter
            tmux select-pane -t "$session:0.0"
            ;;
        
        claude-split)
            # Top-left: Claude, Top-right: shell, Bottom: logs
            tmux new-session -d -s "$session" -c "$wt_path" -x 200 -y 50
            # First split: top/bottom
            tmux split-window -t "$session" -v -c "$wt_path"
            # Resize bottom to 30%
            tmux resize-pane -t "$session:0.1" -y 30%
            # Split top pane (pane 0) into left/right
            tmux split-window -t "$session:0.0" -h -c "$wt_path"
            # After this split: 0=top-left, 1=top-right, 2=bottom
            # Resize top-right to 35%
            tmux resize-pane -t "$session:0.1" -x 35%
            tmux send-keys -t "$session:0.0" "$(get_claude_cmd)" Enter
            tmux send-keys -t "$session:0.1" "git status" Enter
            tmux send-keys -t "$session:0.2" "# Tests/logs here" Enter
            tmux select-pane -t "$session:0.0"
            ;;
        
        *)
            warn "Unknown layout: $CWT_TMUX_LAYOUT, using claude-only"
            tmux new-session -d -s "$session" -c "$wt_path"
            tmux send-keys -t "$session" "$(get_claude_cmd)" Enter
            ;;
    esac
    
    # Attach to the session
    tmux attach-session -t "$session"
}

# Kill tmux session for a worktree
kill_tmux_session() {
    local name="$1"
    local session=$(get_tmux_session_name "$name")
    
    if tmux_session_exists "$session"; then
        info "Killing tmux session: $session"
        tmux kill-session -t "$session"
        success "Session killed"
    fi
}

# List all cwt tmux sessions
list_tmux_sessions() {
    local project=$(get_project_name)
    local prefix="cwt-${project}-"
    
    if ! command -v tmux &>/dev/null; then
        return
    fi
    
    local sessions=$(tmux list-sessions -F "#{session_name}" 2>/dev/null | grep "^${prefix}" || true)
    
    if [[ -n "$sessions" ]]; then
        echo -e "\n${MAGENTA}Active tmux sessions:${NC}"
        echo "$sessions" | while read -r session; do
            local wt_name="${session#$prefix}"
            local windows=$(tmux list-windows -t "$session" -F "#{window_name}" 2>/dev/null | wc -l | tr -d ' ')
            echo -e "  ${GREEN}●${NC} $wt_name (${windows} window(s)) - ${CYAN}tmux attach -t $session${NC}"
        done
    fi
}

show_help() {
    cat << EOF
${CYAN}cwt${NC} - Claude Worktree CLI v${VERSION}

${YELLOW}USAGE:${NC}
    cwt <command> [options]

${YELLOW}COMMANDS:${NC}
    ${GREEN}new${NC} <n> [base]       Create worktree + branch + start Claude Code
    ${GREEN}open${NC} <n>             Open existing worktree with Claude Code
    ${GREEN}list${NC}, ${GREEN}ls${NC}              List all worktrees with status
    ${GREEN}delete${NC}, ${GREEN}rm${NC} <n>     Delete worktree, branch, and tmux session
    ${GREEN}clean${NC}                 Remove worktrees for merged branches
    ${GREEN}status${NC}                Show status of all worktrees
    ${GREEN}cd${NC} <n>             Print path (use: cd \$(cwt cd name))
    
    ${GREEN}resume${NC}, ${GREEN}r${NC} <n>      Resume work: reattach tmux or cd + claude
    
    ${MAGENTA}TMUX COMMANDS:${NC}
    ${GREEN}attach${NC} <n>           Attach to existing tmux session
    ${GREEN}sessions${NC}              List all cwt tmux sessions
    ${GREEN}kill-session${NC} <n>  Kill tmux session for worktree

${YELLOW}OPTIONS:${NC}
    -h, --help           Show this help
    -v, --version        Show version
    --no-claude          Don't start Claude Code
    --no-install         Don't run package manager install
    --no-tmux            Don't use tmux (this invocation only)
    --tmux               Force tmux usage (this invocation only)
    --skip-permissions   Pass --dangerously-skip-permissions to Claude
    --layout <l>      Tmux layout: claude-only, claude-main, claude-split

${YELLOW}ENVIRONMENT:${NC}
    CWT_USE_TMUX         auto (default), always, or never
    CWT_TMUX_LAYOUT      claude-only, claude-main (default), or claude-split
    CWT_SKIP_PERMISSIONS true to pass --dangerously-skip-permissions to Claude

${YELLOW}TMUX LAYOUTS:${NC}
    ${CYAN}claude-only${NC}    Single pane with Claude Code
    
    ${CYAN}claude-main${NC}    Claude (70%) | Shell (30%)
                      Good for running tests alongside
    
    ${CYAN}claude-split${NC}   Claude    | Shell
                      -------------------
                          Logs/Tests
                      Best for full development setup

${YELLOW}EXAMPLES:${NC}
    ${CYAN}cwt new auth-feature${NC}                    # Create + Claude + tmux
    ${CYAN}cwt new auth-feature --no-tmux${NC}          # Without tmux
    ${CYAN}cwt new api-refactor --layout claude-split${NC}
    ${CYAN}cwt attach auth-feature${NC}                 # Reconnect to session
    ${CYAN}cwt sessions${NC}                            # Show active sessions
    ${CYAN}cwt delete auth-feature${NC}                 # Clean up everything

${YELLOW}WORKFLOW:${NC}
    Terminal 1: cwt new feature-auth
    Terminal 2: cwt new bugfix-login  
    Terminal 3: cwt new refactor-api
    
    Later: cwt attach feature-auth    # Reconnect
    Done:  cwt clean                  # Remove merged

EOF
}

check_git_repo() {
    if ! git rev-parse --git-dir > /dev/null 2>&1; then
        error "Not in a git repository"
        exit 1
    fi
}

get_default_branch() {
    if git show-ref --verify --quiet refs/heads/main; then
        echo "main"
    elif git show-ref --verify --quiet refs/heads/master; then
        echo "master"
    else
        error "Could not find main or master branch"
        exit 1
    fi
}

get_worktree_path() {
    local name="$1"
    local project=$(get_project_name)
    local main_repo=$(get_main_repo)
    local parent_dir=$(dirname "$main_repo")
    echo "${parent_dir}/${project}-${name}"
}

run_package_install() {
    local wt_path="$1"
    
    if [[ -f "${wt_path}/package-lock.json" ]]; then
        info "Running npm install..."
        (cd "$wt_path" && npm install --silent 2>/dev/null) || true
    elif [[ -f "${wt_path}/yarn.lock" ]]; then
        info "Running yarn install..."
        (cd "$wt_path" && yarn install --silent 2>/dev/null) || true
    elif [[ -f "${wt_path}/pnpm-lock.yaml" ]]; then
        info "Running pnpm install..."
        (cd "$wt_path" && pnpm install --silent 2>/dev/null) || true
    elif [[ -f "${wt_path}/bun.lockb" ]]; then
        info "Running bun install..."
        (cd "$wt_path" && bun install 2>/dev/null) || true
    elif [[ -f "${wt_path}/Gemfile.lock" ]]; then
        info "Running bundle install..."
        (cd "$wt_path" && bundle install --quiet 2>/dev/null) || true
    elif [[ -f "${wt_path}/go.mod" ]]; then
        info "Running go mod download..."
        (cd "$wt_path" && go mod download 2>/dev/null) || true
    elif [[ -f "${wt_path}/Cargo.toml" ]]; then
        info "Running cargo fetch..."
        (cd "$wt_path" && cargo fetch --quiet 2>/dev/null) || true
    fi
}

cmd_new() {
    local name=""
    local base=""
    local no_claude=false
    local no_install=false
    local use_tmux=""
    local layout=""
    
    while [[ $# -gt 0 ]]; do
        case "$1" in
            --no-claude) no_claude=true; shift ;;
            --no-install) no_install=true; shift ;;
            --no-tmux) use_tmux="no"; shift ;;
            --tmux) use_tmux="yes"; shift ;;
            --skip-permissions) CWT_SKIP_PERMISSIONS="true"; shift ;;
            --layout) layout="$2"; shift 2 ;;
            -*) error "Unknown option: $1"; exit 1 ;;
            *)
                if [[ -z "$name" ]]; then name="$1"
                elif [[ -z "$base" ]]; then base="$1"
                fi
                shift ;;
        esac
    done

    if [[ -z "$name" ]]; then
        error "Usage: cwt new <n> [base-branch]"
        exit 1
    fi
    
    check_git_repo
    [[ -z "$base" ]] && base=$(get_default_branch)
    [[ -n "$layout" ]] && CWT_TMUX_LAYOUT="$layout"
    
    local wt_path=$(get_worktree_path "$name")
    local branch_name="feature/${name}"
    
    if [[ -d "$wt_path" ]]; then
        error "Worktree already exists: $wt_path"
        info "Use 'cwt open $name' to open it"
        exit 1
    fi
    
    if git show-ref --verify --quiet "refs/heads/${branch_name}"; then
        warn "Branch ${branch_name} already exists, using it"
        git worktree add "$wt_path" "$branch_name"
    else
        info "Creating branch: $branch_name (from $base)"
        git worktree add -b "$branch_name" "$wt_path" "$base"
    fi
    
    success "Worktree created: $wt_path"
    
    [[ "$no_install" == false ]] && run_package_install "$wt_path"
    
    if [[ "$no_claude" == true ]]; then
        success "Ready! Run: cd $wt_path && claude"
        return
    fi
    
    # Determine tmux behavior
    local do_tmux=false
    local in_tmux=false
    
    if inside_tmux; then
        in_tmux=true
    fi
    
    if [[ "$use_tmux" == "yes" ]]; then
        do_tmux=true
    elif [[ "$use_tmux" == "no" ]]; then
        do_tmux=false
    elif should_use_tmux; then
        do_tmux=true
    fi
    
    if [[ "$in_tmux" == true ]]; then
        # Already in tmux - split current window
        info "Splitting current tmux window..."
        create_tmux_splits_here "$wt_path"
    elif [[ "$do_tmux" == true ]]; then
        # Not in tmux - create new session
        create_tmux_session "$name" "$wt_path"
    else
        info "Starting Claude Code..."
        cd "$wt_path"
        exec $(get_claude_cmd)
    fi
}

cmd_open() {
    local name=""
    local no_claude=false
    local use_tmux=""
    local layout=""
    
    while [[ $# -gt 0 ]]; do
        case "$1" in
            --no-claude) no_claude=true; shift ;;
            --no-tmux) use_tmux="no"; shift ;;
            --tmux) use_tmux="yes"; shift ;;
            --skip-permissions) CWT_SKIP_PERMISSIONS="true"; shift ;;
            --layout) layout="$2"; shift 2 ;;
            -*) error "Unknown option: $1"; exit 1 ;;
            *) name="$1"; shift ;;
        esac
    done

    if [[ -z "$name" ]]; then
        error "Usage: cwt open <n>"
        exit 1
    fi
    
    check_git_repo
    [[ -n "$layout" ]] && CWT_TMUX_LAYOUT="$layout"
    
    local wt_path=$(get_worktree_path "$name")
    
    if [[ ! -d "$wt_path" ]]; then
        error "Worktree not found: $wt_path"
        cmd_list
        exit 1
    fi
    
    if [[ "$no_claude" == true ]]; then
        echo "$wt_path"
        return
    fi
    
    # Determine tmux behavior
    local do_tmux=false
    local in_tmux=false
    
    if inside_tmux; then
        in_tmux=true
    fi
    
    if [[ "$use_tmux" == "yes" ]]; then
        do_tmux=true
    elif [[ "$use_tmux" == "no" ]]; then
        do_tmux=false
    elif should_use_tmux; then
        do_tmux=true
    fi
    
    if [[ "$in_tmux" == true ]]; then
        info "Splitting current tmux window..."
        create_tmux_splits_here "$wt_path"
    elif [[ "$do_tmux" == true ]]; then
        create_tmux_session "$name" "$wt_path"
    else
        cd "$wt_path"
        exec $(get_claude_cmd)
    fi
}

cmd_attach() {
    local name="$1"
    
    if [[ -z "$name" ]]; then
        error "Usage: cwt attach <n>"
        info "Available sessions:"
        list_tmux_sessions
        exit 1
    fi
    
    check_git_repo
    local session=$(get_tmux_session_name "$name")
    
    if ! tmux_session_exists "$session"; then
        error "No tmux session found for '$name'"
        info "Create one with: cwt open $name --tmux"
        exit 1
    fi
    
    tmux attach-session -t "$session"
}

# Resume command - smart reattach/reopen
cmd_resume() {
    local name="$1"
    
    if [[ -z "$name" ]]; then
        error "Usage: cwt resume <n>"
        echo
        info "Available worktrees:"
        cmd_list
        exit 1
    fi
    
    check_git_repo
    
    local wt_path=$(get_worktree_path "$name")
    local session=$(get_tmux_session_name "$name")
    
    # Check worktree exists
    if [[ ! -d "$wt_path" ]]; then
        error "Worktree not found: $name"
        info "Create it with: cwt new $name"
        exit 1
    fi
    
    # If tmux session exists, reattach
    if tmux_session_exists "$session" 2>/dev/null; then
        info "Reattaching to tmux session..."
        tmux attach-session -t "$session"
    # If tmux is available and we're not in tmux, create session
    elif should_use_tmux; then
        info "Creating new tmux session..."
        create_tmux_session "$name" "$wt_path"
    # Otherwise just cd and run claude
    else
        info "Resuming in: $wt_path"
        cd "$wt_path"
        exec $(get_claude_cmd)
    fi
}

cmd_sessions() {
    check_git_repo
    list_tmux_sessions
    
    if ! command -v tmux &>/dev/null; then
        warn "tmux is not installed"
    fi
}

cmd_kill_session() {
    local name="$1"
    
    if [[ -z "$name" ]]; then
        error "Usage: cwt kill-session <n>"
        exit 1
    fi
    
    check_git_repo
    kill_tmux_session "$name"
}

cmd_list() {
    check_git_repo
    
    local main_repo=$(get_main_repo)
    local project=$(get_project_name)
    
    echo -e "${CYAN}Worktrees for ${project}:${NC}\n"
    
    git worktree list --porcelain | while read -r line; do
        if [[ "$line" == worktree* ]]; then
            local path="${line#worktree }"
            local branch=""
            
            read -r line
            [[ "$line" == HEAD* ]] && read -r line
            [[ "$line" == branch* ]] && branch="${line#branch refs/heads/}"
            
            local status=""
            if [[ -d "$path" ]]; then
                local changes=$(cd "$path" && git status --porcelain 2>/dev/null | wc -l | tr -d ' ')
                if [[ "$changes" -gt 0 ]]; then
                    status="${YELLOW}(${changes} changes)${NC}"
                else
                    status="${GREEN}(clean)${NC}"
                fi
            fi
            
            # Check for tmux session
            local tmux_status=""
            if [[ "$path" != "$main_repo" ]]; then
                local wt_name=$(basename "$path")
                wt_name="${wt_name#${project}-}"
                local session=$(get_tmux_session_name "$wt_name")
                if tmux_session_exists "$session" 2>/dev/null; then
                    tmux_status="${MAGENTA}[tmux]${NC}"
                fi
            fi
            
            if [[ "$path" == "$main_repo" ]]; then
                echo -e "  ${BLUE}[main]${NC} $tmux_status"
                echo -e "    └─ ${CYAN}$branch${NC} $status"
                echo -e "    └─ $path"
            else
                local name=$(basename "$path")
                name="${name#${project}-}"
                echo -e "  ${GREEN}$name${NC} $tmux_status"
                echo -e "    └─ ${CYAN}$branch${NC} $status"
                echo -e "    └─ $path"
            fi
            echo
        fi
    done
    
    list_tmux_sessions
}

cmd_status() {
    check_git_repo
    
    echo -e "${CYAN}Worktree Status:${NC}\n"
    
    git worktree list | while read -r line; do
        local path=$(echo "$line" | awk '{print $1}')
        local branch=$(echo "$line" | awk '{print $3}' | tr -d '[]')
        
        if [[ -d "$path" ]]; then
            echo -e "${BLUE}$branch${NC}"
            echo -e "  ${CYAN}Path:${NC} $path"
            
            # Check tmux
            local project=$(get_project_name)
            local name=$(basename "$path")
            name="${name#${project}-}"
            local session=$(get_tmux_session_name "$name")
            if tmux_session_exists "$session" 2>/dev/null; then
                echo -e "  ${MAGENTA}Tmux:${NC} $session (active)"
            fi
            
            echo -e "  ${CYAN}Git:${NC}"
            (cd "$path" && git status -sb | sed 's/^/    /' | head -8)
            echo
        fi
    done
}

cmd_delete() {
    local name="$1"
    
    if [[ -z "$name" ]]; then
        error "Usage: cwt delete <n>"
        exit 1
    fi
    
    check_git_repo
    
    local wt_path=$(get_worktree_path "$name")
    local branch_name="feature/${name}"
    local session=$(get_tmux_session_name "$name")
    
    if [[ ! -d "$wt_path" ]]; then
        error "Worktree not found: $wt_path"
        exit 1
    fi
    
    local changes=$(cd "$wt_path" && git status --porcelain 2>/dev/null | wc -l | tr -d ' ')
    [[ "$changes" -gt 0 ]] && warn "Worktree has $changes uncommitted changes!"
    
    echo -e "${YELLOW}This will delete:${NC}"
    echo -e "  Worktree: $wt_path"
    echo -e "  Branch:   $branch_name"
    tmux_session_exists "$session" && echo -e "  Tmux:     $session"
    echo
    read -p "Are you sure? (y/N) " -n 1 -r
    echo
    
    [[ ! $REPLY =~ ^[Yy]$ ]] && { info "Cancelled"; exit 0; }
    
    # Kill tmux session first
    kill_tmux_session "$name" 2>/dev/null || true
    
    info "Removing worktree..."
    git worktree remove "$wt_path" --force
    
    info "Deleting branch..."
    git branch -D "$branch_name" 2>/dev/null || warn "Branch already deleted"
    
    success "Done!"
}

cmd_clean() {
    check_git_repo
    
    local main_repo=$(get_main_repo)
    local default_branch=$(get_default_branch)
    
    info "Checking for merged/orphaned worktrees..."
    git worktree prune
    
    local merged=$(cd "$main_repo" && git branch --merged "$default_branch" | grep -v "^\*" | grep -v "$default_branch" | tr -d ' ')
    
    git worktree list --porcelain | while read -r line; do
        if [[ "$line" == worktree* ]]; then
            local path="${line#worktree }"
            [[ "$path" == "$main_repo" ]] && continue
            
            read -r line
            [[ "$line" == HEAD* ]] && read -r line
            
            if [[ "$line" == branch* ]]; then
                local branch="${line#branch refs/heads/}"
                
                if echo "$merged" | grep -q "^${branch}$"; then
                    local name="${path##*-}"
                    echo -e "${YELLOW}Merged:${NC} $branch"
                    read -p "  Remove worktree + tmux session? (y/N) " -n 1 -r
                    echo
                    if [[ $REPLY =~ ^[Yy]$ ]]; then
                        kill_tmux_session "$name" 2>/dev/null || true
                        git worktree remove "$path" --force
                        git branch -d "$branch" 2>/dev/null || true
                        success "  Removed!"
                    fi
                fi
            fi
        fi
    done
    
    success "Cleanup complete"
}

cmd_cd() {
    local name="$1"
    [[ -z "$name" ]] && { error "Usage: cd \$(cwt cd <n>)"; exit 1; }
    
    check_git_repo
    local wt_path=$(get_worktree_path "$name")
    [[ ! -d "$wt_path" ]] && { error "Worktree not found" >&2; exit 1; }
    
    echo "$wt_path"
}

main() {
    [[ $# -eq 0 ]] && { show_help; exit 0; }
    
    local cmd="$1"
    shift
    
    case "$cmd" in
        new)            cmd_new "$@" ;;
        open)           cmd_open "$@" ;;
        list|ls)        cmd_list ;;
        status)         cmd_status ;;
        delete|rm)      cmd_delete "$@" ;;
        clean)          cmd_clean ;;
        cd)             cmd_cd "$@" ;;
        attach)         cmd_attach "$@" ;;
        resume|r)       cmd_resume "$@" ;;
        sessions)       cmd_sessions ;;
        kill-session)   cmd_kill_session "$@" ;;
        -h|--help)      show_help ;;
        -v|--version)   echo "$SCRIPT_NAME v$VERSION" ;;
        *)              error "Unknown command: $cmd"; exit 1 ;;
    esac
}

main "$@"