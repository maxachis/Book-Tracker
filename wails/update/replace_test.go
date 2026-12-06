package update

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestReplaceExecutableSwapsInNewFile(t *testing.T) {
	// Requirement: after an update the exe path holds the new build, and the
	// old build is kept as <exe>.old (a running Windows exe can be renamed
	// but not deleted). A stale .old from an earlier update must not block it.
	dir := t.TempDir()
	exe, repl := filepath.Join(dir, "book-tracker.exe"), filepath.Join(dir, "book-tracker.exe.download")
	writeFile(t, exe, "old")
	writeFile(t, exe+OldSuffix, "stale")
	writeFile(t, repl, "new")

	if err := ReplaceExecutable(ReplaceOptions{Exe: exe, Replacement: repl}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, exe); got != "new" {
		t.Errorf("exe = %q, want new", got)
	}
	if got := readFile(t, exe+OldSuffix); got != "old" {
		t.Errorf(".old = %q, want old", got)
	}
	if exists(repl) {
		t.Error("replacement file should have been moved")
	}
}

func TestReplaceExecutableRollsBackOnFailure(t *testing.T) {
	// Requirement: if the new file cannot be moved into place, the user's
	// working exe is restored, never left missing.
	dir := t.TempDir()
	exe := filepath.Join(dir, "book-tracker.exe")
	writeFile(t, exe, "old")

	err := ReplaceExecutable(ReplaceOptions{Exe: exe, Replacement: filepath.Join(dir, "missing")})
	if err == nil {
		t.Fatal("expected error")
	}
	if got := readFile(t, exe); got != "old" {
		t.Errorf("exe = %q, want old restored", got)
	}
}

func TestCleanupLeftoversRemovesOldAndDownload(t *testing.T) {
	// Requirement: leftovers from a previous update are removed at launch,
	// and their absence is not an error.
	dir := t.TempDir()
	exe := filepath.Join(dir, "book-tracker.exe")
	writeFile(t, exe, "current")
	writeFile(t, exe+OldSuffix, "old")
	writeFile(t, exe+DownloadSuffix, "partial")

	CleanupLeftovers(exe)
	CleanupLeftovers(exe)

	if exists(exe+OldSuffix) || exists(exe+DownloadSuffix) {
		t.Error("leftovers not removed")
	}
	if readFile(t, exe) != "current" {
		t.Error("exe must be untouched")
	}
}
