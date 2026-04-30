package tui

import (
	"strings"
	"testing"

	"github.com/DKSadx/github-grid-editor/internal/grid"
)

func TestBuildExportCommand_NoEdits(t *testing.T) {
	m := Model{g: grid.NewBlankGrid()}
	if got := buildExportCommand(m); got != "" {
		t.Errorf("expected empty string, got %q", got)
	}
}

func TestBuildExportCommand_SingleCellNoFetched(t *testing.T) {
	g := grid.NewBlankGrid()
	g.CellAt(0, 0).CommitCount = 10 // row=0, col=0 → idx=0
	m := Model{g: g}
	want := "github-grid-editor \\\n  --set-cells '0:10'"
	if got := buildExportCommand(m); got != want {
		t.Errorf("want:\n%s\n\ngot:\n%s", want, got)
	}
}

func TestBuildExportCommand_DeltaCalculation(t *testing.T) {
	g := grid.NewBlankGrid()
	c := g.CellAt(1, 2) // row=1, col=2 → idx = 2*7+1 = 15
	c.CommitCount = 30
	c.FetchedCount = 5
	m := Model{g: g}
	want := "github-grid-editor \\\n  --set-cells '15:25'"
	if got := buildExportCommand(m); got != want {
		t.Errorf("want:\n%s\n\ngot:\n%s", want, got)
	}
}

func TestBuildExportCommand_SkipsNonPositiveDelta(t *testing.T) {
	g := grid.NewBlankGrid()
	c := g.CellAt(0, 0)
	c.CommitCount = 3
	c.FetchedCount = 5 // delta = -2, should be skipped
	m := Model{g: g}
	if got := buildExportCommand(m); got != "" {
		t.Errorf("expected empty string for non-positive delta, got %q", got)
	}
}

func TestBuildExportCommand_SkipsUntouchedCells(t *testing.T) {
	g := grid.NewBlankGrid()
	g.CellAt(0, 0).FetchedCount = 5
	m := Model{g: g}
	if got := buildExportCommand(m); got != "" {
		t.Errorf("expected empty string for untouched cell, got %q", got)
	}
}

func TestBuildExportCommand_ContextFlags(t *testing.T) {
	g := grid.NewBlankGrid()
	g.CellAt(0, 0).CommitCount = 5 // idx=0, delta=5
	m := Model{
		g:        g,
		username: "DKSadx",
		repoPath: "/repos/mygraph",
		year:     2025,
		gitName:  "Sadx",
		gitEmail: "sadx@example.com",
	}
	got := buildExportCommand(m)
	want := "github-grid-editor \\\n" +
		"  --user DKSadx \\\n" +
		"  --path /repos/mygraph \\\n" +
		"  --year 2025 \\\n" +
		"  --git-name Sadx \\\n" +
		"  --git-email sadx@example.com \\\n" +
		"  --set-cells '0:5'"
	if got != want {
		t.Errorf("want:\n%s\n\ngot:\n%s", want, got)
	}
}

func TestBuildExportCommand_QuotesArgWithSpaces(t *testing.T) {
	g := grid.NewBlankGrid()
	g.CellAt(0, 0).CommitCount = 1
	m := Model{g: g, gitName: "First Last"}
	got := buildExportCommand(m)
	if !strings.Contains(got, `--git-name "First Last"`) {
		t.Errorf("expected quoted name in command:\n%s", got)
	}
}

func TestBuildExportCommand_SetCellsChunking(t *testing.T) {
	// Fill enough cells to force the --set-cells value to wrap.
	// "  --set-cells " = 14 chars prefix. Max line = 80 chars.
	// So 66 chars of specs fit on the first line before wrapping.
	g := grid.NewBlankGrid()
	// Set 15 cells across different columns to generate a long spec list.
	for col := 0; col < 15; col++ {
		g.CellAt(0, col).CommitCount = 1
	}
	got := buildExportCommand(Model{g: g})
	if !strings.Contains(got, "--set-cells") {
		t.Errorf("missing --set-cells in:\n%s", got)
	}
	// The --set-cells value must be wrapped in single quotes.
	if !strings.Contains(got, "--set-cells '") {
		t.Errorf("expected single-quoted --set-cells value in:\n%s", got)
	}
	// Each line must be ≤ 82 chars (80 content + " \" or trailing quote).
	for i, line := range strings.Split(got, "\n") {
		bare := strings.TrimSuffix(line, " \\")
		if len(bare) > 80 {
			t.Errorf("line %d too long (%d chars): %q", i, len(bare), bare)
		}
	}
	// Wrapping must have occurred (continuation line indented 4 spaces).
	if !strings.Contains(got, "\n    ") {
		t.Errorf("expected wrapped --set-cells continuation line in:\n%s", got)
	}
}
