package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/DKSadx/github-grid-editor/internal/agent"
	"github.com/DKSadx/github-grid-editor/internal/commits"
	"github.com/DKSadx/github-grid-editor/internal/grid"
	"github.com/DKSadx/github-grid-editor/internal/prompt"
	"github.com/DKSadx/github-grid-editor/internal/scraper"
	"github.com/DKSadx/github-grid-editor/internal/tui"
)

// ── Help page styles (same palette as the TUI) ────────────────────────────────

var (
	helpTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#56f070"))

	helpSectionStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#cdd9e5"))

	helpFlagStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#57ab5a"))

	helpArgStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#96a8b8")).
			Italic(true)

	helpDescStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8090a8"))

	helpDefaultStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#5a6a80"))

	helpExampleCmdStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#3eca5a"))

	helpCommentStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#4a5a70"))

	helpDimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5a6a80"))
)

type flagEntry struct {
	flag     string
	arg      string
	desc     string
	defValue string
}

func renderSection(title string, flags []flagEntry) string {
	var sb strings.Builder
	sb.WriteString(helpSectionStyle.Render(title) + "\n")
	maxFlagW := 0
	for _, f := range flags {
		w := len(f.flag)
		if f.arg != "" {
			w += 1 + len(f.arg)
		}
		if w > maxFlagW {
			maxFlagW = w
		}
	}
	for _, f := range flags {
		flagPart := helpFlagStyle.Render(f.flag)
		if f.arg != "" {
			flagPart += " " + helpArgStyle.Render(f.arg)
		}
		plainW := len(f.flag)
		if f.arg != "" {
			plainW += 1 + len(f.arg)
		}
		pad := strings.Repeat(" ", maxFlagW-plainW+3)
		desc := helpDescStyle.Render(f.desc)
		def := ""
		if f.defValue != "" {
			def = "  " + helpDefaultStyle.Render("[default: "+f.defValue+"]")
		}
		sb.WriteString("  " + flagPart + pad + desc + def + "\n")
	}
	return sb.String()
}

