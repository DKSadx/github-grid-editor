package grid

import (
	"time"
)

const (
	Rows     = 7  // Sunday=0 through Saturday=6
	MaxCols  = 53 // max weeks in a year window
	NumWeeks = 52 // standard display width
)

// Cell represents one day on the contribution graph.
type Cell struct {
	Date        time.Time
	BaseLevel   int // 0-4, from scraped data (0 if blank canvas)
	PaintLevel  int // -1 = not painted by user; 0-4 = user-set value
	CommitCount int // 0 = use LevelCommitCounts[level]; >0 = exact override
}

// EffectiveLevel returns what to display: user paint overrides base.
func (c Cell) EffectiveLevel() int {
	if c.PaintLevel >= 0 {
		return c.PaintLevel
	}
	return c.BaseLevel
}

// IsPainted returns true if the user has explicitly painted this cell.
func (c Cell) IsPainted() bool {
	return c.PaintLevel >= 0
}

// Grid is the 7-row × NumCols-column contribution matrix.
// Row 0 = Sunday, Row 6 = Saturday. Col 0 = oldest week.
type Grid struct {
	Cells    [Rows][MaxCols]Cell
	NumCols  int       // actual number of week columns
	StartDate time.Time // the Sunday that starts column 0
}

// startSunday returns the most recent Sunday on or before t.
func startSunday(t time.Time) time.Time {
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	offset := int(t.Weekday()) // Sunday=0
	return t.AddDate(0, 0, -offset)
}

// NewBlankGrid builds a grid covering ~52 weeks ending today, all cells empty.
func NewBlankGrid() *Grid {
	return buildGrid(nil)
}

// NewGridFromCells builds a grid with BaseLevel populated from scraped data.
// cells is a map of "YYYY-MM-DD" date strings to level values (0-4).
func NewGridFromCells(cells map[string]int) *Grid {
	return buildGrid(cells)
}

func buildGrid(cells map[string]int) *Grid {
	today := time.Now().UTC()
	// The last column ends on the Saturday of the current week.
	// The first column starts NumWeeks weeks before the current week's Sunday.
	currentSunday := startSunday(today)
	startDate := currentSunday.AddDate(0, 0, -(NumWeeks-1)*7)

	// Determine actual number of cols: from startDate's Sunday to today's week.
	numCols := NumWeeks

	g := &Grid{
		NumCols:   numCols,
		StartDate: startDate,
	}

	for col := 0; col < numCols; col++ {
		for row := 0; row < Rows; row++ {
			date := startDate.AddDate(0, 0, col*7+row)
			cell := Cell{
				Date:       date,
				BaseLevel:  0,
				PaintLevel: -1,
			}
			if cells != nil {
				key := date.Format("2006-01-02")
				if level, ok := cells[key]; ok {
					cell.BaseLevel = level
				}
			}
			g.Cells[row][col] = cell
		}
	}

	return g
}

// CellAt returns the cell for the given row (0=Sun) and col (week index).
func (g *Grid) CellAt(row, col int) *Cell {
	if row < 0 || row >= Rows || col < 0 || col >= g.NumCols {
		return nil
	}
	return &g.Cells[row][col]
}

// CyclePaint cycles the paint level for keyboard space: -1→1→2→3→4→0→-1
func (g *Grid) CyclePaint(row, col int) {
	c := g.CellAt(row, col)
	if c == nil {
		return
	}
	switch c.PaintLevel {
	case -1:
		c.PaintLevel = 1
	case 1:
		c.PaintLevel = 2
	case 2:
		c.PaintLevel = 3
	case 3:
		c.PaintLevel = 4
	case 4:
		c.PaintLevel = 0
	case 0:
		c.PaintLevel = -1
	}
}

// IncrementCommitCount increases the cell's commit count by 1.
// If CommitCount is 0 (level default), starts at 1.
// Also paints the cell at level 1 if it was unpainted.
func (g *Grid) IncrementCommitCount(row, col int) {
	c := g.CellAt(row, col)
	if c == nil {
		return
	}
	if c.PaintLevel < 0 {
		c.PaintLevel = 1
	}
	c.CommitCount++
}

// DecrementCommitCount decreases the cell's commit count by 1 (min 0).
// When CommitCount reaches 0 the cell is cleared.
func (g *Grid) DecrementCommitCount(row, col int) {
	c := g.CellAt(row, col)
	if c == nil {
		return
	}
	if c.CommitCount > 0 {
		c.CommitCount--
		if c.CommitCount == 0 {
			c.PaintLevel = -1
		}
	}
}

// IncrementPaint increases the paint level by 1, capped at 4.
// Unpainted cells (-1) start at 1.
func (g *Grid) IncrementPaint(row, col int) {
	c := g.CellAt(row, col)
	if c == nil {
		return
	}
	if c.PaintLevel < 0 {
		c.PaintLevel = 1
	} else if c.PaintLevel < 4 {
		c.PaintLevel++
	}
}

// DecrementPaint decreases the paint level by 1.
// Level 1 goes to unpainted (-1). Unpainted stays unpainted.
func (g *Grid) DecrementPaint(row, col int) {
	c := g.CellAt(row, col)
	if c == nil {
		return
	}
	if c.PaintLevel <= 1 {
		c.PaintLevel = -1
	} else {
		c.PaintLevel--
	}
}

// SetPaint sets the paint level of a cell directly (0-4, or -1 to clear).
func (g *Grid) SetPaint(row, col, level int) {
	c := g.CellAt(row, col)
	if c == nil {
		return
	}
	c.PaintLevel = level
}

// ClearAllPaint resets all user-painted cells to unpainted.
func (g *Grid) ClearAllPaint() {
	for row := 0; row < Rows; row++ {
		for col := 0; col < g.NumCols; col++ {
			g.Cells[row][col].PaintLevel = -1
		}
	}
}

// PaintedCells returns all cells where PaintLevel >= 0, sorted by date.
func (g *Grid) PaintedCells() []Cell {
	var result []Cell
	for col := 0; col < g.NumCols; col++ {
		for row := 0; row < Rows; row++ {
			c := g.Cells[row][col]
			if c.PaintLevel >= 0 && !c.Date.After(time.Now().UTC()) {
				result = append(result, c)
			}
		}
	}
	return result
}

// MonthLabel returns the abbreviated month name for a given column if
// the first day of that column's week is a new month, otherwise "".
func (g *Grid) MonthLabel(col int) string {
	if col < 0 || col >= g.NumCols {
		return ""
	}
	// The Sunday starting this week column
	weekStart := g.StartDate.AddDate(0, 0, col*7)
	// Show label if this is the first column or a new month starts here
	if col == 0 {
		return weekStart.Format("Jan")
	}
	prevWeekStart := g.StartDate.AddDate(0, 0, (col-1)*7)
	if weekStart.Month() != prevWeekStart.Month() {
		return weekStart.Format("Jan")
	}
	return ""
}
