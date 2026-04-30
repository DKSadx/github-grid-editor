package agent

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/DKSadx/github-grid-editor/internal/commits"
	"github.com/DKSadx/github-grid-editor/internal/grid"
	"github.com/DKSadx/github-grid-editor/internal/tui"
)

// Flags holds the parsed CLI options for headless/agentic mode.
type Flags struct {
	GitName            string
	GitEmail           string
	Randomize          bool
	Min                int
	Max                int
	ExcludeDays        string // comma-separated: "sat,sun" or "weekend"
	ExcludeMonths      string // comma-separated: "dec,jan"
	SetDates           string // comma-separated "YYYY-MM-DD=N" specs
	SetCells           string // comma-separated "idx:count" pairs, idx = col*7+row
	Generate           bool
	ShowFinalDashboard bool
	Push               bool
	NoPrompt           bool
}

// ApplyOperations applies the grid-mutating operations from flags to g in the
// canonical order: exclusions → randomize → set-date → set-cells.
// It does not generate commits, push, or print anything.
func ApplyOperations(g *grid.Grid, flags Flags) error {
	if flags.ExcludeDays != "" {
		if err := applyExcludeDays(g, flags.ExcludeDays); err != nil {
			return fmt.Errorf("--exclude-days: %w", err)
		}
	}
	if flags.ExcludeMonths != "" {
		if err := applyExcludeMonths(g, flags.ExcludeMonths); err != nil {
			return fmt.Errorf("--exclude-months: %w", err)
		}
	}
	if flags.Randomize {
		mn, mx := flags.Min, flags.Max
		if mn <= 0 {
			mn = 1
		}
		if mx < mn {
			mx = mn + 49
		}
		applyRandomize(g, mn, mx)
	}
	if flags.SetDates != "" {
		for _, spec := range strings.Split(flags.SetDates, ",") {
			spec = strings.TrimSpace(spec)
			if spec == "" {
				continue
			}
			if err := applySetDate(g, spec); err != nil {
				return fmt.Errorf("--set-date %q: %w", spec, err)
			}
		}
	}
	if flags.SetCells != "" {
		if err := applySetCells(g, flags.SetCells); err != nil {
			return fmt.Errorf("--set-cells: %w", err)
		}
	}
	return nil
}

// Run applies the flag-driven operations to g and optionally generates commits.
// Operations are applied in order: exclusions → randomize → date overrides → generate.
func Run(g *grid.Grid, repoPath string, flags Flags) error {
	// 1. Apply exclusions first so randomize respects them.
	if flags.ExcludeDays != "" {
		if err := applyExcludeDays(g, flags.ExcludeDays); err != nil {
			return fmt.Errorf("--exclude-days: %w", err)
		}
	}
	if flags.ExcludeMonths != "" {
		if err := applyExcludeMonths(g, flags.ExcludeMonths); err != nil {
			return fmt.Errorf("--exclude-months: %w", err)
		}
	}

	// 2. Randomize non-excluded active cells.
	if flags.Randomize {
		mn, mx := flags.Min, flags.Max
		if mn <= 0 {
			mn = 1
		}
		if mx < mn {
			mx = mn + 49
		}
		applyRandomize(g, mn, mx)
	}

	// 3. Per-date overrides (can override excluded cells deliberately).
	if flags.SetDates != "" {
		for _, spec := range strings.Split(flags.SetDates, ",") {
			spec = strings.TrimSpace(spec)
			if spec == "" {
				continue
			}
			if err := applySetDate(g, spec); err != nil {
				return fmt.Errorf("--set-date %q: %w", spec, err)
			}
		}
	}

	// 4. Per-cell overrides by flat index.
	if flags.SetCells != "" {
		if err := applySetCells(g, flags.SetCells); err != nil {
			return fmt.Errorf("--set-cells: %w", err)
		}
	}

	if flags.ShowFinalDashboard {
		lipgloss.DefaultRenderer().SetColorProfile(termenv.TrueColor)
		fmt.Print(tui.RenderGrid(g))
		fmt.Println()
	}

	painted := g.PaintedCells()

	if !flags.Generate {
		fmt.Printf("%d days with commits configured. Use --generate to write commits.\n", len(painted))
		return nil
	}

	if len(painted) == 0 {
		return fmt.Errorf("no cells to generate commits for — use --randomize or --set-date to set counts")
	}

	fmt.Printf("Generating commits for %d days in: %s\n", len(painted), repoPath)
	err := commits.Generate(repoPath, g, flags.GitName, flags.GitEmail, func(cur, total int) bool {
		fmt.Printf("\r  %d/%d days...", cur, total)
		return true
	})
	if err != nil {
		return err
	}
	fmt.Printf("\nDone!\n")
	if flags.Push {
		if err := commits.Push(repoPath, flags.NoPrompt); err != nil {
			return fmt.Errorf("push: %w", err)
		}
	} else {
		fmt.Printf("To push:\n  cd %q && git remote add origin <your-repo-url> && git push -u origin main\n", repoPath)
	}
	return nil
}

