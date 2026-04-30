package commits_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/DKSadx/github-grid-editor/internal/commits"
)

// makeGitDir creates a temp dir with a .git subdirectory (simulating an
// initialized repo without running git init).
func makeGitDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestIsIdentityACKed_NoFile(t *testing.T) {
	dir := makeGitDir(t)
	if commits.IsIdentityACKed(dir, "Alice", "alice@example.com") {
		t.Error("IsIdentityACKed = true with no ack file, want false")
	}
}

func TestIsIdentityACKed_MatchingFile(t *testing.T) {
	dir := makeGitDir(t)
	if err := commits.AckIdentity(dir, "Alice", "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	if !commits.IsIdentityACKed(dir, "Alice", "alice@example.com") {
		t.Error("IsIdentityACKed = false after AckIdentity, want true")
	}
}

func TestIsIdentityACKed_MismatchedName(t *testing.T) {
	dir := makeGitDir(t)
	if err := commits.AckIdentity(dir, "Alice", "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	if commits.IsIdentityACKed(dir, "Bob", "alice@example.com") {
		t.Error("IsIdentityACKed = true with mismatched name, want false")
	}
}

func TestIsIdentityACKed_MismatchedEmail(t *testing.T) {
	dir := makeGitDir(t)
	if err := commits.AckIdentity(dir, "Alice", "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	if commits.IsIdentityACKed(dir, "Alice", "bob@example.com") {
		t.Error("IsIdentityACKed = true with mismatched email, want false")
	}
}

func TestAckIdentity_Overwrites(t *testing.T) {
	dir := makeGitDir(t)
	if err := commits.AckIdentity(dir, "Alice", "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := commits.AckIdentity(dir, "Bob", "bob@example.com"); err != nil {
		t.Fatal(err)
	}
	if !commits.IsIdentityACKed(dir, "Bob", "bob@example.com") {
		t.Error("IsIdentityACKed = false for Bob after overwrite, want true")
	}
	if commits.IsIdentityACKed(dir, "Alice", "alice@example.com") {
		t.Error("IsIdentityACKed = true for Alice after overwrite, want false")
	}
}
