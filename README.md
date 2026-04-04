# GitHub Grid Editor

Paint your GitHub contribution graph with backdated commits — interactively or from the command line.

## Features

- **Interactive TUI** — visual grid editor powered by [Bubble Tea](https://github.com/charmbracelet/bubbletea); navigate, paint, and generate without touching the CLI
- **Headless mode** — fully scriptable via flags for automation and AI agent use
- **Load any user's graph** — fetch a GitHub user's existing contribution history as a starting baseline
- **Flexible exclusions** — skip weekends, weekdays, specific days, or entire months
- **Randomize** — fill non-excluded days with random commit counts in a configurable range
- **Pinpoint overrides** — set exact commit counts for specific dates
- **Dry-run preview** — inspect what would be generated before writing anything
- **Claude Code skill** — install as a `/github-grid-editor` skill for AI-assisted graph painting

## Installation

```bash
git clone https://github.com/DKSadx/github-grid-editor
cd github-grid-editor
go build -o github-grid-editor .
```

## Usage

```
github-grid-editor [flags]
github-grid-editor <command> [flags]
```

Running with no flags opens the interactive TUI.

### Source flags

| Flag | Description | Default |
|------|-------------|---------|
| `-user <username>` | Load a GitHub user's contribution graph as a baseline | |
| `-repo <path>` | Git repository where commits are written | `$TMPDIR/github-grid-commits` |

### Operations

Applied in order: **exclusions → randomize → set-date**

| Flag | Description | Default |
|------|-------------|---------|
| `--exclude-days <days>` | Skip days: `sun mon tue wed thu fri sat` or `weekend`/`weekday` | |
| `--exclude-months <months>` | Skip months: `jan feb mar apr may jun jul aug sep oct nov dec` | |
| `--randomize` | Assign random commit counts to all non-excluded days | |
| `--min <n>` | Minimum commits per day (with `--randomize`) | `1` |
| `--max <n>` | Maximum commits per day (with `--randomize`) | `50` |
| `--set-date <spec>` | Exact counts: `YYYY-MM-DD=N[,YYYY-MM-DD=N,…]` | |

### Output flags

| Flag | Description |
|------|-------------|
| `--generate` | Write commits to the repository |
| `--dry-run` | Preview without writing any commits |
| `--show-final-dashboard` | Print the contribution grid and exit |

### Meta flags

| Flag | Description |
|------|-------------|
| `--help` | Show help |
| `--skills` | Print JSON skills manifest and exit |

## Examples

```bash
# Open the interactive TUI
github-grid-editor

# Preview random commits on weekdays (no writes)
github-grid-editor --randomize --exclude-days weekend --dry-run

# Generate random commits, skip weekends
github-grid-editor --randomize --exclude-days weekend --generate

# Controlled density, skip December
github-grid-editor --randomize --min 5 --max 15 --exclude-days weekend --exclude-months dec --generate

# Load an existing user's graph, then boost it
github-grid-editor -user octocat --randomize --min 1 --max 10 --generate

# Pin specific dates to zero
github-grid-editor --set-date 2025-12-25=0,2026-01-01=0 --generate

# Write commits to a custom repo path
github-grid-editor --randomize --exclude-days weekend -repo ~/my-contrib-repo --generate
```

## After generating

The tool prints push instructions when it finishes:

```bash
cd "/tmp/github-grid-commits" && git remote add origin <your-repo-url> && git push -u origin main
```

Create an empty repo on GitHub first (no README, no `.gitignore`), then paste the command above with your repo URL.

## TUI keybindings

| Key | Action |
|-----|--------|
| `h/j/k/l` or arrows | Move cursor |
| `+` / `=` | Increment commit count |
| `-` | Decrement commit count |
| `e` | Enter exact commit count |
| `r` | Randomize current cell |
| `R` | Randomize all cells |
| `X` | Toggle day/month exclusions popup |
| `c` | Clear all commits |
| `g` | Generate commits |
| `q` / `Ctrl+C` | Quit |

## Claude Code skill

Install as a Claude Code skill to paint your graph with natural language:

```bash
github-grid-editor install
```

Then inside Claude Code:

```
/github-grid-editor fill weekdays with random commits, skip december
```

## Requirements

- Go 1.25+
- Git (must be in `PATH`)
- A GitHub account with a public contributions graph (for `-user` loading)

## License

MIT