// applyExcludeDays marks days-of-week as excluded on the grid.
// Accepts comma-separated tokens: sun mon tue wed thu fri sat
// (or full names) plus the shortcuts "weekend" and "weekday".
func applyExcludeDays(g *grid.Grid, days string) error {
	dayIdx := map[string]int{
		"sun": 0, "sunday": 0,
		"mon": 1, "monday": 1,
		"tue": 2, "tuesday": 2,
		"wed": 3, "wednesday": 3,
		"thu": 4, "thursday": 4,
		"fri": 5, "friday": 5,
		"sat": 6, "saturday": 6,
	}
	for _, token := range strings.Split(strings.ToLower(days), ",") {
		token = strings.TrimSpace(token)
		switch token {
		case "weekend":
			g.ExcludedDays[0] = true // Sun
			g.ExcludedDays[6] = true // Sat
		case "weekday", "weekdays":
			for i := 1; i <= 5; i++ {
				g.ExcludedDays[i] = true
			}
		default:
			idx, ok := dayIdx[token]
			if !ok {
				return fmt.Errorf("unknown day %q — use: sun mon tue wed thu fri sat (or weekend/weekday)", token)
			}
			g.ExcludedDays[idx] = true
		}
	}
	return nil
}

// applyExcludeMonths marks months as excluded on the grid.
func applyExcludeMonths(g *grid.Grid, months string) error {
	monthIdx := map[string]int{
		"jan": 0, "january": 0,
		"feb": 1, "february": 1,
		"mar": 2, "march": 2,
		"apr": 3, "april": 3,
		"may": 4,
		"jun": 5, "june": 5,
		"jul": 6, "july": 6,
		"aug": 7, "august": 7,
		"sep": 8, "september": 8,
		"oct": 9, "october": 9,
		"nov": 10, "november": 10,
		"dec": 11, "december": 11,
	}
	for _, token := range strings.Split(strings.ToLower(months), ",") {
		token = strings.TrimSpace(token)
		idx, ok := monthIdx[token]
		if !ok {
			return fmt.Errorf("unknown month %q — use: jan feb mar apr may jun jul aug sep oct nov dec", token)
		}
		g.ExcludedMonths[idx] = true
	}
	return nil
}

// applyRandomize assigns random commit counts to all non-excluded active cells.
func applyRandomize(g *grid.Grid, min, max int) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	spread := max - min + 1
	for row := 0; row < grid.Rows; row++ {
		for col := 0; col < g.NumCols; col++ {
			if g.IsCellExcluded(row, col) {
				continue
			}
			c := g.CellAt(row, col)
			if c == nil || !g.IsActiveDate(c.Date) {
				continue
			}
			c.CommitCount = min + rng.Intn(spread)
		}
	}
}

// applySetDate parses "YYYY-MM-DD=N" and sets the commit count for that day.
func applySetDate(g *grid.Grid, spec string) error {
	parts := strings.SplitN(spec, "=", 2)
	if len(parts) != 2 {
		return fmt.Errorf("expected YYYY-MM-DD=COUNT format")
	}
	date, err := time.Parse("2006-01-02", strings.TrimSpace(parts[0]))
	if err != nil {
		return fmt.Errorf("invalid date: %w", err)
	}
	count, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || count < 0 {
		return fmt.Errorf("count must be a non-negative integer")
	}
	key := date.Format("2006-01-02")
	for row := 0; row < grid.Rows; row++ {
		for col := 0; col < g.NumCols; col++ {
			c := g.CellAt(row, col)
			if c != nil && g.IsActiveDate(c.Date) && c.Date.Format("2006-01-02") == key {
				c.CommitCount = count
				return nil
			}
		}
	}
	return fmt.Errorf("date %s is outside the grid's date range", key)
}

// applySetCells parses "idx:count,..." and sets CommitCount for each flat cell index.
// idx = col*7 + row (col 0 = oldest week, row 0 = Sunday).
// Out-of-range indices are silently skipped.
func applySetCells(g *grid.Grid, spec string) error {
	for _, pair := range strings.Split(spec, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		parts := strings.SplitN(pair, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid cell spec %q — expected idx:count format", pair)
		}
		idx, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil || idx < 0 {
			return fmt.Errorf("invalid cell index %q — must be a non-negative integer", strings.TrimSpace(parts[0]))
		}
		count, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil || count < 0 {
			return fmt.Errorf("invalid count %q — must be a non-negative integer", strings.TrimSpace(parts[1]))
		}
		row := idx % grid.Rows
		col := idx / grid.Rows
		if col >= g.NumCols {
			continue // silently skip out-of-range
		}
		g.Cells[row][col].CommitCount = count
	}
	return nil
}
