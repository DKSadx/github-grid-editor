# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Build
go build -o github-grid-editor .

# Run (interactive TUI)
./github-grid-editor

# Run (headless example)
./github-grid-editor --randomize --exclude-days weekend --generate

# Run tests
go test ./...
```

Always run `go build ./...` after modifying code to confirm it compiles.

## Architecture

**github-grid-editor** paints a GitHub contribution graph by generating backdated git commits. It has two execution modes: an interactive terminal UI and a headless flag-driven mode.

### Packages

| Package | Role |
|---------|------|
| `internal/grid` | Core data model — 7×53 `Grid` and `Cell` types |
| `internal/scraper` | Fetches a GitHub user's contribution history via HTML scraping |
| `internal/commits` | Initializes a git repo and creates backdated empty commits |
| `internal/tui` | Bubble Tea TUI — rendering, keyboard input, popup overlays |
| `internal/agent` | Headless orchestration, flag application, Claude Code skill install |
| `main.go` | Entry point — mode detection, subcommand routing, flag wiring |

### Data model

`Grid` is a 7-row × 53-column matrix where each `Cell` holds a `Date`, a `BaseLevel` (0–4 from GitHub's scale), a `FetchedCount` (scraped), and a `CommitCount` (user-set). `Cell.EffectiveCount()` returns `CommitCount` if non-zero, else `FetchedCount`. `Grid.LevelAt()` converts an effective count to a 0–4 intensity by splitting the observed non-zero count range into four bands.

### Execution flow

```
main()
  ├─ [install subcommand] → agent.InstallSkill() → writes ~/.claude/skills/github-grid-editor/SKILL.md
  ├─ [headless mode]      → agent.Run(grid, repoPath, flags)
  │     operations in order: applyExcludeDays → applyExcludeMonths → applyRandomize → applySetDate → applySetCells
  │     then: commits.Generate() and/or commits.Push()
  └─ [interactive mode]   → tui.NewModel(grid, repoPath, username) → tea.NewProgram().Run()
        presses 'g' → commits.Generate()
```

### Key design points

- **Operation order matters**: exclusions → randomize → set-date → set-cells. This is documented in the README and enforced in `agent.go`.
- **Cell exclusions**: `Grid.ExcludedDays` and `Grid.ExcludedMonths` bitfields control which cells are non-editable. The TUI dims excluded cells; headless mode skips them during randomize.
- **Commit generation**: `commits.Generate()` does `git commit --allow-empty` with `GIT_AUTHOR_DATE` / `GIT_COMMITTER_DATE` set to each target date. Requires `git` in `PATH`.
- **Scraper**: pure HTTP GET + HTML parsing of the GitHub contributions page (no API token needed). `scraper.ComputeLevels()` converts raw counts to 0–4 levels.
- **Year mode**: `--year N` builds a fixed 7×52 grid for that calendar year instead of the default rolling 52-week window ending today.
- **Git identity**: `--git-name` / `--git-email` override the author for all generated commits (defaults to `~/.gitconfig`).
- **Push**: `--push` calls `commits.Push()` after generation; prompts for a remote URL if none is configured. Also available via `P` in the TUI.
- **Styles**: cell rendering uses `▄` (lower-half block) at 1 visual column + 1 space gap (`cellStride=2`) so the grid aspect ratio approximates GitHub's.
