# GitHub Grid Editor

Paint your GitHub contribution graph with backdated commits — interactively or from the command line.

## Features

- **Interactive TUI** — visual grid editor powered by [Bubble Tea](https://github.com/charmbracelet/bubbletea); navigate, paint, and generate without touching the CLI
- **Headless mode** — fully scriptable via flags for automation and AI agent use
- **Load any user's graph** — fetch a GitHub user's existing contribution history as a starting baseline
- **Year selection** — target any calendar year (2005–present) or use the default rolling 52-week window
- **Flexible exclusions** — skip weekends, weekdays, specific days, or entire months
- **Randomize** — fill non-excluded days with random commit counts in a configurable range
- **Pinpoint overrides** — set exact commit counts for specific dates or by cell index
- **Pattern painting** — use `--set-cells` to paint arbitrary pixel patterns on the graph
- **Push to GitHub** — push the generated repo directly from the tool or TUI
- **Custom git identity** — override the author name and email per-run
- **Grid preview** — print the contribution grid before writing anything with `--show-final-dashboard`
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
| `-u, --user <username>` | Load a GitHub user's contribution graph as a baseline | |
| `-p, --path <dir>` | Git repository where commits are written (omit to be prompted for current directory) | |
| `--year <N>` | Target calendar year (2005–present); omit for rolling 52-week window ending today | |
| `--git-name <name>` | Git author name for commits | from `~/.gitconfig` |
| `--git-email <email>` | Git author email for commits | from `~/.gitconfig` |

### Operations

Applied in order: **exclusions → randomize → set-date → set-cells**

| Flag | Description | Default |
|------|-------------|---------|
| `--exclude-days <days>` | Skip days: `sun mon tue wed thu fri sat` or `weekend`/`weekday` | |
| `--exclude-months <months>` | Skip months: `jan feb mar apr may jun jul aug sep oct nov dec` | |
| `--randomize` | Assign random commit counts to all non-excluded days | |
| `--min <n>` | Minimum commits per day (with `--randomize`) | `1` |
| `--max <n>` | Maximum commits per day (with `--randomize`) | `50` |
| `--set-date <spec>` | Exact counts: `YYYY-MM-DD=N[,YYYY-MM-DD=N,…]` | |
| `--set-cells <spec>` | Exact counts by cell index: `idx:count[,…]` where `idx = col*7+row` | |

### Output flags

| Flag | Description |
|------|-------------|
| `--generate` | Write commits to the repository |
| `--show-final-dashboard` | Print the contribution grid and exit |
| `--push` | Push to GitHub after generating (prompts for remote URL if not set) |

### Meta flags

| Flag | Description |
|------|-------------|
| `--help` | Show help |
| `--skills` | Print JSON skills manifest and exit |

### Subcommands

| Command | Description |
|---------|-------------|
| `install` | Install as a Claude Code skill (`~/.claude/skills/github-grid-editor/SKILL.md`) |

## Examples

```bash
# Open the interactive TUI
github-grid-editor

# Recreate the included 2012 reference screenshot
./examples/2012-reference.sh

# Preview a Pac-Man scene
./examples/pacman-scene.sh

# Preview random commits on weekdays (no writes)
github-grid-editor --randomize --exclude-days weekend --show-final-dashboard

# Generate random commits, skip weekends
github-grid-editor --randomize --exclude-days weekend --generate

# Controlled density, skip December
github-grid-editor --randomize --min 5 --max 15 --exclude-days weekend --exclude-months dec --generate

# Load an existing user's graph, then boost it
github-grid-editor --user DKSadx --randomize --min 1 --max 10 --generate

# Pin specific dates to zero
github-grid-editor --set-date 2025-12-25=0,2026-01-01=0 --generate

# Paint a pattern using cell indices (col*7+row)
github-grid-editor --user DKSadx --set-cells "70:30,77:30,84:30" --show-final-dashboard

# Target a specific year
github-grid-editor --year 2023 --user DKSadx

# Write commits to a custom repo path
github-grid-editor --randomize --exclude-days weekend --path ~/my-contrib-repo --generate

# Generate and push in one step
github-grid-editor --randomize --exclude-days weekend --path ~/my-contrib-repo --generate --push

# Use a custom git identity
github-grid-editor --randomize --git-name "Ada Lovelace" --git-email "ada@example.com" --generate
```

## After generating

The tool prints push instructions when it finishes:

```bash
cd "/path/to/repo" && git remote add origin <your-repo-url> && git push -u origin main
```

Create an empty repo on GitHub first (no README, no `.gitignore`), then paste the command above with your repo URL. Or use `--push` / press `P` in the TUI to push directly.

## TUI keybindings

| Key | Action |
|-----|--------|
| `h/j/k/l` or arrows | Move cursor |
| `+` / `=` | Increment commit count |
| `-` | Decrement commit count |
| `e` | Enter exact commit count |
| `r` | Randomize current cell (1–50) |
| `R` | Randomize all cells (1–50) |
| `X` | Toggle day/month exclusions popup |
| `c` | Clear all commits |
| `g` | Generate commits |
| `P` | Push to GitHub |
| `I` | Set git author identity |
| `y` | Change year |
| `Esc Esc` | Cancel in-progress generation |
| `q` / `Ctrl+C` | Quit |

## Coordinate system (`--set-cells`)

The grid is **7 rows × 52 columns** (up to 53 for year mode):

- Row 0 = Sunday, Row 6 = Saturday
- Col 0 = oldest week (leftmost on GitHub), Col 51 = most recent week

```
idx = col * 7 + row
```

Use larger counts for brighter pixels. In the bundled pixel-art example, `5`, `15`, `30`, and `50` map to the four visible green intensity levels.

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

- Go 1.22+
- Git (must be in `PATH`)
- A GitHub account with a public contributions graph (for `--user` loading)

## License

MIT
