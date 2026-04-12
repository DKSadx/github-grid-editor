package commits

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sadx/github-grid-editor/internal/grid"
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

// Generate creates dummy commits in repoPath for all user-painted cells in g.
// If repoPath does not exist, it will be created and initialized as a git repo.
// name and email are used as the git author/committer identity; if empty, fallback
// defaults are used so commits never fail on unconfigured systems.
// progressFn is called after each date's commits are written (may be nil).
func Generate(repoPath string, g *grid.Grid, name, email string, progressFn ProgressFunc) error {
	painted := g.PaintedCells()
	if len(painted) == 0 {
		return fmt.Errorf("no painted cells to generate commits for")
	}

	// Apply fallbacks so commits never fail on unconfigured systems.
	if name == "" {
		name = "GitHub Grid Editor"
	}
	if email == "" {
		email = "grid-editor@example.com"
	}

	// Sort by date ascending (PaintedCells already returns in col-major order,
	// but sort explicitly for safety)
	sort.Slice(painted, func(i, j int) bool {
		return painted[i].Date.Before(painted[j].Date)
	})

	// Initialize repo if needed and configure identity.
	if err := ensureRepo(repoPath, name, email); err != nil {
		return fmt.Errorf("initializing repo: %w", err)
	}

	total := len(painted)
	for i, cell := range painted {
		count := cell.EffectiveCount()

		dateStr := cell.Date.Format("2006-01-02T12:00:00+00:00")

		for n := 0; n < count; n++ {
			if err := makeCommit(repoPath, dateStr); err != nil {
				return fmt.Errorf("commit for %s: %w", cell.Date.Format("2006-01-02"), err)
			}
		}

		if progressFn != nil {
			if !progressFn(i+1, total) {
				return fmt.Errorf("generation cancelled")
			}
		}
	}

	return nil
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

// Push pushes the repo to the remote origin. If no remote origin is configured,
// it prompts the user for the GitHub repo URL on stdin, adds it, then pushes.
func Push(repoPath string) error {
	if _, err := GetRemoteURL(repoPath); err != nil {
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

// makeCommit creates a single empty commit with the given ISO date.
func makeCommit(repoPath, dateStr string) error {
	cmd := exec.Command(
		"git", "commit",
		"--allow-empty",
		"-m", "contribution",
	)
	cmd.Dir = repoPath
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("GIT_AUTHOR_DATE=%s", dateStr),
		fmt.Sprintf("GIT_COMMITTER_DATE=%s", dateStr),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w", out, err)
	}
	return nil
}
