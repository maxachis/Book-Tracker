package update

import (
	"errors"
	"fmt"
	"os"
)

const (
	// OldSuffix names the previous exe kept beside the new one. Windows allows
	// renaming a running exe but not deleting it, so the old build moves aside.
	OldSuffix = ".old"
	// DownloadSuffix names the in-progress download beside the exe.
	DownloadSuffix = ".download"
)

// ReplaceOptions configures ReplaceExecutable.
type ReplaceOptions struct {
	Exe         string // the running executable to replace
	Replacement string // the verified new executable
}

// ReplaceExecutable moves the current exe aside and puts the replacement at its
// path. If the second move fails the original is restored.
func ReplaceExecutable(opts ReplaceOptions) error {
	old := opts.Exe + OldSuffix
	if err := os.Remove(old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove stale %s: %w", old, err)
	}
	if err := os.Rename(opts.Exe, old); err != nil {
		return fmt.Errorf("move current executable aside: %w", err)
	}
	if err := os.Rename(opts.Replacement, opts.Exe); err != nil {
		if restoreErr := os.Rename(old, opts.Exe); restoreErr != nil {
			return fmt.Errorf("install new executable: %w (restoring the old one also failed: %v)", err, restoreErr)
		}
		return fmt.Errorf("install new executable: %w", err)
	}
	return nil
}

// CleanupLeftovers removes the previous exe and any unfinished download. It is
// best-effort: the old exe may still be locked just after a restart.
func CleanupLeftovers(exe string) {
	_ = os.Remove(exe + OldSuffix)      // best-effort: may be locked or absent
	_ = os.Remove(exe + DownloadSuffix) // best-effort: usually absent
}
