package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeReleases is an in-memory Releases: assets are served from a map keyed by URL.
type fakeReleases struct {
	latest    Release
	latestErr error
	files     map[string]string
	gate      chan struct{} // when non-nil, downloads wait for it to close
}

func (f *fakeReleases) Latest(ctx context.Context) (Release, error) {
	return f.latest, f.latestErr
}

func (f *fakeReleases) Download(ctx context.Context, opts DownloadOptions) error {
	if f.gate != nil {
		<-f.gate
	}
	body, ok := f.files[opts.URL]
	if !ok {
		return errors.New("404")
	}
	return os.WriteFile(opts.DestPath, []byte(body), 0o755)
}

const (
	testExeURL  = "http://fake/exe"
	testSumsURL = "http://fake/sums"
)

func releaseWith(tag string) Release {
	return Release{Tag: tag, Assets: []Asset{
		{Name: ExeAssetName, BrowserDownloadURL: testExeURL},
		{Name: ChecksumsAssetName, BrowserDownloadURL: testSumsURL},
	}}
}

func goodFiles(newExe string) map[string]string {
	return map[string]string{testExeURL: newExe, testSumsURL: digestOf(newExe) + "  " + ExeAssetName + "\n"}
}

type harness struct {
	u        *Updater
	exe      string
	releases *fakeReleases
	mu       sync.Mutex
	changes  []Snapshot
	launched []string
	launchEr error
}

func newHarness(t *testing.T, running string, releases *fakeReleases) *harness {
	t.Helper()
	h := &harness{releases: releases, exe: filepath.Join(t.TempDir(), ExeAssetName)}
	writeFile(t, h.exe, "old-exe")
	h.u = New(Options{
		Running:  running,
		Exe:      h.exe,
		Releases: releases,
		OnChange: func(s Snapshot) {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.changes = append(h.changes, s)
		},
		Relaunch: func(exe string) error {
			h.launched = append(h.launched, exe)
			return h.launchEr
		},
	})
	return h
}

func TestCheckStates(t *testing.T) {
	// Requirement: a banner is offered only for a strictly newer release, only
	// for release builds, and a failed check (offline, rate limit) is silent.
	cases := []struct {
		name      string
		running   string
		latest    Release
		latestErr error
		want      State
		wantVer   string
	}{
		{name: "newer", running: "0.8.0", latest: releaseWith("v0.9.0"), want: StateAvailable, wantVer: "0.9.0"},
		{name: "same", running: "0.9.0", latest: releaseWith("v0.9.0"), want: StateIdle},
		{name: "older", running: "1.0.0", latest: releaseWith("v0.9.0"), want: StateIdle},
		{name: "dev build", running: "dev", latest: releaseWith("v9.9.9"), want: StateIdle},
		{name: "offline", running: "0.8.0", latestErr: errors.New("offline"), want: StateIdle},
		{name: "unparsable tag", running: "0.8.0", latest: releaseWith("nightly"), want: StateIdle},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t, c.running, &fakeReleases{latest: c.latest, latestErr: c.latestErr})
			h.u.Check()
			snap := h.u.Snapshot()
			if snap.State != c.want || snap.Version != c.wantVer {
				t.Errorf("snapshot = %+v, want state %s version %q", snap, c.want, c.wantVer)
			}
			if (len(h.changes) > 0) != (c.want == StateAvailable) {
				t.Errorf("OnChange calls = %d for state %s", len(h.changes), c.want)
			}
		})
	}
}

func TestInstallSuccessReplacesExecutable(t *testing.T) {
	// Requirement: Update downloads, verifies and swaps in the new exe, ending
	// in "ready" with the old build kept as .old; every state change is
	// announced (available, downloading, ready).
	h := newHarness(t, "0.8.0", &fakeReleases{latest: releaseWith("v0.9.0"), files: goodFiles("new-exe")})
	h.u.Check()
	h.u.Start()
	h.u.Wait()

	if snap := h.u.Snapshot(); snap.State != StateReady || snap.Version != "0.9.0" {
		t.Fatalf("snapshot = %+v", snap)
	}
	if got := readFile(t, h.exe); got != "new-exe" {
		t.Errorf("exe = %q", got)
	}
	if got := readFile(t, h.exe+OldSuffix); got != "old-exe" {
		t.Errorf(".old = %q", got)
	}
	var states []State
	for _, c := range h.changes {
		states = append(states, c.State)
	}
	want := []State{StateAvailable, StateDownloading, StateReady}
	if len(states) != len(want) {
		t.Fatalf("states = %v, want %v", states, want)
	}
	for i := range want {
		if states[i] != want[i] {
			t.Fatalf("states = %v, want %v", states, want)
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(h.exe))
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), DownloadSuffix) || strings.Contains(e.Name(), "sums") {
			t.Errorf("temp file left behind: %s", e.Name())
		}
	}
}

