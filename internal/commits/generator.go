package commits

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/DKSadx/github-grid-editor/internal/grid"
)

// ProgressFunc is called after each date is processed.
// current is the number of dates processed, total is the total number.
// Return false to cancel generation early.
type ProgressFunc func(current, total int) bool

// ReadGlobalGitConfig reads user.name and user.email from the global ~/.gitconfig.
// Returns empty strings (no error) if the values are not configured.
func ReadGlobalGitConfig() (name, email string) {
	if out, err := exec.Command("git", "config", "--global", "user.name").Output(); err == nil {
		name = strings.TrimSpace(string(out))
	}
	if out, err := exec.Command("git", "config", "--global", "user.email").Output(); err == nil {
		email = strings.TrimSpace(string(out))
	}
	return
}

// IsIdentityACKed returns true if <repoPath>/.git/ggce-identity exists and
// its contents exactly match name and email.
func IsIdentityACKed(repoPath, name, email string) bool {
	data, err := os.ReadFile(filepath.Join(repoPath, ".git", "ggce-identity"))
	if err != nil {
		return false
	}
	lines := strings.SplitN(strings.TrimRight(string(data), "\n"), "\n", 2)
	return len(lines) == 2 && lines[0] == name && lines[1] == email
}

// HasExistingCommits reports whether the repo at repoPath has at least one commit.
// Returns false if repoPath does not exist, is not a git repo, or has no commits.
func HasExistingCommits(repoPath string) bool {
	cmd := exec.Command("git", "-C", repoPath, "rev-parse", "--verify", "HEAD")
	return cmd.Run() == nil
}

// AckIdentity writes name and email to <repoPath>/.git/ggce-identity so that
// IsIdentityACKed returns true on subsequent runs with the same identity.
// It creates the .git directory if it does not yet exist.
func AckIdentity(repoPath, name, email string) error {
	gitDir := filepath.Join(repoPath, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		return err
	}
	return os.WriteFile(
		filepath.Join(gitDir, "ggce-identity"),
		[]byte(name+"\n"+email+"\n"),
		0644,
	)
}

// Generate creates commits in repoPath for all user-painted cells in g using
// git fast-import. repoPath must be empty (no existing commits) — call
// HasExistingCommits before invoking if you need to surface this to the user.
// If repoPath does not exist it will be created and initialized as a git repo.
// name and email are used as git author/committer identity; empty strings fall
// back to safe defaults. progressFn is called after each date's commits are
// written (may be nil).
func Generate(repoPath string, g *grid.Grid, name, email string, progressFn ProgressFunc) error {
	painted := g.PaintedCells()
	if len(painted) == 0 {
		return fmt.Errorf("no painted cells to generate commits for")
	}

	if name == "" {
		name = "GitHub Grid Editor"
	}
	if email == "" {
		email = "grid-editor@example.com"
	}

	// Sort by date ascending (PaintedCells already returns in col-major order,
	// but sort explicitly for safety).
	sort.Slice(painted, func(i, j int) bool {
		return painted[i].Date.Before(painted[j].Date)
	})

	if err := ensureRepo(repoPath, name, email); err != nil {
		return fmt.Errorf("initializing repo: %w", err)
	}

	if HasExistingCommits(repoPath) {
		return fmt.Errorf("repo already has commits; generation is only allowed on empty repos to avoid inconsistencies")
	}

	return generateWithFastImport(repoPath, painted, name, email, progressFn)
}

// ensureRepo creates and git-inits repoPath if it doesn't already exist,
// then configures the local user identity so every commit has the right author.
func ensureRepo(repoPath, name, email string) error {
	if err := os.MkdirAll(repoPath, 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	// Always run git init — it is idempotent (re-inits safely) and handles
	// the case where .git exists but is in an invalid state (e.g. a partial
	// init or a worktree .git file), which would cause git config to fail
	// with "not in a git directory" if we skipped init.
	initCmd := exec.Command("git", "init")
	initCmd.Dir = repoPath
	if out, err := initCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git init: %s: %w", out, err)
	}

	// Always (re-)write the local identity so it reflects the current settings.
	for _, cfg := range [][]string{
		{"git", "config", "user.name", name},
		{"git", "config", "user.email", email},
	} {
		c := exec.Command(cfg[0], cfg[1:]...)
		c.Dir = repoPath
		if out, err := c.CombinedOutput(); err != nil {
			return fmt.Errorf("git config: %s: %w", out, err)
		}
	}

	return nil
}

