package grid

import "time"

const (
	Rows     = 7  // Sunday=0 through Saturday=6
	MaxCols  = 53 // max weeks in a year window
	NumWeeks = 52 // standard display width
)

// Cell represents one day on the contribution graph.
type Cell struct {
	Date         time.Time
	BaseLevel    int // 0-4, from scraped data (0 if blank canvas)
	FetchedCount int // raw commit count from scraped data (0 if blank canvas)
	CommitCount  int // 0 = no user edits; >0 = exact commit count set by user
}

// Grid is the 7-row × NumCols-column contribution matrix.
// Row 0 = Sunday, Row 6 = Saturday. Col 0 = oldest week.
type Grid struct {
	Cells          [Rows][MaxCols]Cell
	NumCols        int       // actual number of week columns
	StartDate      time.Time // the Sunday that starts column 0
	Year           int       // 0 = rolling 52-week window, otherwise fixed calendar year
	ExcludedDays   [7]bool   // rows (0=Sun..6=Sat) that are non-editable
	ExcludedMonths [12]bool  // months (0=Jan..11=Dec) that are non-editable
}

// IsRowExcluded returns true if the given row's day-of-week is excluded.
func (g *Grid) IsRowExcluded(row int) bool {
	if row < 0 || row >= Rows {
		return false
	}
	return g.ExcludedDays[row]
}

// IsCellExcluded returns true if the cell at (row, col) is non-editable due
// to either its day-of-week or its month being excluded.
func (g *Grid) IsCellExcluded(row, col int) bool {
	if g.IsRowExcluded(row) {
		return true
	}
	c := g.CellAt(row, col)
	if c == nil {
		return false
	}
	if g.Year != 0 && c.Date.Year() != g.Year {
		return true
	}
	return g.ExcludedMonths[int(c.Date.Month())-1]
}

// IsActiveDate reports whether date participates in editing and generation.
// Rolling mode excludes future dates; fixed-year mode includes the whole year.
func (g *Grid) IsActiveDate(date time.Time) bool {
	if g.Year != 0 {
		return date.Year() == g.Year
	}
	return !date.After(time.Now().UTC())
}

// startSunday returns the most recent Sunday on or before t.
func startSunday(t time.Time) time.Time {
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	offset := int(t.Weekday()) // Sunday=0
	return t.AddDate(0, 0, -offset)
}

// NewBlankGrid builds a grid covering ~52 weeks ending today, all cells empty.
func NewBlankGrid() *Grid {
	return buildGrid(nil, nil, 0)
}

// NewGridFromCells builds a grid with BaseLevel populated from scraped data.
// levels is a map of "YYYY-MM-DD" date strings to level values (0-4).
// counts is an optional map of "YYYY-MM-DD" date strings to raw commit counts.
func NewGridFromCells(levels map[string]int, counts map[string]int) *Grid {
	return buildGrid(levels, counts, 0)
}

// NewBlankGridForYear builds an empty grid for the given calendar year.
// Pass year=0 for the default rolling 52-week window ending today.
func NewBlankGridForYear(year int) *Grid {
	return buildGrid(nil, nil, year)
}

// NewGridFromCellsForYear builds a grid with BaseLevel and FetchedCount populated
// from scraped data for the given year. Pass year=0 for the default window.
func NewGridFromCellsForYear(levels map[string]int, counts map[string]int, year int) *Grid {
	return buildGrid(levels, counts, year)
}

