package agent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type skillsManifest struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Version     string      `json:"version"`
	Usage       string      `json:"usage"`
	Flags       []flagDef   `json:"flags"`
	Examples    []example   `json:"examples"`
	Install     installInfo `json:"install"`
}

type flagDef struct {
	Flag        string `json:"flag"`
	Type        string `json:"type"`
	Default     string `json:"default,omitempty"`
	Description string `json:"description"`
}

type example struct {
	Description string `json:"description"`
	Command     string `json:"command"`
}

type installInfo struct {
	Description string `json:"description"`
	Command     string `json:"command"`
	SkillPath   string `json:"skill_path"`
}

// PrintSkillsJSON outputs only the JSON manifest to stdout with no prompt.
func PrintSkillsJSON() {
	skillPath := defaultSkillPath()
	m := buildManifest(skillPath)
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return
	}
	fmt.Println(string(b))
}

// PrintSkills outputs a JSON manifest describing the tool's agentic capabilities,
// then (when stdin is a terminal) prompts to install as a Claude Code skill.
func PrintSkills() {
	skillPath := defaultSkillPath()

	m := buildManifest(skillPath)
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return
	}
	fmt.Println(string(b))

	// Only prompt interactively when stdin is a real terminal.
	if !isTerminal() {
		return
	}

	fmt.Fprintln(os.Stderr)
	fmt.Fprintf(os.Stderr, "Install as a Claude Code skill? (/github-grid-editor)\n")
	fmt.Fprintf(os.Stderr, "  Skill path: %s\n", skillPath)
	fmt.Fprintf(os.Stderr, "  [y/N] ")

	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
		if answer == "y" || answer == "yes" {
			if err := InstallSkill(); err != nil {
				fmt.Fprintf(os.Stderr, "Install failed: %v\n", err)
				os.Exit(1)
			}
			fmt.Fprintf(os.Stderr, "Installed! Use /github-grid-editor inside Claude Code.\n")
		} else {
			fmt.Fprintf(os.Stderr, "Skipped. Run `github-grid-editor install` anytime to install.\n")
		}
	}
}

func buildManifest(skillPath string) skillsManifest {
	return skillsManifest{
		Name:        "github-grid-editor",
		Description: "Generates backdated git commits to paint arbitrary patterns on a GitHub contribution graph. Supports both an interactive TUI and a headless/agentic mode for use with Claude Code or other automation.",
		Version:     "1.0.0",
		Usage:       "github-grid-editor [flags]",
		Flags: []flagDef{
			{Flag: "-u, --user", Type: "string", Description: "GitHub username — pre-loads their existing contribution graph as a baseline before applying any operations."},
			{Flag: "-p, --path", Type: "string", Description: "Path to the git repository where commits are written. If omitted, the tool prompts whether to use the current directory."},
			{Flag: "--year", Type: "int", Description: "Target calendar year (2005–present). Omit for the default rolling 52-week window ending today."},
			{Flag: "--git-name", Type: "string", Description: "Git author name for commits. Defaults to the value in ~/.gitconfig."},
			{Flag: "--git-email", Type: "string", Description: "Git author email for commits. Defaults to the value in ~/.gitconfig."},
			{Flag: "--exclude-days", Type: "string", Description: "Comma-separated days to skip. Values: sun mon tue wed thu fri sat (or full names). Shortcuts: weekend (sat+sun), weekday (mon–fri)."},
			{Flag: "--exclude-months", Type: "string", Description: "Comma-separated months to skip. Values: jan feb mar apr may jun jul aug sep oct nov dec."},
			{Flag: "--randomize", Type: "bool", Description: "Assign a random commit count (between --min and --max) to every non-excluded, non-future day in the grid."},
			{Flag: "--min", Type: "int", Default: "1", Description: "Minimum commits per day when --randomize is active."},
			{Flag: "--max", Type: "int", Default: "50", Description: "Maximum commits per day when --randomize is active."},
			{Flag: "--set-date", Type: "string", Description: "Set an exact commit count for one or more specific dates. Comma-separated list of YYYY-MM-DD=N pairs."},
			{Flag: "--set-cells", Type: "string", Description: "Set commit counts by flat cell index. Comma-separated idx:count pairs where idx = col*7+row (col 0 = oldest week, row 0 = Sunday). Out-of-range indices are silently skipped."},
			{Flag: "--generate", Type: "bool", Description: "Write the commits to the repository. Required to produce output in headless mode."},
			{Flag: "--show-final-dashboard", Type: "bool", Description: "Render and print the contribution grid (as it would appear in the TUI) after applying all operations, then continue with --generate if also specified."},
			{Flag: "--push", Type: "bool", Description: "Push to GitHub after generating. Prompts for the remote URL if no origin is configured."},
			{Flag: "--no-prompt", Type: "bool", Description: "Suppress all interactive prompts. Intended for use with AI agents and CI automation — applies sensible defaults (e.g. current directory as repo, ~/.gitconfig identity) or fails with a clear error rather than blocking on input."},
			{Flag: "--headless", Type: "bool", Description: "Run in headless/non-interactive mode without opening the TUI."},
			{Flag: "--skills", Type: "bool", Description: "Print this JSON manifest and exit."},
		},
		Examples: []example{
			{Description: "Random commits for the past year, excluding weekends", Command: "github-grid-editor --randomize --exclude-days weekend --generate"},
			{Description: "Random commits, 5–20 per day, no weekends, no December", Command: "github-grid-editor --randomize --min 5 --max 20 --exclude-days weekend --exclude-months dec --generate"},
			{Description: "Load existing GitHub user data, then randomize on top", Command: "github-grid-editor --user DKSadx --randomize --min 1 --max 10 --generate"},
			{Description: "Show the final contribution grid before committing to generate", Command: "github-grid-editor --randomize --exclude-days weekend --show-final-dashboard"},
			{Description: "Show dashboard and then generate", Command: "github-grid-editor --randomize --exclude-days weekend --show-final-dashboard --generate"},
			{Description: "Set specific dates to specific commit counts", Command: "github-grid-editor --set-date 2025-12-25=0,2026-01-01=5 --generate"},
			{Description: "Weekdays only, custom repo path", Command: "github-grid-editor --randomize --exclude-days weekend --path /path/to/my-commits-repo --generate"},
		},
		Install: installInfo{
			Description: "Installs this tool as a Claude Code skill, enabling natural-language use via Claude Code.",
			Command:     "github-grid-editor install",
			SkillPath:   skillPath,
		},
	}
}

