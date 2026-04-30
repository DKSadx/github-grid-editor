package agent

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/DKSadx/github-grid-editor/internal/grid"
)

func makeInitializedRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s: %v", args, out, err)
		}
	}
	run("init")
	run("config", "user.name", "Test")
	run("config", "user.email", "test@test.com")
	return dir
}

// TestRun_NoPrompt_Push_NoRemote_Errors verifies that when NoPrompt is set and
// --push is requested but no remote origin is configured, Run returns an error
// describing the missing remote rather than hanging on stdin.
func TestRun_NoPrompt_Push_NoRemote_Errors(t *testing.T) {
	dir := makeInitializedRepo(t)
	g := grid.NewBlankGrid()
	g.CellAt(0, 0).CommitCount = 1

	err := Run(g, dir, Flags{
		GitName:  "Test",
		GitEmail: "test@test.com",
		Generate: true,
		Push:     true,
		NoPrompt: true,
	})
	if err == nil {
		t.Fatal("Run with NoPrompt=true, Push=true, no remote: got nil error, want error")
	}
	if !strings.Contains(err.Error(), "no remote origin") {
		t.Errorf("error = %q; want it to mention 'no remote origin'", err.Error())
	}
}

// ── applyExcludeDays ──────────────────────────────────────────────────────

