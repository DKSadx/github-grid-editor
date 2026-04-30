package grid_test

import (
	"testing"
	"time"

	"github.com/DKSadx/github-grid-editor/internal/grid"
)

// ── CellAt ────────────────────────────────────────────────────────────────

func TestCellAt_OutOfBounds(t *testing.T) {
	g := grid.NewBlankGrid()
	cases := [][2]int{
		{-1, 0}, {0, -1},
		{grid.Rows, 0}, {0, g.NumCols},
	}
	for _, c := range cases {
		if got := g.CellAt(c[0], c[1]); got != nil {
			t.Errorf("CellAt(%d,%d) = non-nil, want nil", c[0], c[1])
		}
	}
}

func TestCellAt_InBounds(t *testing.T) {
	g := grid.NewBlankGrid()
	c := g.CellAt(0, 0)
	if c == nil {
		t.Fatal("CellAt(0,0) = nil, want non-nil")
	}
}

// ── IsCellExcluded ────────────────────────────────────────────────────────

func TestIsCellExcluded_DayExclusion(t *testing.T) {
	g := grid.NewBlankGrid()
	g.ExcludedDays[6] = true // Saturday
	for col := range g.NumCols {
		if !g.IsCellExcluded(6, col) {
			t.Errorf("IsCellExcluded(6,%d) = false, want true (Saturday excluded)", col)
		}
	}
	// Sunday (row 0) must NOT be excluded
	for col := range g.NumCols {
		if g.IsCellExcluded(0, col) {
			t.Errorf("IsCellExcluded(0,%d) = true, want false (Sunday not excluded)", col)
			break
		}
	}
}

func TestIsCellExcluded_MonthExclusion(t *testing.T) {
	g := grid.NewBlankGrid()
	// Find a cell in January; skip if the current window has none.
	for row := range grid.Rows {
		for col := range g.NumCols {
			c := g.CellAt(row, col)
			if c != nil && c.Date.Month() == time.January {
				g.ExcludedMonths[0] = true
				if !g.IsCellExcluded(row, col) {
					t.Errorf("IsCellExcluded(%d,%d) for January cell = false, want true", row, col)
				}
				return
			}
		}
	}
	t.Skip("no January cells in current 52-week window")
}

func TestIsCellExcluded_NotExcluded(t *testing.T) {
	g := grid.NewBlankGrid()
	if g.IsCellExcluded(0, 0) {
		t.Error("IsCellExcluded(0,0) = true on blank grid, want false")
	}
}

// ── PaintedCells ──────────────────────────────────────────────────────────

func TestPaintedCells_BlankGridIsEmpty(t *testing.T) {
	g := grid.NewBlankGrid()
	if got := g.PaintedCells(); len(got) != 0 {
		t.Errorf("PaintedCells() len = %d, want 0 for blank grid", len(got))
	}
}

func TestPaintedCells_IncludesPastCellWithCommitCount(t *testing.T) {
	g := grid.NewBlankGrid()
	g.Cells[0][0].CommitCount = 5 // col 0 is ~52 weeks ago, always past
	painted := g.PaintedCells()
	if len(painted) == 0 {
		t.Fatal("PaintedCells() = empty, want at least one cell")
	}
	if painted[0].CommitCount != 5 {
		t.Errorf("painted cell CommitCount = %d, want 5", painted[0].CommitCount)
	}
}

func TestPaintedCells_ExcludesFutureDates(t *testing.T) {
	g := grid.NewBlankGrid()
	// Walk from the most recent column backward and find a future cell.
	for col := g.NumCols - 1; col >= 0; col-- {
		for row := range grid.Rows {
			c := g.CellAt(row, col)
			if c != nil && c.Date.After(time.Now().UTC()) {
				c.CommitCount = 5
				for _, p := range g.PaintedCells() {
					if p.Date.Equal(c.Date) {
						t.Errorf("future date %s was included in PaintedCells", c.Date.Format("2006-01-02"))
					}
				}
				return
			}
		}
	}
	t.Skip("no future cells in current 52-week window")
}

func TestPaintedCells_YearModeIncludesFutureDatesInSelectedYear(t *testing.T) {
	year := time.Now().UTC().Year() + 1
	g := grid.NewBlankGridForYear(year)
	for col := 0; col < g.NumCols; col++ {
		for row := 0; row < grid.Rows; row++ {
			c := g.CellAt(row, col)
			if c != nil && c.Date.Year() == year {
				c.CommitCount = 5
				painted := g.PaintedCells()
				if len(painted) == 0 {
					t.Fatal("PaintedCells() = empty, want future in-year cell included")
				}
				if !painted[0].Date.Equal(c.Date) {
					t.Fatalf("PaintedCells()[0].Date = %s, want %s", painted[0].Date.Format("2006-01-02"), c.Date.Format("2006-01-02"))
				}
				return
			}
		}
	}
	t.Fatal("no in-year cell found")
}

