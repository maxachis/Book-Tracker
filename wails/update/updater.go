package update

import (
	"context"
	"fmt"
	"os/exec"
	"sync"
	"time"
)

// State is where the update flow stands. The values are what the page reads.
type State string

const (
	StateIdle        State = "idle"
	StateAvailable   State = "available"
	StateDownloading State = "downloading"
	StateReady       State = "ready"
	StateFailed      State = "failed"
)

const (
	// Repo is the GitHub repository releases are published to.
	Repo = "maxachis/Book-Tracker"
	// EventName is the Wails event emitted with a Snapshot on every state change.
	EventName = "update:changed"
	// ExeAssetName is the release asset holding the Windows executable.
	ExeAssetName = "book-tracker.exe"
	// ChecksumsAssetName is the release asset listing each asset's SHA-256.
	ChecksumsAssetName = "SHA256SUMS.txt"

	// MaxChecksumsBytes bounds the checksum list download.
	MaxChecksumsBytes = 64 << 10
	// MaxExeBytes bounds the executable download.
	MaxExeBytes = 200 << 20

	// DefaultCheckTimeout bounds the latest-release lookup.
	DefaultCheckTimeout = 15 * time.Second
	// DefaultInstallTimeout bounds download, verification and swap together.
	DefaultInstallTimeout = 10 * time.Minute

	// MessageChecksum is shown when the download does not match its checksum.
	MessageChecksum  = "The downloaded update did not match its checksum, so it was not installed. Try again."
	messageFailedFmt = "The update could not be installed: %v"

	sumsTempPattern = "book-tracker-sums-*"
)

// Snapshot is what the page reads. The frontend depends on these field names.
type Snapshot struct {
	State   State  `json:"state"`
	Version string `json:"version"`
	Message string `json:"message"`
}

// Releases is the part of the GitHub client the updater uses.
type Releases interface {
	Latest(ctx context.Context) (Release, error)
	Download(ctx context.Context, opts DownloadOptions) error
}

// Timeouts bounds the two kinds of network work. Zero values use the defaults.
type Timeouts struct {
	Check   time.Duration
	Install time.Duration
}

// Options configures New.
type Options struct {
	Running  string // running version: "X.Y.Z", or "dev" (never updates)
	Exe      string // absolute path of the running executable
	Releases Releases
	// OnChange is called after every state change, outside the updater's lock.
	OnChange func(Snapshot)
	// Relaunch starts the executable at the given path; defaults to starting it detached.
	Relaunch func(exe string) error
	Timeouts Timeouts
}

// Updater is the update state machine. All methods are safe for concurrent use.
type Updater struct {
	opts    Options
	running Version
	runOK   bool
	work    sync.WaitGroup

	mu      sync.Mutex
	state   State
	target  Release
	version string
	message string
}

// New creates an updater in the idle state.
func New(opts Options) *Updater {
	if opts.Timeouts.Check == 0 {
		opts.Timeouts.Check = DefaultCheckTimeout
	}
	if opts.Timeouts.Install == 0 {
		opts.Timeouts.Install = DefaultInstallTimeout
	}
	if opts.Relaunch == nil {
		opts.Relaunch = startDetached
	}
	running, err := ParseVersion(opts.Running)
	return &Updater{opts: opts, running: running, runOK: err == nil, state: StateIdle}
}

func startDetached(exe string) error {
	return exec.Command(exe).Start()
}

// Snapshot reports the current state.
func (u *Updater) Snapshot() Snapshot {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.snapshotLocked()
}

func (u *Updater) snapshotLocked() Snapshot {
	return Snapshot{State: u.state, Version: u.version, Message: u.message}
}

// Wait blocks until background install work has ended.
func (u *Updater) Wait() { u.work.Wait() }

// Check asks GitHub for the latest release. Any failure leaves the state idle:
// being offline is not something to tell the reader about. Dev builds skip it.
func (u *Updater) Check() {
	if !u.runOK {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), u.opts.Timeouts.Check)
	defer cancel()
	latest, err := u.opts.Releases.Latest(ctx)
	if err != nil {
		return
	}
	version, err := ParseVersion(latest.Tag)
	if err != nil {
		return
	}
	u.transition(func() bool {
		if u.state != StateIdle || CompareVersions(version, u.running) <= 0 {
			return false
		}
		u.state, u.target, u.version = StateAvailable, latest, version.String()
		return true
	})
}

// Start begins downloading and installing the available update. It returns at
// once and is ignored in any state but available or failed (a retry).
func (u *Updater) Start() {
	u.transition(func() bool {
		if (u.state != StateAvailable && u.state != StateFailed) || u.target.Tag == "" {
			return false
		}
		u.state, u.message = StateDownloading, ""
		u.work.Add(1)
		go u.runInstall(u.target)
		return true
	})
}

// Finish starts the installed executable. It acts only in the ready state and
// reports whether the new executable was started, so the caller quits only then.
func (u *Updater) Finish() (relaunched bool, err error) {
	if u.Snapshot().State != StateReady {
		return false, nil
	}
	if err := u.opts.Relaunch(u.opts.Exe); err != nil {
		return false, fmt.Errorf("start the updated app: %w", err)
	}
	return true, nil
}

func (u *Updater) runInstall(target Release) {
	defer u.work.Done()
	ctx, cancel := context.WithTimeout(context.Background(), u.opts.Timeouts.Install)
	defer cancel()
	err := u.install(ctx, target)
	u.transition(func() bool {
		u.state, u.message = outcomeOf(err)
		return true
	})
}

// transition applies change under the lock and, if it reports a state change,
// announces the new snapshot after releasing the lock.
func (u *Updater) transition(change func() bool) {
	u.mu.Lock()
	changed := change()
	snap := u.snapshotLocked()
	u.mu.Unlock()
	if changed && u.opts.OnChange != nil {
		u.opts.OnChange(snap)
	}
}

func outcomeOf(err error) (State, string) {
	switch {
	case err == nil:
		return StateReady, ""
	case isChecksumMismatch(err):
		return StateFailed, MessageChecksum
	default:
		return StateFailed, fmt.Sprintf(messageFailedFmt, err)
	}
}