func printHelp() {
	var sb strings.Builder

	sb.WriteString("\n")
	sb.WriteString(helpTitleStyle.Render("GitHub Grid Editor") + "\n")
	sb.WriteString(helpDescStyle.Render("  Paint and generate backdated commits on your GitHub contribution graph.") + "\n")
	sb.WriteString("\n")

	sb.WriteString(helpSectionStyle.Render("USAGE") + "\n")
	sb.WriteString("  " + helpFlagStyle.Render("github-grid-editor") + " " + helpArgStyle.Render("[flags]") + "\n")
	sb.WriteString("  " + helpFlagStyle.Render("github-grid-editor") + " " + helpArgStyle.Render("<command> [flags]") + "\n")
	sb.WriteString("  " + helpDimStyle.Render("No flags → opens the interactive TUI.") + "\n")
	sb.WriteString("\n")

	sb.WriteString(renderSection("SOURCE", []flagEntry{
		{"-u, --user", "<username>", "GitHub username — pre-loads their contribution graph as a baseline", ""},
		{"-p, --path", "<dir>", "Git repository where commits are written (omit to be prompted for current directory)", ""},
		{"--year", "<N>", "Target calendar year for the contribution graph (default: rolling 52-week window ending today)", ""},
		{"--git-name", "<name>", "Git author name for commits", "from ~/.gitconfig"},
		{"--git-email", "<email>", "Git author email for commits", "from ~/.gitconfig"},
	}))
	sb.WriteString("\n")

	sb.WriteString(helpSectionStyle.Render("OPERATIONS") + "\n")
	sb.WriteString(helpDimStyle.Render("  Applied in order: exclusions → randomize → set-date → set-cells") + "\n")
	sb.WriteString("\n")
	opEntries := []flagEntry{
		{"--exclude-days", "<days>", "Skip days: sun mon tue wed thu fri sat  (or: weekend, weekday)", ""},
		{"--exclude-months", "<months>", "Skip months: jan feb mar apr may jun jul aug sep oct nov dec", ""},
		{"--randomize", "", "Assign random commit counts to all non-excluded days", ""},
		{"--min", "<n>", "Minimum commits per day  (used with --randomize)", "1"},
		{"--max", "<n>", "Maximum commits per day  (used with --randomize)", "50"},
		{"--set-date", "<spec>", "Exact counts: YYYY-MM-DD=N[,YYYY-MM-DD=N,…]", ""},
		{"--set-cells", "<spec>", "Exact counts by cell index: idx:count[,idx:count,…]  (idx = col*7+row)", ""},
	}
	maxFlagW := 0
	for _, f := range opEntries {
		w := len(f.flag)
		if f.arg != "" {
			w += 1 + len(f.arg)
		}
		if w > maxFlagW {
			maxFlagW = w
		}
	}
	for _, f := range opEntries {
		flagPart := helpFlagStyle.Render(f.flag)
		if f.arg != "" {
			flagPart += " " + helpArgStyle.Render(f.arg)
		}
		plainW := len(f.flag)
		if f.arg != "" {
			plainW += 1 + len(f.arg)
		}
		pad := strings.Repeat(" ", maxFlagW-plainW+3)
		desc := helpDescStyle.Render(f.desc)
		def := ""
		if f.defValue != "" {
			def = "  " + helpDefaultStyle.Render("[default: "+f.defValue+"]")
		}
		sb.WriteString("  " + flagPart + pad + desc + def + "\n")
	}
	sb.WriteString("\n")

	sb.WriteString(renderSection("OUTPUT", []flagEntry{
		{"--generate", "", "Write commits to the repository", ""},
		{"--show-final-dashboard", "", "Print the contribution grid that would be generated", ""},
		{"--push", "", "Push to GitHub after generating (prompts for remote URL if not set)", ""},
	}))
	sb.WriteString("\n")

	sb.WriteString(renderSection("META", []flagEntry{
		{"--headless", "", "Run without opening the TUI", ""},
		{"--help", "", "Show this help page", ""},
		{"--skills", "", "Print JSON skills manifest and exit", ""},
		{"--no-prompt", "", "Suppress all interactive prompts (for AI agents / CI)", ""},
	}))
	sb.WriteString("\n")

	sb.WriteString(helpSectionStyle.Render("EXAMPLES") + "\n")
	examples := []struct{ comment, cmd string }{
		{"Interactive TUI", "github-grid-editor"},
		{"Random commits, no weekends", "github-grid-editor --randomize --exclude-days weekend --generate"},
		{"Load user data, then boost", "github-grid-editor --user DKSadx --randomize --min 1 --max 10 --generate"},
		{"Skip December and weekends", "github-grid-editor --randomize --exclude-days weekend --exclude-months dec --generate"},
		{"Pin specific dates to zero", "github-grid-editor --set-date 2025-12-25=0,2026-01-01=0 --generate"},
		{"Print JSON skills manifest", "github-grid-editor --skills"},
		{"View and edit a specific year", "github-grid-editor --year 2023 --user DKSadx"},
	}
	for _, ex := range examples {
		sb.WriteString("  " + helpCommentStyle.Render("# "+ex.comment) + "\n")
		sb.WriteString("  " + helpExampleCmdStyle.Render(ex.cmd) + "\n")
		sb.WriteString("\n")
	}

	fmt.Print(sb.String())
}

// ── Subcommand: install ───────────────────────────────────────────────────────