func buildGrid(cells map[string]int, counts map[string]int, year int) *Grid {
	var startDate time.Time
	var numCols int

	if year == 0 {
		today := time.Now().UTC()
		currentSunday := startSunday(today)
		startDate = currentSunday.AddDate(0, 0, -(NumWeeks-1)*7)
		numCols = NumWeeks
	} else {
		jan1 := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		startDate = startSunday(jan1)
		dec31 := time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC)
		days := int(dec31.Sub(startDate).Hours()/24) + 1
		numCols = (days + 6) / 7
		if numCols > MaxCols {
			numCols = MaxCols
		}
	}

	g := &Grid{
		NumCols:   numCols,
		StartDate: startDate,
		Year:      year,
	}

	for col := 0; col < numCols; col++ {
		for row := 0; row < Rows; row++ {
			date := startDate.AddDate(0, 0, col*7+row)
			cell := Cell{
				Date:      date,
				BaseLevel: 0,
			}
			if cells != nil {
				key := date.Format("2006-01-02")
				if level, ok := cells[key]; ok {
					cell.BaseLevel = level
				}
				if counts != nil {
					if count, ok := counts[key]; ok {
						cell.FetchedCount = count
					}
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

// IncrementCommitCount increases the cell's commit count by 1.
func (g *Grid) IncrementCommitCount(row, col int) {
	c := g.CellAt(row, col)
	if c == nil {
		return
	}
	c.CommitCount++
}

// DecrementCommitCount decreases the cell's commit count by 1 (min 0).
func (g *Grid) DecrementCommitCount(row, col int) {
	c := g.CellAt(row, col)
	if c == nil {
		return
	}
	if c.CommitCount > 0 {
		c.CommitCount--
	}
}

// ClearAllCommits resets all user-set commit counts to zero.
func (g *Grid) ClearAllCommits() {
	for row := 0; row < Rows; row++ {
		for col := 0; col < g.NumCols; col++ {
			g.Cells[row][col].CommitCount = 0
		}
	}
}

// PaintedCells returns all cells that should produce commits: either the user
// has set a CommitCount, or there are already fetched upstream commits.
func (g *Grid) PaintedCells() []Cell {
	var result []Cell
	for col := 0; col < g.NumCols; col++ {
		for row := 0; row < Rows; row++ {
			c := g.Cells[row][col]
			if c.EffectiveCount() > 0 && g.IsActiveDate(c.Date) {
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
	if g.Year != 0 {
		month, ok := g.columnMonth(col)
		if !ok {
			return ""
		}
		if prevMonth, ok := g.columnMonth(col - 1); !ok || month != prevMonth {
			return month.String()[:3]
		}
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

func (g *Grid) columnMonth(col int) (time.Month, bool) {
	if col < 0 || col >= g.NumCols {
		return time.January, false
	}
	for row := 0; row < Rows; row++ {
		date := g.Cells[row][col].Date
		if g.IsActiveDate(date) {
			return date.Month(), true
		}
	}
	return time.January, false
}

// EffectiveCount returns the count to use for display and generation:
// CommitCount if the user has set it, otherwise FetchedCount.
func (c *Cell) EffectiveCount() int {
	if c.CommitCount > 0 {
		return c.CommitCount
	}
	return c.FetchedCount
}

// LevelAt returns the intensity level (0–4) for the cell at (row, col).
// All cells participate in the same intensity scale using their effective
// count (user-set CommitCount if present, else FetchedCount).
func (g *Grid) LevelAt(row, col int) int {
	c := g.CellAt(row, col)
	if c == nil {
		return 0
	}
	eff := c.EffectiveCount()
	if eff > 0 {
		return g.levelForCount(eff)
	}
	return 0
}

// levelForCount maps a commit count to a level (1–4) by splitting the
// observed non-zero count range into four bands. This keeps repeated high
// counts at the brightest intensity in the pixel-art examples.
func (g *Grid) levelForCount(count int) int {
	maxCount := 0
	for row := 0; row < Rows; row++ {
		for col := 0; col < g.NumCols; col++ {
			if eff := g.Cells[row][col].EffectiveCount(); eff > maxCount {
				maxCount = eff
			}
		}
	}
	if maxCount == 0 {
		return 0
	}
	bandSize := float64(maxCount) / 4.0
	f := float64(count)
	switch {
	case f <= bandSize:
		return 1
	case f <= bandSize*2:
		return 2
	case f <= bandSize*3:
		return 3
	default:
		return 4
	}
}