func TestPaintedCells_YearModeExcludesPaddingDates(t *testing.T) {
	g := grid.NewBlankGridForYear(2025)
	for col := 0; col < g.NumCols; col++ {
		for row := 0; row < grid.Rows; row++ {
			c := g.CellAt(row, col)
			if c != nil && c.Date.Year() != 2025 {
				c.CommitCount = 5
				if got := g.PaintedCells(); len(got) != 0 {
					t.Fatalf("PaintedCells() len = %d, want 0 for out-of-year padding", len(got))
				}
				return
			}
		}
	}
	t.Fatal("no padding cell found")
}

// ── LevelAt ───────────────────────────────────────────────────────────────

func TestLevelAt_EmptyGrid(t *testing.T) {
	g := grid.NewBlankGrid()
	if got := g.LevelAt(0, 0); got != 0 {
		t.Errorf("LevelAt(0,0) on empty grid = %d, want 0", got)
	}
}

func TestLevelAt_SinglePaintedCellIsLevel4(t *testing.T) {
	g := grid.NewBlankGrid()
	g.Cells[0][0].CommitCount = 5
	if got := g.LevelAt(0, 0); got != 4 {
		t.Errorf("LevelAt(0,0) for only cell = %d, want 4", got)
	}
}

func TestLevelAt_QuartileBucketing(t *testing.T) {
	g := grid.NewBlankGrid()
	g.Cells[0][0].CommitCount = 1
	g.Cells[1][0].CommitCount = 2
	g.Cells[2][0].CommitCount = 3
	g.Cells[3][0].CommitCount = 4

	l1 := g.LevelAt(0, 0)
	l4 := g.LevelAt(3, 0)

	if l1 >= l4 {
		t.Errorf("level for count=1 (%d) should be < level for count=4 (%d)", l1, l4)
	}
	if l4 != 4 {
		t.Errorf("LevelAt for max count = %d, want 4", l4)
	}
}

func TestLevelAt_PixelArtPaletteMapsToFourLevels(t *testing.T) {
	g := grid.NewBlankGrid()
	g.Cells[0][0].CommitCount = 5
	g.Cells[1][0].CommitCount = 15
	g.Cells[2][0].CommitCount = 30
	g.Cells[3][0].CommitCount = 50

	if got := g.LevelAt(0, 0); got != 1 {
		t.Errorf("LevelAt(0,0) for count=5 = %d, want 1", got)
	}
	if got := g.LevelAt(1, 0); got != 2 {
		t.Errorf("LevelAt(1,0) for count=15 = %d, want 2", got)
	}
	if got := g.LevelAt(2, 0); got != 3 {
		t.Errorf("LevelAt(2,0) for count=30 = %d, want 3", got)
	}
	if got := g.LevelAt(3, 0); got != 4 {
		t.Errorf("LevelAt(3,0) for count=50 = %d, want 4", got)
	}
}

// ── IncrementCommitCount / DecrementCommitCount ───────────────────────────

func TestIncrementCommitCount(t *testing.T) {
	g := grid.NewBlankGrid()
	g.IncrementCommitCount(0, 0)
	if g.Cells[0][0].CommitCount != 1 {
		t.Errorf("CommitCount = %d, want 1 after increment", g.Cells[0][0].CommitCount)
	}
}

func TestDecrementCommitCount_ReducesByOne(t *testing.T) {
	g := grid.NewBlankGrid()
	g.Cells[0][0].CommitCount = 3
	g.DecrementCommitCount(0, 0)
	if g.Cells[0][0].CommitCount != 2 {
		t.Errorf("CommitCount = %d, want 2 after decrement", g.Cells[0][0].CommitCount)
	}
}

func TestDecrementCommitCount_FloorsAtZero(t *testing.T) {
	g := grid.NewBlankGrid()
	g.DecrementCommitCount(0, 0) // already 0
	if g.Cells[0][0].CommitCount != 0 {
		t.Errorf("CommitCount = %d, want 0 after decrement at floor", g.Cells[0][0].CommitCount)
	}
}

func TestDecrementCommitCount_NilCellDoesNotPanic(t *testing.T) {
	g := grid.NewBlankGrid()
	g.DecrementCommitCount(-1, 0)
	g.DecrementCommitCount(0, -1)
	g.DecrementCommitCount(grid.Rows, 0)
}

// ── NewBlankGridForYear ───────────────────────────────────────────────────

