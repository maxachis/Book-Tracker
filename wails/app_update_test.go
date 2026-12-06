package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/maxachis/book-tracker/wails/service"
	"github.com/maxachis/book-tracker/wails/update"
)

const stubExeBody = "new-exe"

// stubReleases publishes a fixed release whose exe and checksum list are consistent.
type stubReleases struct{ latest update.Release }

func (s stubReleases) Latest(context.Context) (update.Release, error) { return s.latest, nil }

func (s stubReleases) Download(_ context.Context, opts update.DownloadOptions) error {
	body := stubExeBody
	if opts.URL == "sums" {
		sum := sha256.Sum256([]byte(stubExeBody))
		body = hex.EncodeToString(sum[:]) + "  " + update.ExeAssetName + "\n"
	}
	return os.WriteFile(opts.DestPath, []byte(body), 0o755)
}

func stubRelease(tag string) update.Release {
	return update.Release{Tag: tag, Assets: []update.Asset{
		{Name: update.ExeAssetName, BrowserDownloadURL: "exe"},
		{Name: update.ChecksumsAssetName, BrowserDownloadURL: "sums"},
	}}
}

func newUpdateApp(t *testing.T, running string) (*App, *int) {
	t.Helper()
	app := NewApp(service.New(nil))
	quits := 0
	app.quit = func() { quits++ }
	exe := filepath.Join(t.TempDir(), update.ExeAssetName)
	if err := os.WriteFile(exe, []byte("old-exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	app.setupUpdates(update.Options{
		Running:  running,
		Exe:      exe,
		Releases: stubReleases{latest: stubRelease("v1.0.0")},
		Relaunch: func(string) error { return nil },
	})
	return app, &quits
}

func TestApp_VersionAndIdleStatus(t *testing.T) {
	// Requirement: the footer can always show the running version, and the
	// banner reads "idle" (not a crash) on a build with no update available.
	app, _ := newUpdateApp(t, "0.9.0")
	if got := app.Version(); got != "0.9.0" {
		t.Errorf("Version() = %q", got)
	}
	if got := app.UpdateStatus(); got.State != update.StateIdle {
		t.Errorf("UpdateStatus() = %+v", got)
	}
}

func TestApp_UpdateMethodsWithoutUpdaterAreSafe(t *testing.T) {
	// Requirement: an App built without update wiring (tests, tools) answers
	// idle and ignores update calls instead of panicking.
	app := NewApp(service.New(nil))
	if got := app.UpdateStatus(); got.State != update.StateIdle {
		t.Errorf("UpdateStatus() = %+v", got)
	}
	app.StartUpdate()
	if err := app.FinishUpdate(); err != nil {
		t.Errorf("FinishUpdate() = %v", err)
	}
}

func TestApp_FinishUpdateDoesNotQuitUnlessReady(t *testing.T) {
	// Requirement: clicking Restart must never close the app unless the new
	// exe was actually started.
	app, quits := newUpdateApp(t, "0.9.0")
	if err := app.FinishUpdate(); err != nil {
		t.Fatal(err)
	}
	if *quits != 0 {
		t.Errorf("quit called %d times from idle", *quits)
	}
}

func TestApp_FinishUpdateQuitsAfterRelaunchWhenReady(t *testing.T) {
	// Requirement: once the update is installed, Restart relaunches and then
	// quits this instance exactly once.
	app, quits := newUpdateApp(t, "0.9.0")
	app.updater.Check()
	app.StartUpdate()
	app.updater.Wait()
	if got := app.UpdateStatus(); got.State != update.StateReady {
		t.Fatalf("UpdateStatus() = %+v", got)
	}
	if err := app.FinishUpdate(); err != nil {
		t.Fatal(err)
	}
	if *quits != 1 {
		t.Errorf("quit called %d times", *quits)
	}
}
