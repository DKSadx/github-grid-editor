package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/sadx/github-grid-editor/internal/grid"
	"github.com/sadx/github-grid-editor/internal/scraper"
	"github.com/sadx/github-grid-editor/internal/tui"
)

func main() {
	username := flag.String("user", "", "GitHub username to fetch and overlay contribution graph")
	repoPath := flag.String("repo", "", "Path for the commit repo (default: $TMPDIR/github-grid-commits)")
	flag.Parse()

	// Resolve repo path
	rp := *repoPath
	if rp == "" {
		rp = filepath.Join(os.TempDir(), "github-grid-commits")
	}

	// Build the grid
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

	// Launch TUI
	m := tui.NewModel(g, rp, *username)
	p := tea.NewProgram(
		m,
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nCommit repo: %s\n", rp)
	fmt.Printf("To push:     cd %q && git remote add origin <your-repo-url> && git push -u origin main\n", rp)
}
