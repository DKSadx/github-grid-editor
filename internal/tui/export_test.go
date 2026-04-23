package tui

import (
	"strings"
	"testing"

	"github.com/sadx/github-grid-editor/internal/grid"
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
	want := "github-grid-editor --set-cells 0:10 --generate"
	if got := buildExportCommand(m); got != want {
		t.Errorf("want %q\ngot  %q", want, got)
	}
}

func TestBuildExportCommand_DeltaCalculation(t *testing.T) {
	g := grid.NewBlankGrid()
	c := g.CellAt(1, 2) // row=1, col=2 → idx = 2*7+1 = 15
	c.CommitCount = 30
	c.FetchedCount = 5
	m := Model{g: g}
	want := "github-grid-editor --set-cells 15:25 --generate"
	if got := buildExportCommand(m); got != want {
		t.Errorf("want %q\ngot  %q", want, got)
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
	// CommitCount=0, FetchedCount=5 → untouched, must not appear in --set-cells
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
		year:     2025,
		gitName:  "Sadx",
		gitEmail: "sadx@example.com",
	}
	got := buildExportCommand(m)
	for _, want := range []string{
		"--user DKSadx",
		"--year 2025",
		"--git-name Sadx",
		"--git-email sadx@example.com",
		"--set-cells 0:5",
		"--generate",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in command:\n%s", want, got)
		}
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
