package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const (
	// DefaultAPIBaseURL is GitHub's REST API root.
	DefaultAPIBaseURL = "https://api.github.com"
	// UserAgent identifies this client; GitHub rejects requests without one.
	UserAgent = "book-tracker-updater"
	// AcceptGitHubJSON asks for GitHub's JSON representation.
	AcceptGitHubJSON = "application/vnd.github+json"
	// AcceptBinary is sent when fetching an asset's bytes.
	AcceptBinary = "application/octet-stream"

	maxReleaseJSONBytes = 1 << 20 // a release listing is a few KiB; this bounds a hostile server
	downloadFilePerm    = 0o755   // the downloaded exe must be runnable
)

// Asset is one file attached to a release.
type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// Release is a published release.
type Release struct {
	Tag    string  `json:"tag_name"`
	Assets []Asset `json:"assets"`
}

// Asset finds an attached file by name.
func (r Release) Asset(name string) (Asset, bool) {
	for _, asset := range r.Assets {
		if asset.Name == name {
			return asset, true
		}
	}
	return Asset{}, false
}

// ClientOptions configures NewClient.
type ClientOptions struct {
	BaseURL string // API root; defaults to DefaultAPIBaseURL
	Repo    string // "owner/name"
	// HTTP is optional; the default has no overall timeout (callers pass a context).
	HTTP *http.Client
}

// Client reads one public repository's releases.
type Client struct {
	http    *http.Client
	baseURL string
	repo    string
}

// NewClient builds a client.
func NewClient(opts ClientOptions) *Client {
	httpClient := opts.HTTP
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	baseURL := strings.TrimRight(opts.BaseURL, "/")
	if baseURL == "" {
		baseURL = DefaultAPIBaseURL
	}
	return &Client{http: httpClient, baseURL: baseURL, repo: opts.Repo}
}

// Latest fetches the repository's latest published release.
func (c *Client) Latest(ctx context.Context) (Release, error) {
	url := fmt.Sprintf("%s/repos/%s/releases/latest", c.baseURL, c.repo)
	resp, err := c.get(ctx, getOptions{URL: url, Accept: AcceptGitHubJSON})
	if err != nil {
		return Release{}, fmt.Errorf("fetch latest release: %w", err)
	}
	defer func() { _ = resp.Body.Close() }() // body fully consumed or abandoned; nothing to recover
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("fetch latest release: the releases service answered %d", resp.StatusCode)
	}
	var rel Release
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxReleaseJSONBytes)).Decode(&rel); err != nil {
		return Release{}, fmt.Errorf("fetch latest release: unreadable response: %w", err)
	}
	if rel.Tag == "" {
		return Release{}, errors.New("fetch latest release: the latest release has no tag")
	}
	return rel, nil
}

// DownloadOptions configures Download.
type DownloadOptions struct {
	URL      string
	DestPath string
	// MaxBytes is the largest file accepted.
	MaxBytes int64
}

// Download saves a URL to DestPath. On any failure nothing is left at DestPath.
func (c *Client) Download(ctx context.Context, opts DownloadOptions) error {
	resp, err := c.get(ctx, getOptions{URL: opts.URL, Accept: AcceptBinary})
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	defer func() { _ = resp.Body.Close() }() // body fully consumed or abandoned; nothing to recover
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: the server answered %d", resp.StatusCode)
	}
	if err := saveLimited(resp.Body, opts); err != nil {
		_ = os.Remove(opts.DestPath) // best-effort: drop the partial file
		return fmt.Errorf("download: %w", err)
	}
	return nil
}

func saveLimited(body io.Reader, opts DownloadOptions) error {
	out, err := os.OpenFile(opts.DestPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, downloadFilePerm)
	if err != nil {
		return err
	}
	// One byte past the limit distinguishes "too big" from "exactly the limit".
	written, copyErr := io.Copy(out, io.LimitReader(body, opts.MaxBytes+1))
	closeErr := out.Close()
	switch {
	case copyErr != nil:
		return copyErr
	case written > opts.MaxBytes:
		return fmt.Errorf("the file is larger than the allowed %d bytes", opts.MaxBytes)
	}
	return closeErr
}

type getOptions struct {
	URL    string
	Accept string
}

func (c *Client) get(ctx context.Context, opts getOptions) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, opts.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", opts.Accept)
	return c.http.Do(req)
}