// InstallSkill writes the Claude Code skill file to ~/.claude/skills/github-grid-editor/SKILL.md.
func InstallSkill() error {
	dir := filepath.Dir(defaultSkillPath())
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating skill directory: %w", err)
	}

	// Resolve the path of the running binary so the skill always references
	// the installed executable rather than a hard-coded name.
	exe, err := os.Executable()
	if err != nil || exe == "" {
		exe = "github-grid-editor"
	}

	content := buildSkillContent(exe)
	if err := os.WriteFile(defaultSkillPath(), []byte(content), 0644); err != nil {
		return fmt.Errorf("writing skill file: %w", err)
	}
	return nil
}

// SkillPath returns the path where the Claude Code skill file will be installed.
func SkillPath() string { return defaultSkillPath() }

// defaultSkillPath returns ~/.claude/skills/github-grid-editor/SKILL.md.
func defaultSkillPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "~"
	}
	return filepath.Join(home, ".claude", "skills", "github-grid-editor", "SKILL.md")
}

// isTerminal reports whether stdin is an interactive terminal.
func isTerminal() bool {
	fi, err := os.Stdin.Stat()
	return err == nil && (fi.Mode()&os.ModeCharDevice) != 0
}

func buildSkillContent(exe string) string {
	return `---
name: github-grid-editor
description: Generates backdated git commits to paint patterns on a GitHub contribution graph. Use ONLY when the user explicitly wants to paint, draw, fill, or generate a GitHub contribution/activity graph or grid — e.g. "paint my GitHub grid", "fill my contribution graph", "generate green squares". Do NOT trigger on general mentions of repos, commits, git, or contribution history.
allowed-tools: Bash(` + exe + `:*)
---

# GitHub Grid Editor

Headless CLI for painting GitHub contribution graphs with backdated commits.

## Quick start

` + "```" + `bash
# Always preview first — always pass --path /tmp/grid-preview-$$ so the tool
# doesn't fail when run from an existing repo
` + exe + ` --randomize --exclude-days weekend --show-final-dashboard --headless --no-prompt --path /tmp/grid-preview-$$

# Then generate after the user confirms (ask the user for their desired --path)
` + exe + ` --randomize --exclude-days weekend --path /path/to/empty-repo --no-prompt --generate
` + "```" + `

## Workflow

**Always show-final-dashboard → confirm → generate.**

1. Translate the user's request into flags
2. Run with ` + "`--show-final-dashboard --headless --no-prompt --path /tmp/grid-preview-$$`" + ` and show the output
3. Ask the user to confirm, and ask for the destination path (must be empty or non-existent)
4. Re-run with ` + "`--generate --path <their-path> --no-prompt`" + `
5. Share the push instructions printed by the tool

> **Path rule**: previews always use a temp path (` + "`/tmp/grid-preview-$$`" + `). Generation always uses the user-supplied destination path. The tool refuses to write to any directory that already contains commits.

## Flag reference

| Flag | Description |
|---|---|
| ` + "`-u`" + `, ` + "`--user <username>`" + ` | Pre-load a GitHub user's existing contribution graph |
| ` + "`-p`" + `, ` + "`--path <dir>`" + ` | Output git repo (omit to be prompted for current directory) |
| ` + "`--year <N>`" + ` | Target calendar year (2005–present); omit for rolling 52-week window |
| ` + "`--git-name <name>`" + ` | Git author name for commits (default: from ~/.gitconfig) |
| ` + "`--git-email <email>`" + ` | Git author email for commits (default: from ~/.gitconfig) |
| ` + "`--randomize`" + ` | Random commits on all non-excluded days |
| ` + "`--min N`" + ` / ` + "`--max N`" + ` | Commit range for ` + "`--randomize`" + ` (default: 1–50) |
| ` + "`--exclude-days <days>`" + ` | Skip: ` + "`sun mon tue wed thu fri sat`" + `, or ` + "`weekend`" + ` / ` + "`weekday`" + ` |
| ` + "`--exclude-months <months>`" + ` | Skip: ` + "`jan feb mar apr may jun jul aug sep oct nov dec`" + ` |
| ` + "`--set-date YYYY-MM-DD=N`" + ` | Exact count for specific dates (comma-separated) |
| ` + "`--set-cells idx:count`" + ` | Exact count by flat cell index — see coordinate system below |
| ` + "`--generate`" + ` | Write commits to the repo |
| ` + "`--show-final-dashboard`" + ` | Print the contribution grid after applying all operations; can be combined with ` + "`--generate`" + ` |
| ` + "`--push`" + ` | Push to GitHub after generating (prompts for remote URL if not set) |
| ` + "`--no-prompt`" + ` | Suppress all interactive prompts (for AI agents / CI); uses defaults or errors |
| ` + "`--headless`" + ` | Run without opening the TUI (headless mode) |

## Coordinate system

The grid is **7 rows × 52 columns** in the default rolling view, and up to **53 columns** in year mode:
- Row 0 = Sunday, Row 6 = Saturday
- Col 0 = oldest week (leftmost on GitHub), Col 51 = most recent week

Flat cell index formula:

` + "```" + `
idx = col * 7 + row
row = idx % 7
col = idx / 7
` + "```" + `

Examples:
- Top-left cell (Sunday of oldest week): ` + "`idx = 0`" + `
- Saturday of oldest week: ` + "`idx = 6`" + `
- Sunday of week 10: ` + "`idx = 70`" + `
- Center of grid (row 3, col 26): ` + "`idx = 26*7+3 = 185`" + `

## Translating natural language positions to startCol

When the user describes where to place a pattern, convert to a start column. In the default rolling view, use ` + "`gridWidth = 52`" + `. In year mode, use the width shown by the previewed grid.

| User says | startCol |
|-----------|----------|
| "centered" | ` + "`(gridWidth - patternWidth) / 2`" + ` |
| "left side" / "beginning of year" | ` + "`2`" + ` |
| "right side" / "end of year" | ` + "`gridWidth - patternWidth - 2`" + ` |
| "week N" | ` + "`N`" + ` (0-indexed) |
| "move left N weeks" | current startCol - N |
| "move right N weeks" | current startCol + N |

Always clamp: ` + "`0 <= startCol <= gridWidth - patternWidth`" + `

## Pattern workflow (natural language → generate)

When the user asks to paint a pattern on their graph:

1. **Fetch and preview existing graph:**
` + "```" + `bash
` + exe + ` --user <username> --show-final-dashboard --headless --no-prompt --path /tmp/grid-preview-$$
` + "```" + `

2. **Compute startCol** from the user's natural language position ("centered", "week 10", "left side").

3. **Build the ` + "`--set-cells`" + ` string**: draw the pattern as a 7-row bitmap in your head, enumerate each "on" pixel as (row, colOffset), then compute ` + "`idx = (startCol + colOffset)*7 + row`" + ` for each. Pick counts based on the shade you want; the bundled pixel-art example uses ` + "`5, 15, 30, 50`" + ` for the four visible intensity levels.

4. **Preview with pattern applied:**
` + "```" + `bash
` + exe + ` --user <username> --set-cells <coords> --show-final-dashboard --headless --no-prompt --path /tmp/grid-preview-$$
` + "```" + `

5. **Show preview to user.** Ask: "Does this look right? Say 'move it left/right N weeks' to reposition, or confirm to generate."

6. **If user repositions:** recompute startCol, rebuild ` + "`--set-cells`" + `, re-run step 4.

7. **Generate on confirmation:**
` + "```" + `bash
` + exe + ` --user <username> --set-cells <coords> --path <repo-path> --no-prompt --generate
` + "```" + `

8. **Share push instructions** printed by the tool.

## Examples

` + "```" + `bash
# Random commits, no weekends
` + exe + ` --randomize --exclude-days weekend --generate

# Controlled density, skip December
` + exe + ` --randomize --min 5 --max 15 --exclude-days weekend --exclude-months dec --generate

# Based on an existing GitHub user's graph
` + exe + ` --user DKSadx --randomize --generate

# Pin specific dates to zero
` + exe + ` --set-date 2025-12-25=0,2026-01-01=0 --generate

# Space Invader centered at startCol=22 (idx = (22+colOffset)*7 + row for each "on" pixel)
` + exe + ` --user DKSadx --set-cells "161:30,189:30,169:30,176:30,183:30,163:30,170:30,177:30,184:30,191:30,157:30,164:30,178:30,192:30,199:30,158:30,165:30,172:30,179:30,186:30,193:30,200:30,173:30,187:30,167:30,195:30" --show-final-dashboard

# Custom output repo
` + exe + ` --randomize --exclude-days weekend --path ~/my-contrib-repo --generate
` + "```" + `

## After generating

The tool prints push instructions. Share them with the user:

` + "```" + `bash
cd "<repo-path>" && git remote add origin <your-repo-url> && git push -u origin main
` + "```" + `

## Tracing patterns from a screenshot image

When the user provides a screenshot of a GitHub contribution graph and wants to recreate it:

### Step 1 — detect cell geometry

` + "```" + `python
from PIL import Image

img = Image.open("screenshot.png").convert("RGB")
w, h = img.size

# Find the bounding box of all green pixels to locate the grid
min_gx, max_gx, min_gy, max_gy = w, 0, h, 0
for y in range(h):
    for x in range(w):
        r, g, b = img.getpixel((x, y))
        if g > r + 20 and g > b + 20:
            min_gx, max_gx = min(min_gx, x), max(max_gx, x)
            min_gy, max_gy = min(min_gy, y), max(max_gy, y)
` + "```" + `

Then scan a single column vertically at a known active x to find exact row center y-values (look for transitions from background to cell color). Similarly scan a known active row horizontally to find the cell stride (width + gap in pixels).

Typical results for a standard GitHub screenshot:
- **Cell stride**: ~26px (20px cell + 6px gap)
- **7 row centers**: evenly spaced, e.g. ` + "`[23, 49, 76, 102, 128, 154, 180]`" + `
- **Column count**: 52 (rolling window) or 53 (some year views)
- **Cell center x**: ` + "`first_cell_center_x + col * stride`" + `

### Step 2 — sample and classify each cell

` + "```" + `python
def sample_cell(col, row):
    cx = first_x + col * stride
    cy = row_centers[row]
    # sample a 3x3 grid of points in the cell center area
    samples = []
    for dx in [-5, 0, 5]:
        for dy in [-5, 0, 5]:
            px = min(max(cx + dx, 0), w - 1)
            py = min(max(cy + dy, 0), h - 1)
            samples.append(img.getpixel((px, py)))
    return max(samples, key=lambda s: s[1])  # brightest by green channel
` + "```" + `

### Step 3 — find distinct green levels, then map to commit counts

First collect the distinct green (g-channel) values actually used in the image:

` + "```" + `python
green_vals = set()
for row in range(7):
    for col in range(COLS):
        r, g, b = sample_cell(col, row)
        if g > r + 8 and g > b + 8 and g > 20:
            green_vals.add(g)
print(sorted(green_vals))  # e.g. [51, 97, 205]
` + "```" + `

**Darker = fewer commits, brighter = more commits.** Map each level to a commit count:

| Green channel (g) | GitHub level | Commit count |
|---|---|---|
| ~40–70 | 1 (darkest) | 5 |
| ~70–120 | 2 | 15 |
| ~120–170 | 3 | 30 |
| ~170–210 | 4 (brightest) | 50 |

Adjust thresholds to match the actual distinct values found above.

### Step 4 — build --set-cells

` + "```" + `python
level_to_count = {1: 5, 2: 15, 3: 30, 4: 50}

def classify(r, g, b):
    if g <= r + 8 or g <= b + 8 or g < 20:
        return 0
    if g >= 170: return 4
    if g >= 120: return 3
    if g >= 70:  return 2
    return 1

parts = []
for row in range(7):
    for col in range(COLS):
        r, g, b = sample_cell(col, row)
        level = classify(r, g, b)
        if level > 0:
            idx = col * 7 + row
            parts.append(f"{idx}:{level_to_count[level]}")
set_cells = ",".join(parts)
` + "```" + `

### Step 5 — preview and generate

` + "```" + `bash
# Preview
` + exe + ` --set-cells "<set_cells>" --show-final-dashboard --headless --no-prompt --path /tmp/preview-$$

# Generate (point --path to a fresh empty directory)
` + exe + ` --set-cells "<set_cells>" --path /path/to/empty-repo --no-prompt --generate
` + "```" + `
`
}
