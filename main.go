package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sadx/github-grid-editor/internal/agent"
	"github.com/sadx/github-grid-editor/internal/commits"
	"github.com/sadx/github-grid-editor/internal/grid"
	"github.com/sadx/github-grid-editor/internal/prompt"
	"github.com/sadx/github-grid-editor/internal/scraper"
	"github.com/sadx/github-grid-editor/internal/tui"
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
		{"-user", "<username>", "GitHub username — pre-loads their contribution graph as a baseline", ""},
		{"--path", "<dir>", "Git repository where commits are written (omit to be prompted for current directory)", ""},
		{"--git-name", "<name>", "Git author name for commits", "from ~/.gitconfig"},
		{"--git-email", "<email>", "Git author email for commits", "from ~/.gitconfig"},
	}))
	sb.WriteString("\n")

	sb.WriteString(helpSectionStyle.Render("OPERATIONS") + "\n")
	sb.WriteString(helpDimStyle.Render("  Applied in order: exclusions → randomize → set-date") + "\n")
	sb.WriteString("\n")
	opEntries := []flagEntry{
		{"--exclude-days", "<days>", "Skip days: sun mon tue wed thu fri sat  (or: weekend, weekday)", ""},
		{"--exclude-months", "<months>", "Skip months: jan feb mar apr may jun jul aug sep oct nov dec", ""},
		{"--randomize", "", "Assign random commit counts to all non-excluded days", ""},
		{"--min", "<n>", "Minimum commits per day  (used with --randomize)", "1"},
		{"--max", "<n>", "Maximum commits per day  (used with --randomize)", "50"},
		{"--set-date", "<spec>", "Exact counts: YYYY-MM-DD=N[,YYYY-MM-DD=N,…]", ""},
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
		{"--dry-run", "", "Preview without writing any commits", ""},
		{"--show-final-dashboard", "", "Print the contribution grid that would be generated", ""},
		{"--push", "", "Push to GitHub after generating (prompts for remote URL if not set)", ""},
	}))
	sb.WriteString("\n")

	sb.WriteString(renderSection("META", []flagEntry{
		{"--help", "", "Show this help page", ""},
		{"--skills", "", "Print JSON skills manifest and exit", ""},
	}))
	sb.WriteString("\n")

	sb.WriteString(helpSectionStyle.Render("EXAMPLES") + "\n")
	examples := []struct{ comment, cmd string }{
		{"Interactive TUI", "github-grid-editor"},
		{"Random commits, no weekends", "github-grid-editor --randomize --exclude-days weekend --generate"},
		{"Preview before generating", "github-grid-editor --randomize --min 5 --max 20 --exclude-days weekend --dry-run"},
		{"Load user data, then boost", "github-grid-editor -user octocat --randomize --min 1 --max 10 --generate"},
		{"Skip December and weekends", "github-grid-editor --randomize --exclude-days weekend --exclude-months dec --generate"},
		{"Pin specific dates to zero", "github-grid-editor --set-date 2025-12-25=0,2026-01-01=0 --generate"},
		{"Print JSON skills manifest", "github-grid-editor --skills"},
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
		default:
			fmt.Fprintf(os.Stderr, "unknown command %q\n\nRun 'github-grid-editor --help' for usage.\n", os.Args[1])
			os.Exit(1)
		}
	}

	flag.Usage = printHelp

	username      := flag.String("user", "", "GitHub username to fetch and overlay contribution graph")
	repoPath      := flag.String("path", "", "Path for the commit repo (omit to be prompted for current directory)")
	gitNameFlag   := flag.String("git-name", "", "Git author name for commits (default: from ~/.gitconfig)")
	gitEmailFlag  := flag.String("git-email", "", "Git author email for commits (default: from ~/.gitconfig)")
	randomizeFlag := flag.Bool("randomize", false, "Assign random commit counts to all non-excluded days")
	minFlag       := flag.Int("min", 1, "Minimum commits per day (used with --randomize)")
	maxFlag       := flag.Int("max", 50, "Maximum commits per day (used with --randomize)")
	excludeDays   := flag.String("exclude-days", "", "Days to skip: sun,mon,tue,wed,thu,fri,sat or weekend/weekday")
	excludeMonths := flag.String("exclude-months", "", "Months to skip: jan,feb,…,dec")
	setDate       := flag.String("set-date", "", "Set exact counts: YYYY-MM-DD=N[,YYYY-MM-DD=N,…]")
	generateFlag        := flag.Bool("generate", false, "Generate commits after applying operations")
	dryRunFlag          := flag.Bool("dry-run", false, "Preview operations without writing commits")
	showDashboardFlag   := flag.Bool("show-final-dashboard", false, "Print the contribution grid that would be generated and exit")
	pushFlag            := flag.Bool("push", false, "Push to GitHub after generating (adds remote origin if missing)")
	skillsFlag          := flag.Bool("skills", false, "Print JSON skills manifest and exit")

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

	// ── Resolve repo path ─────────────────────────────────────────────────────
	rp := *repoPath
	if rp == "" {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: could not determine current directory: %v\n", err)
			os.Exit(1)
		}
		yes, err := prompt.YesNo("Use current directory as commit repo?", cwd)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if !yes {
			fmt.Println("Use --path <dir> to specify the repo location.")
			os.Exit(0)
		}
		rp = cwd
	}

	// ── Confirm git identity (once per repo) ──────────────────────────────────
	if *gitNameFlag == "" && *gitEmailFlag == "" && !commits.IsIdentityACKed(rp, gitName, gitEmail) {
		// Identity came from global gitconfig and has not been confirmed for this repo.
		fmt.Fprintf(os.Stderr, "Using git identity from ~/.gitconfig:\n")
		fmt.Fprintf(os.Stderr, "  Name:  %s\n", gitName)
		fmt.Fprintf(os.Stderr, "  Email: %s\n\n", gitEmail)
		fmt.Fprintf(os.Stderr, "To set explicitly: --git-name \"...\" --git-email \"...\"\n\n")
		fmt.Fprintf(os.Stderr, "Continue? [y/N] ")
		var answer string
		fmt.Scanln(&answer)
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" && answer != "yes" {
			os.Exit(0)
		}
		if err := commits.AckIdentity(rp, gitName, gitEmail); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not save identity confirmation: %v\n", err)
		}
	}

	// ── Build the grid ────────────────────────────────────────────────────────
	var g *grid.Grid
	if *username != "" {
		fmt.Fprintf(os.Stderr, "Fetching contributions for %s...\n", *username)
		counts, err := scraper.FetchContributions(*username)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not fetch contributions: %v\n", err)
			fmt.Fprintf(os.Stderr, "Falling back to blank grid.\n")
			g = grid.NewBlankGrid()
		} else {
			levels := scraper.ComputeLevels(counts)
			g = grid.NewGridFromCells(levels, counts)
			fmt.Fprintf(os.Stderr, "Loaded %d contribution days.\n", len(counts))
		}
	} else {
		g = grid.NewBlankGrid()
	}

	// ── Headless mode ─────────────────────────────────────────────────────────
	isHeadless := *generateFlag || *dryRunFlag || *randomizeFlag ||
		*excludeDays != "" || *excludeMonths != "" || *setDate != "" || *showDashboardFlag || *pushFlag

	if isHeadless {
		flags := agent.Flags{
			GitName:            gitName,
			GitEmail:           gitEmail,
			Randomize:          *randomizeFlag,
			Min:                *minFlag,
			Max:                *maxFlag,
			ExcludeDays:        *excludeDays,
			ExcludeMonths:      *excludeMonths,
			SetDates:           *setDate,
			Generate:           *generateFlag,
			DryRun:             *dryRunFlag,
			ShowFinalDashboard: *showDashboardFlag,
			Push:               *pushFlag,
		}
		if err := agent.Run(g, rp, flags); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// ── Interactive TUI mode (default) ────────────────────────────────────────
	m := tui.NewModel(g, rp, *username, gitName, gitEmail)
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
