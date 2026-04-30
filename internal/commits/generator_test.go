package commits_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/DKSadx/github-grid-editor/internal/commits"
	"github.com/DKSadx/github-grid-editor/internal/grid"
)

// makeInitializedRepo creates a temp dir with a real git repo (no commits yet).
func makeInitializedRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "user.email", "test@test.com")
	return dir
}

// runGit runs a git command in dir and fatals on error.
func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %s: %v", args, out, err)
	}
}

func TestHasExistingCommits_NoRepo(t *testing.T) {
	dir := t.TempDir()
	if commits.HasExistingCommits(dir) {
		t.Error("HasExistingCommits = true for non-repo dir, want false")
	}
}

func TestHasExistingCommits_EmptyRepo(t *testing.T) {
	dir := makeInitializedRepo(t)
	if commits.HasExistingCommits(dir) {
		t.Error("HasExistingCommits = true for empty repo, want false")
	}
}

func TestHasExistingCommits_WithCommits(t *testing.T) {
	dir := makeInitializedRepo(t)
	runGit(t, dir, "commit", "--allow-empty", "-m", "initial")
	if !commits.HasExistingCommits(dir) {
		t.Error("HasExistingCommits = false after commit, want true")
	}
}

func TestGenerate_WritesCorrectCommitCount(t *testing.T) {
	dir := t.TempDir()
	g := grid.NewBlankGrid()
	c := g.CellAt(0, 0)
	if c == nil {
		t.Fatal("CellAt(0,0) is nil")
	}
	c.CommitCount = 3

	if err := commits.Generate(dir, g, "Test", "test@test.com", nil); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	cmd := exec.Command("git", "log", "--oneline")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git log: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 3 {
		t.Errorf("got %d commits, want 3\noutput: %s", len(lines), out)
	}
}

func TestGenerate_HeadPointsToMain(t *testing.T) {
	dir := t.TempDir()
	g := grid.NewBlankGrid()
	g.CellAt(0, 0).CommitCount = 1

	if err := commits.Generate(dir, g, "Test", "test@test.com", nil); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	cmd := exec.Command("git", "symbolic-ref", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git symbolic-ref HEAD: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != "refs/heads/main" {
		t.Errorf("HEAD = %q, want refs/heads/main", got)
	}
}

func TestGenerate_RejectsRepoWithExistingCommits(t *testing.T) {
	dir := makeInitializedRepo(t)
	runGit(t, dir, "commit", "--allow-empty", "-m", "initial")

	g := grid.NewBlankGrid()
	g.CellAt(0, 0).CommitCount = 1

	err := commits.Generate(dir, g, "Test", "test@test.com", nil)
	if err == nil {
		t.Fatal("Generate succeeded on repo with existing commits, want error")
	}
}

func TestGenerate_NoPaintedCells(t *testing.T) {
	dir := t.TempDir()
	g := grid.NewBlankGrid()

	err := commits.Generate(dir, g, "Test", "test@test.com", nil)
	if err == nil {
		t.Fatal("Generate succeeded with no painted cells, want error")
	}
}

func TestPush_NoPrompt_NoRemote_ReturnsError(t *testing.T) {
	dir := makeInitializedRepo(t)
	// No remote configured — with noPrompt=true Push must error immediately
	// rather than blocking on stdin.
	err := commits.Push(dir, true)
	if err == nil {
		t.Fatal("Push(noPrompt=true) with no remote: got nil error, want error")
	}
}

func TestPush_WithRemote_NoPromptIgnored(t *testing.T) {
	dir := makeInitializedRepo(t)
	runGit(t, dir, "remote", "add", "origin", "https://github.com/example/repo.git")
	// Remote is configured so noPrompt has no effect on the URL-prompt path.
	// The push itself will fail (no network / no real repo), but the error
	// must NOT be the "no remote origin" sentinel — it should be a git push error.
	err := commits.Push(dir, true)
	if err == nil {
		// Unlikely (no real remote), but acceptable if somehow push succeeds.
		return
	}
	if err.Error() == "no remote origin configured; add one with: git remote add origin <url>" {
		t.Error("Push(noPrompt=true) with remote configured returned the no-remote error; expected a network/push error instead")
	}
}