func TestApplyExcludeDays_Weekend(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applyExcludeDays(g, "weekend"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !g.ExcludedDays[0] {
		t.Error("ExcludedDays[0] (Sunday) = false, want true")
	}
	if !g.ExcludedDays[6] {
		t.Error("ExcludedDays[6] (Saturday) = false, want true")
	}
	for i := 1; i <= 5; i++ {
		if g.ExcludedDays[i] {
			t.Errorf("ExcludedDays[%d] (weekday) = true, want false", i)
		}
	}
}

func TestApplyExcludeDays_Weekday(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applyExcludeDays(g, "weekday"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i := 1; i <= 5; i++ {
		if !g.ExcludedDays[i] {
			t.Errorf("ExcludedDays[%d] = false, want true (weekday)", i)
		}
	}
	if g.ExcludedDays[0] || g.ExcludedDays[6] {
		t.Error("weekend should not be excluded when token is 'weekday'")
	}
}

func TestApplyExcludeDays_IndividualTokens(t *testing.T) {
	cases := []struct {
		token string
		idx   int
	}{
		{"mon", 1},
		{"tuesday", 2},
		{"wed", 3},
		{"thu", 4},
		{"fri", 5},
		{"sat", 6},
		{"sunday", 0},
	}
	for _, tc := range cases {
		g := grid.NewBlankGrid()
		if err := applyExcludeDays(g, tc.token); err != nil {
			t.Errorf("token %q: unexpected error: %v", tc.token, err)
			continue
		}
		if !g.ExcludedDays[tc.idx] {
			t.Errorf("token %q: ExcludedDays[%d] = false, want true", tc.token, tc.idx)
		}
	}
}

func TestApplyExcludeDays_MultipleTokens(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applyExcludeDays(g, "mon,fri"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !g.ExcludedDays[1] {
		t.Error("Monday should be excluded")
	}
	if !g.ExcludedDays[5] {
		t.Error("Friday should be excluded")
	}
}

func TestApplyExcludeDays_InvalidToken(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applyExcludeDays(g, "notaday"); err == nil {
		t.Fatal("expected error for invalid token, got nil")
	}
}

// ── applyExcludeMonths ────────────────────────────────────────────────────

func TestApplyExcludeMonths_ValidTokens(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applyExcludeMonths(g, "jan,december"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !g.ExcludedMonths[0] {
		t.Error("ExcludedMonths[0] (January) = false, want true")
	}
	if !g.ExcludedMonths[11] {
		t.Error("ExcludedMonths[11] (December) = false, want true")
	}
}

func TestApplyExcludeMonths_AllAbbreviations(t *testing.T) {
	tokens := []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
	for i, tok := range tokens {
		g := grid.NewBlankGrid()
		if err := applyExcludeMonths(g, tok); err != nil {
			t.Errorf("token %q: unexpected error: %v", tok, err)
			continue
		}
		if !g.ExcludedMonths[i] {
			t.Errorf("token %q: ExcludedMonths[%d] = false, want true", tok, i)
		}
	}
}

func TestApplyExcludeMonths_InvalidToken(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applyExcludeMonths(g, "notamonth"); err == nil {
		t.Fatal("expected error for invalid token, got nil")
	}
}

// ── applySetDate ──────────────────────────────────────────────────────────

func TestApplySetDate_Valid(t *testing.T) {
	g := grid.NewBlankGrid()
	c := g.CellAt(0, 5)
	if c == nil {
		t.Fatal("CellAt(0,5) = nil, cannot build spec")
	}
	spec := c.Date.Format("2006-01-02") + "=7"
	if err := applySetDate(g, spec); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.CommitCount != 7 {
		t.Errorf("CommitCount = %d, want 7", c.CommitCount)
	}
}

func TestApplySetDate_OutOfRange(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applySetDate(g, "1990-01-01=5"); err == nil {
		t.Fatal("expected error for date outside grid range, got nil")
	}
}

func TestApplySetDate_YearModeRejectsPaddingDate(t *testing.T) {
	g := grid.NewBlankGridForYear(2025)
	for col := 0; col < g.NumCols; col++ {
		for row := 0; row < grid.Rows; row++ {
			c := g.CellAt(row, col)
			if c != nil && c.Date.Year() != 2025 {
				spec := c.Date.Format("2006-01-02") + "=5"
				if err := applySetDate(g, spec); err == nil {
					t.Fatalf("expected padding date %s to be rejected", c.Date.Format("2006-01-02"))
				}
				return
			}
		}
	}
	t.Fatal("no padding cell found")
}

func TestApplySetDate_MissingEquals(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applySetDate(g, "2024-01-01"); err == nil {
		t.Fatal("expected error for missing '=', got nil")
	}
}

func TestApplySetDate_InvalidCount(t *testing.T) {
	g := grid.NewBlankGrid()
	c := g.CellAt(0, 5)
	spec := c.Date.Format("2006-01-02") + "=notanumber"
	if err := applySetDate(g, spec); err == nil {
		t.Fatal("expected error for non-integer count, got nil")
	}
}

func TestApplySetDate_NegativeCount(t *testing.T) {
	g := grid.NewBlankGrid()
	c := g.CellAt(0, 5)
	spec := c.Date.Format("2006-01-02") + "=-1"
	if err := applySetDate(g, spec); err == nil {
		t.Fatal("expected error for negative count, got nil")
	}
}

// ── applySetCells ─────────────────────────────────────────────────────────

func TestApplySetCells_SingleCell(t *testing.T) {
	g := grid.NewBlankGrid()
	// idx=7 → col=1, row=0
	if err := applySetCells(g, "7:15"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g.Cells[0][1].CommitCount != 15 {
		t.Errorf("Cells[0][1].CommitCount = %d, want 15", g.Cells[0][1].CommitCount)
	}
}

func TestApplySetCells_MultipleCells(t *testing.T) {
	g := grid.NewBlankGrid()
	// idx=0 → col=0,row=0 ; idx=1 → col=0,row=1
	if err := applySetCells(g, "0:5,1:10"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g.Cells[0][0].CommitCount != 5 {
		t.Errorf("Cells[0][0].CommitCount = %d, want 5", g.Cells[0][0].CommitCount)
	}
	if g.Cells[1][0].CommitCount != 10 {
		t.Errorf("Cells[1][0].CommitCount = %d, want 10", g.Cells[1][0].CommitCount)
	}
}

func TestApplySetCells_OutOfRangeSkipped(t *testing.T) {
	g := grid.NewBlankGrid()
	// idx=99999 → col way beyond NumCols, should be silently skipped
	if err := applySetCells(g, "99999:30"); err != nil {
		t.Fatalf("expected no error for out-of-range index, got: %v", err)
	}
}

func TestApplySetCells_ZeroCount(t *testing.T) {
	g := grid.NewBlankGrid()
	g.Cells[0][0].CommitCount = 10 // pre-set
	if err := applySetCells(g, "0:0"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g.Cells[0][0].CommitCount != 0 {
		t.Errorf("Cells[0][0].CommitCount = %d, want 0", g.Cells[0][0].CommitCount)
	}
}

func TestApplyRandomize_YearModeIncludesFutureDates(t *testing.T) {
	year := time.Now().UTC().Year() + 1
	g := grid.NewBlankGridForYear(year)
	applyRandomize(g, 2, 2)

	var foundActive bool
	for col := 0; col < g.NumCols; col++ {
		for row := 0; row < grid.Rows; row++ {
			c := g.CellAt(row, col)
			if c == nil {
				continue
			}
			if c.Date.Year() == year {
				foundActive = true
				if c.CommitCount != 2 {
					t.Fatalf("in-year cell %s CommitCount = %d, want 2", c.Date.Format("2006-01-02"), c.CommitCount)
				}
			} else if c.CommitCount != 0 {
				t.Fatalf("padding cell %s CommitCount = %d, want 0", c.Date.Format("2006-01-02"), c.CommitCount)
			}
		}
	}
	if !foundActive {
		t.Fatal("no in-year cells found")
	}
}

func TestApplySetCells_MissingColon(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applySetCells(g, "7"); err == nil {
		t.Fatal("expected error for missing ':', got nil")
	}
}

func TestApplySetCells_InvalidIndex(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applySetCells(g, "abc:10"); err == nil {
		t.Fatal("expected error for non-integer index, got nil")
	}
}

func TestApplySetCells_NegativeIndex(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applySetCells(g, "-1:10"); err == nil {
		t.Fatal("expected error for negative index, got nil")
	}
}

func TestApplySetCells_InvalidCount(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applySetCells(g, "7:abc"); err == nil {
		t.Fatal("expected error for non-integer count, got nil")
	}
}

func TestApplySetCells_NegativeCount(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applySetCells(g, "7:-5"); err == nil {
		t.Fatal("expected error for negative count, got nil")
	}
}

func TestApplySetCells_EmptySpec(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applySetCells(g, ""); err != nil {
		t.Fatalf("empty spec should be a no-op, got error: %v", err)
	}
}

func TestApplySetCells_SpacesAroundTokens(t *testing.T) {
	g := grid.NewBlankGrid()
	if err := applySetCells(g, " 7 : 15 , 14 : 30 "); err != nil {
		t.Fatalf("unexpected error with surrounding spaces: %v", err)
	}
	if g.Cells[0][1].CommitCount != 15 {
		t.Errorf("Cells[0][1].CommitCount = %d, want 15", g.Cells[0][1].CommitCount)
	}
	if g.Cells[0][2].CommitCount != 30 {
		t.Errorf("Cells[0][2].CommitCount = %d, want 30", g.Cells[0][2].CommitCount)
	}
}