// generateWithFastImport streams all commits to a single git fast-import process.
// Caller must guarantee repoPath is an empty (no commits) git repo.
func generateWithFastImport(repoPath string, painted []grid.Cell, name, email string, progressFn ProgressFunc) error {
	cmd := exec.Command("git", "fast-import", "--quiet")
	cmd.Dir = repoPath

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("fast-import stdin pipe: %w", err)
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting git fast-import: %w", err)
	}

	w := bufio.NewWriter(stdin)
	const msg = "contribution"
	total := len(painted)
	mark := 1

	for i, cell := range painted {
		count := cell.EffectiveCount()
		noon := time.Date(cell.Date.Year(), cell.Date.Month(), cell.Date.Day(), 12, 0, 0, 0, time.UTC)
		dateStr := fmt.Sprintf("%d +0000", noon.Unix())

		for range count {
			fmt.Fprintf(w, "commit refs/heads/main\n")
			fmt.Fprintf(w, "mark :%d\n", mark)
			fmt.Fprintf(w, "author %s <%s> %s\n", name, email, dateStr)
			fmt.Fprintf(w, "committer %s <%s> %s\n", name, email, dateStr)
			fmt.Fprintf(w, "data %d\n%s\n", len(msg), msg)
			if mark > 1 {
				fmt.Fprintf(w, "from :%d\n", mark-1)
			}
			fmt.Fprintf(w, "\n")
			mark++
		}

		if progressFn != nil {
			if !progressFn(i+1, total) {
				stdin.Close()
				cmd.Wait()
				return fmt.Errorf("generation cancelled")
			}
		}
	}

	if err := w.Flush(); err != nil {
		stdin.Close()
		cmd.Wait()
		return fmt.Errorf("flushing to fast-import: %w", err)
	}
	stdin.Close()

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("git fast-import: %s: %w", strings.TrimSpace(stderr.String()), err)
	}

	// Ensure HEAD points to main regardless of init.defaultBranch config.
	symref := exec.Command("git", "symbolic-ref", "HEAD", "refs/heads/main")
	symref.Dir = repoPath
	if out, err := symref.CombinedOutput(); err != nil {
		return fmt.Errorf("updating HEAD: %s: %w", strings.TrimSpace(string(out)), err)
	}

	return nil
}

// GetRemoteURL returns the configured remote origin URL, or an error if not set.
func GetRemoteURL(repoPath string) (string, error) {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// SetRemoteURL adds a remote origin to the repo at the given URL.
func SetRemoteURL(repoPath, url string) error {
	cmd := exec.Command("git", "remote", "add", "origin", url)
	cmd.Dir = repoPath
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git remote add: %s: %w", out, err)
	}
	return nil
}

// DoPush runs git push -u origin main. It captures output (safe to call from a TUI).
func DoPush(repoPath string) error {
	cmd := exec.Command("git", "push", "-u", "origin", "main")
	cmd.Dir = repoPath
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git push: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

// Push pushes the repo to the remote origin. If no remote origin is configured
// and noPrompt is false, it prompts the user for the GitHub repo URL on stdin.
// When noPrompt is true it returns an error instead of blocking on input.
func Push(repoPath string, noPrompt bool) error {
	if _, err := GetRemoteURL(repoPath); err != nil {
		if noPrompt {
			return fmt.Errorf("no remote origin configured; add one with: git remote add origin <url>")
		}
		fmt.Print("No remote origin found. Enter the GitHub repo URL: ")
		reader := bufio.NewReader(os.Stdin)
		rawURL, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("reading URL: %w", err)
		}
		repoURL := strings.TrimSpace(rawURL)
		if repoURL == "" {
			return fmt.Errorf("no URL provided")
		}
		if err := SetRemoteURL(repoPath, repoURL); err != nil {
			return err
		}
		fmt.Printf("Remote origin set to: %s\n", repoURL)
	}
	fmt.Println("Pushing to origin...")
	push := exec.Command("git", "push", "-u", "origin", "main")
	push.Dir = repoPath
	push.Stdout = os.Stdout
	push.Stderr = os.Stderr
	if err := push.Run(); err != nil {
		return fmt.Errorf("git push failed: %w", err)
	}
	return nil
}