func TestInstallChecksumMismatchFails(t *testing.T) {
	// Requirement: a download that does not match SHA256SUMS.txt is never
	// installed, the running exe is untouched, and the user sees the dedicated
	// checksum message.
	files := goodFiles("new-exe")
	files[testSumsURL] = digestOf("something else") + "  " + ExeAssetName + "\n"
	h := newHarness(t, "0.8.0", &fakeReleases{latest: releaseWith("v0.9.0"), files: files})
	h.u.Check()
	h.u.Start()
	h.u.Wait()

	snap := h.u.Snapshot()
	if snap.State != StateFailed || snap.Message != MessageChecksum {
		t.Fatalf("snapshot = %+v", snap)
	}
	if got := readFile(t, h.exe); got != "old-exe" {
		t.Errorf("exe = %q, must be untouched", got)
	}
	if exists(h.exe + DownloadSuffix) {
		t.Error("rejected download must be removed")
	}
}

func TestInstallOtherFailureMessage(t *testing.T) {
	// Requirement: any other install error is shown as
	// "The update could not be installed: <reason>".
	h := newHarness(t, "0.8.0", &fakeReleases{latest: releaseWith("v0.9.0"), files: map[string]string{}})
	h.u.Check()
	h.u.Start()
	h.u.Wait()

	snap := h.u.Snapshot()
	if snap.State != StateFailed || !strings.HasPrefix(snap.Message, "The update could not be installed: ") {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestInstallMissingAssetFails(t *testing.T) {
	// Requirement: a release without the exe asset fails clearly instead of panicking.
	rel := Release{Tag: "v0.9.0"}
	h := newHarness(t, "0.8.0", &fakeReleases{latest: rel})
	h.u.Check()
	h.u.Start()
	h.u.Wait()
	if snap := h.u.Snapshot(); snap.State != StateFailed {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestStartIgnoredWhenNothingToInstall(t *testing.T) {
	// Requirement: Start from idle (or while already downloading/ready) does nothing.
	h := newHarness(t, "0.9.0", &fakeReleases{latest: releaseWith("v0.9.0")})
	h.u.Check()
	h.u.Start()
	h.u.Wait()
	if snap := h.u.Snapshot(); snap.State != StateIdle || len(h.changes) != 0 {
		t.Errorf("snapshot = %+v changes = %v", snap, h.changes)
	}
}

func TestStartWhileDownloadingIsIgnored(t *testing.T) {
	// Requirement: a double-click on Update must not start two installs.
	gate := make(chan struct{})
	h := newHarness(t, "0.8.0", &fakeReleases{latest: releaseWith("v0.9.0"), files: goodFiles("new-exe"), gate: gate})
	h.u.Check()
	h.u.Start()
	h.u.Start()
	if snap := h.u.Snapshot(); snap.State != StateDownloading {
		t.Fatalf("snapshot = %+v", snap)
	}
	close(gate)
	h.u.Wait()
	if snap := h.u.Snapshot(); snap.State != StateReady {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestRetryFromFailed(t *testing.T) {
	// Requirement: "Try again" after a failure re-runs the install and can succeed.
	releases := &fakeReleases{latest: releaseWith("v0.9.0"), files: map[string]string{}}
	h := newHarness(t, "0.8.0", releases)
	h.u.Check()
	h.u.Start()
	h.u.Wait()
	if h.u.Snapshot().State != StateFailed {
		t.Fatal("first attempt should fail")
	}
	releases.files = goodFiles("new-exe")
	h.u.Start()
	h.u.Wait()
	if snap := h.u.Snapshot(); snap.State != StateReady {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestFinishRelaunchesOnlyWhenReady(t *testing.T) {
	// Requirement: Restart starts the new exe at the app's own path, but only
	// once the update is ready. Finish reports whether it relaunched, so the
	// app quits only after a successful relaunch (never with nothing running),
	// and a relaunch failure is returned to the caller.
	h := newHarness(t, "0.8.0", &fakeReleases{latest: releaseWith("v0.9.0"), files: goodFiles("new-exe")})
	if relaunched, err := h.u.Finish(); relaunched || err != nil || len(h.launched) != 0 {
		t.Fatalf("Finish before ready: relaunched=%v err=%v launched=%v", relaunched, err, h.launched)
	}
	h.u.Check()
	h.u.Start()
	h.u.Wait()
	if relaunched, err := h.u.Finish(); !relaunched || err != nil {
		t.Fatalf("relaunched=%v err=%v", relaunched, err)
	}
	if len(h.launched) != 1 || h.launched[0] != h.exe {
		t.Fatalf("launched = %v", h.launched)
	}

	h.launchEr = errors.New("boom")
	if relaunched, err := h.u.Finish(); relaunched || err == nil {
		t.Errorf("relaunched=%v err=%v, want failure", relaunched, err)
	}
}