func runInstall(args []string) {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	skillsFlag := fs.Bool("skills", false, "Install skills without any prompt")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: github-grid-editor install [--skills]\n\n")
		fmt.Fprintf(os.Stderr, "  install           Install as a Claude Code skill\n")
		fmt.Fprintf(os.Stderr, "  install --skills  Install skills without any prompt\n")
	}
	fs.Parse(args)

	// --skills: install directly, no prompt.
	// No --skills: also install directly (same behavior, kept for backwards compat).
	_ = skillsFlag

	if err := agent.InstallSkill(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Installed! Use /github-grid-editor inside Claude Code.\n")
	fmt.Printf("Skill path: %s\n", agent.SkillPath())
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	// Check for subcommand before flag parsing.
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		switch os.Args[1] {
		case "install":
			runInstall(os.Args[2:])
			return
		case "help":
			printHelp()
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown command %q\n\nRun 'github-grid-editor --help' for usage.\n", os.Args[1])
			os.Exit(1)
		}
	}

	flag.Usage = printHelp

	username      := flag.String("user", "", "GitHub username to fetch and overlay contribution graph")
	flag.StringVar(username, "u", "", "Shorthand for --user")
	repoPath      := flag.String("path", "", "Path for the commit repo (omit to be prompted for current directory)")
	flag.StringVar(repoPath, "p", "", "Shorthand for --path")
	gitNameFlag   := flag.String("git-name", "", "Git author name for commits (default: from ~/.gitconfig)")
	gitEmailFlag  := flag.String("git-email", "", "Git author email for commits (default: from ~/.gitconfig)")
	randomizeFlag := flag.Bool("randomize", false, "Assign random commit counts to all non-excluded days")
	minFlag       := flag.Int("min", 1, "Minimum commits per day (used with --randomize)")
	maxFlag       := flag.Int("max", 50, "Maximum commits per day (used with --randomize)")
	excludeDays   := flag.String("exclude-days", "", "Days to skip: sun,mon,tue,wed,thu,fri,sat or weekend/weekday")
	excludeMonths := flag.String("exclude-months", "", "Months to skip: jan,feb,…,dec")
	setDate       := flag.String("set-date", "", "Set exact counts: YYYY-MM-DD=N[,YYYY-MM-DD=N,…]")
	setCells      := flag.String("set-cells", "", "Set commit counts by flat cell index: idx:count[,idx:count,…]  (idx = col*7+row)")
	generateFlag        := flag.Bool("generate", false, "Generate commits after applying operations")
	showDashboardFlag   := flag.Bool("show-final-dashboard", false, "Print the contribution grid that would be generated and exit")
	pushFlag            := flag.Bool("push", false, "Push to GitHub after generating (adds remote origin if missing)")
	skillsFlag          := flag.Bool("skills", false, "Print JSON skills manifest and exit")
	yearFlag            := flag.Int("year", 0, "Target calendar year for the contribution graph (default: rolling 52-week window)")
	noPromptFlag        := flag.Bool("no-prompt", false, "Suppress all interactive prompts; intended for AI agents and CI — uses sensible defaults or fails with a clear error")
	headlessFlag        := flag.Bool("headless", false, "Run without opening the TUI")

	flag.Parse()

	// Resolve git identity: flags take precedence, fall back to global ~/.gitconfig.
	globalName, globalEmail := commits.ReadGlobalGitConfig()
	gitName := *gitNameFlag
	if gitName == "" {
		gitName = globalName
	}
	gitEmail := *gitEmailFlag
	if gitEmail == "" {
		gitEmail = globalEmail
	}

	// Validate and confirm git identity before doing anything else.
	if gitName == "" && gitEmail == "" {
		fmt.Fprintf(os.Stderr, "Error: git author identity is not configured.\n\n")
		fmt.Fprintf(os.Stderr, "Set it in your global git config:\n")
		fmt.Fprintf(os.Stderr, "  git config --global user.name  \"Your Name\"\n")
		fmt.Fprintf(os.Stderr, "  git config --global user.email \"you@example.com\"\n\n")
		fmt.Fprintf(os.Stderr, "Or pass it directly:\n")
		fmt.Fprintf(os.Stderr, "  github-grid-editor --git-name \"Your Name\" --git-email \"you@example.com\"\n")
		os.Exit(1)
	}
	if *skillsFlag {
		agent.PrintSkillsJSON()
		return
	}

	if *yearFlag != 0 {
		currentYear := time.Now().Year()
		if *yearFlag < 2005 || *yearFlag > currentYear {
			fmt.Fprintf(os.Stderr, "Error: --year must be between 2005 and %d\n", currentYear)
			os.Exit(1)
		}
	}

	// ── Resolve repo path ─────────────────────────────────────────────────────
	rp := *repoPath
	if rp == "" {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: could not determine current directory: %v\n", err)
			os.Exit(1)
		}
		if *noPromptFlag {
			rp = cwd
		} else {
			yes, err := prompt.YesNo("Use current directory as commit repo?", cwd)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			if !yes {
				provide, err := prompt.YesNo("Provide a custom repo path?", "you can also pass -p, --path <dir> next time")
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: %v\n", err)
					os.Exit(1)
				}
				if !provide {
					os.Exit(0)
				}
				path, ok, err := prompt.Input("Repo path:")
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: %v\n", err)
					os.Exit(1)
				}
				if !ok || path == "" {
					os.Exit(0)
				}
				rp = path
			} else {
				rp = cwd
			}
		}
	}

	// ── Guard: reject repos that already have commits ─────────────────────────
	if commits.HasExistingCommits(rp) {
		fmt.Fprintf(os.Stderr, "Error: the repository at %q already has commits.\n", rp)
		fmt.Fprintf(os.Stderr, "github-grid-editor only writes to empty (or new) repos to avoid inconsistencies.\n")
		fmt.Fprintf(os.Stderr, "Please provide a path to an empty or non-existent directory.\n")
		os.Exit(1)
	}

	// ── Confirm git identity (once per repo) ──────────────────────────────────
	if *gitNameFlag == "" && *gitEmailFlag == "" && !commits.IsIdentityACKed(rp, gitName, gitEmail) {
		// Identity came from global gitconfig and has not been confirmed for this repo.
		if *noPromptFlag {
			// Silently accept global gitconfig identity.
			if err := commits.AckIdentity(rp, gitName, gitEmail); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not save identity confirmation: %v\n", err)
			}
		} else {
			yes, err := prompt.YesNo("Use git identity from ~/.gitconfig?", gitName+" <"+gitEmail+">")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			if !yes {
				name, ok, err := prompt.Input("Git author name:")
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: %v\n", err)
					os.Exit(1)
				}
				if !ok || name == "" {
					os.Exit(0)
				}
				email, ok, err := prompt.Input("Git author email:")
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: %v\n", err)
					os.Exit(1)
				}
				if !ok || email == "" {
					os.Exit(0)
				}
				gitName = name
				gitEmail = email
			}
			if err := commits.AckIdentity(rp, gitName, gitEmail); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not save identity confirmation: %v\n", err)
			}
		}
	}

	// ── Detect headless mode early (needed to gate interactive prompts) ──────
	// Only flags that are incompatible with the TUI, or that explicitly opt out,
	// trigger headless mode. Operation flags (--set-cells, --randomize, etc.) are
	// applied to the grid before the TUI opens instead.
	isHeadless := *headlessFlag || *generateFlag || *showDashboardFlag || *pushFlag

	// ── Optionally load remote GitHub grid ───────────────────────────────────
	if *username == "" && !isHeadless && !*noPromptFlag {
		load, err := prompt.YesNo("Load GitHub contribution graph as baseline?", "skip to start with a blank grid")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if load {
			name, ok, err := prompt.Input("GitHub username:")
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			if ok && name != "" {
				*username = name
			}
		}
	}

	// ── Build the grid ────────────────────────────────────────────────────────
	var g *grid.Grid
	if *username != "" {
		fmt.Fprintf(os.Stderr, "Fetching contributions for %s...\n", *username)
		counts, err := scraper.FetchContributions(*username, *yearFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not fetch contributions: %v\n", err)
			fmt.Fprintf(os.Stderr, "Falling back to blank grid.\n")
			g = grid.NewBlankGridForYear(*yearFlag)
		} else {
			levels := scraper.ComputeLevels(counts)
			g = grid.NewGridFromCellsForYear(levels, counts, *yearFlag)
			fmt.Fprintf(os.Stderr, "Loaded %d contribution days.\n", len(counts))
		}
	} else {
		g = grid.NewBlankGridForYear(*yearFlag)
	}

	// ── Headless mode ─────────────────────────────────────────────────────────
	if isHeadless {
		fmt.Println("Running in headless mode.")
		flags := agent.Flags{
			GitName:            gitName,
			GitEmail:           gitEmail,
			Randomize:          *randomizeFlag,
			Min:                *minFlag,
			Max:                *maxFlag,
			ExcludeDays:        *excludeDays,
			ExcludeMonths:      *excludeMonths,
			SetDates:           *setDate,
			SetCells:           *setCells,
			Generate:           *generateFlag,
			ShowFinalDashboard: *showDashboardFlag,
			Push:               *pushFlag,
			NoPrompt:           *noPromptFlag,
		}
		if err := agent.Run(g, rp, flags); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// ── Apply operation flags to the grid before opening TUI ─────────────────
	if *randomizeFlag || *excludeDays != "" || *excludeMonths != "" ||
		*setDate != "" || *setCells != "" {
		opFlags := agent.Flags{
			Randomize:     *randomizeFlag,
			Min:           *minFlag,
			Max:           *maxFlag,
			ExcludeDays:   *excludeDays,
			ExcludeMonths: *excludeMonths,
			SetDates:      *setDate,
			SetCells:      *setCells,
		}
		if err := agent.ApplyOperations(g, opFlags); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}

	// ── Interactive TUI mode (default) ────────────────────────────────────────
	m := tui.NewModel(g, rp, *username, gitName, gitEmail, *yearFlag)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if fm, ok := finalModel.(tui.Model); ok && fm.Committed() {
		fmt.Printf("\nCommit repo: %s\n", rp)
		fmt.Printf("To push:     cd %q && git remote add origin <your-repo-url> && git push -u origin main\n", rp)
	}
}