func TestNewBlankGridForYear_StartDateIsSunday(t *testing.T) {
	g := grid.NewBlankGridForYear(2024)
	if g.StartDate.Weekday() != time.Sunday {
		t.Errorf("StartDate weekday = %v, want Sunday", g.StartDate.Weekday())
	}
}

func TestNewBlankGridForYear_StartDateOnOrBeforeJan1(t *testing.T) {
	g := grid.NewBlankGridForYear(2024)
	jan1 := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	if g.StartDate.After(jan1) {
		t.Errorf("StartDate %v is after Jan 1 2024 %v", g.StartDate, jan1)
	}
}

func TestNewBlankGridForYear_NumColsInRange(t *testing.T) {
	g := grid.NewBlankGridForYear(2024)
	if g.NumCols < 52 || g.NumCols > grid.MaxCols {
		t.Errorf("NumCols = %d, want 52–%d", g.NumCols, grid.MaxCols)
	}
}

func TestNewBlankGridForYear_Dec31Included(t *testing.T) {
	g := grid.NewBlankGridForYear(2024)
	dec31 := time.Date(2024, time.December, 31, 0, 0, 0, 0, time.UTC)
	found := false
	for row := range grid.Rows {
		for col := range g.NumCols {
			c := g.CellAt(row, col)
			if c != nil && c.Date.Equal(dec31) {
				found = true
			}
		}
	}
	if !found {
		t.Error("Dec 31 2024 not found in grid")
	}
}

func TestNewBlankGridForYear_ZeroPreservesExistingBehavior(t *testing.T) {
	g0 := grid.NewBlankGrid()
	gY := grid.NewBlankGridForYear(0)
	if g0.NumCols != gY.NumCols {
		t.Errorf("year=0 NumCols = %d, NewBlankGrid NumCols = %d", gY.NumCols, g0.NumCols)
	}
	if !g0.StartDate.Equal(gY.StartDate) {
		t.Errorf("year=0 StartDate = %v, NewBlankGrid StartDate = %v", gY.StartDate, g0.StartDate)
	}
}

func TestNewBlankGridForYear_TracksSelectedYear(t *testing.T) {
	g := grid.NewBlankGridForYear(2025)
	if g.Year != 2025 {
		t.Errorf("Year = %d, want 2025", g.Year)
	}
}

// ── ClearAllCommits ───────────────────────────────────────────────────────

func TestClearAllCommits(t *testing.T) {
	g := grid.NewBlankGrid()
	g.Cells[0][0].CommitCount = 5
	g.Cells[3][10].CommitCount = 3
	g.ClearAllCommits()
	for row := range grid.Rows {
		for col := range g.NumCols {
			if g.Cells[row][col].CommitCount != 0 {
				t.Errorf("Cells[%d][%d].CommitCount = %d, want 0", row, col, g.Cells[row][col].CommitCount)
			}
		}
	}
}

// ── MonthLabel ────────────────────────────────────────────────────────────

func TestMonthLabel_ColumnZeroAlwaysLabeled(t *testing.T) {
	g := grid.NewBlankGrid()
	if label := g.MonthLabel(0); label == "" {
		t.Error("MonthLabel(0) = empty, want non-empty")
	}
}

func TestMonthLabel_SameMonthRunOnlyFirstLabeled(t *testing.T) {
	g := grid.NewBlankGrid()
	for col := 1; col < g.NumCols; col++ {
		prev := g.StartDate.AddDate(0, 0, (col-1)*7)
		curr := g.StartDate.AddDate(0, 0, col*7)
		if prev.Month() == curr.Month() {
			if label := g.MonthLabel(col); label != "" {
				t.Errorf("MonthLabel(%d) = %q, want empty for same-month column", col, label)
			}
			return
		}
	}
}

func TestMonthLabel_BoundaryShowsNewMonth(t *testing.T) {
	g := grid.NewBlankGrid()
	for col := 1; col < g.NumCols; col++ {
		prev := g.StartDate.AddDate(0, 0, (col-1)*7)
		curr := g.StartDate.AddDate(0, 0, col*7)
		if prev.Month() != curr.Month() {
			want := curr.Format("Jan")
			if got := g.MonthLabel(col); got != want {
				t.Errorf("MonthLabel(%d) = %q, want %q at month boundary", col, got, want)
			}
			return
		}
	}
}

func TestMonthLabel_YearModeStartsAtJanuary(t *testing.T) {
	g := grid.NewBlankGridForYear(2025)
	if got := g.MonthLabel(0); got != "Jan" {
		t.Errorf("MonthLabel(0) = %q, want Jan", got)
	}
}
