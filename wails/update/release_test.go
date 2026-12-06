package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewClient(ClientOptions{BaseURL: srv.URL, Repo: "owner/repo"})
}

func TestLatestReturnsTagAndAssets(t *testing.T) {
	// Requirement: the client asks the public releases API for the latest
	// release of the configured repo, identifying itself, and exposes the tag
	// and each asset's browser_download_url.
	var gotPath, gotUA, gotAccept string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotUA, gotAccept = r.URL.Path, r.Header.Get("User-Agent"), r.Header.Get("Accept")
		_, _ = w.Write([]byte(`{"tag_name":"v0.9.0","assets":[{"name":"book-tracker.exe","browser_download_url":"http://x/exe"}]}`))
	})
	rel, err := c.Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rel.Tag != "v0.9.0" {
		t.Errorf("tag = %q", rel.Tag)
	}
	asset, ok := rel.Asset("book-tracker.exe")
	if !ok || asset.BrowserDownloadURL != "http://x/exe" {
		t.Errorf("asset = %+v ok=%v", asset, ok)
	}
	if gotPath != "/repos/owner/repo/releases/latest" {
		t.Errorf("path = %q", gotPath)
	}
	if gotUA != UserAgent || gotAccept != AcceptGitHubJSON {
		t.Errorf("headers UA=%q Accept=%q", gotUA, gotAccept)
	}
}

func TestLatestFailures(t *testing.T) {
	// Requirement: a non-200 answer, unreadable JSON, or a release without a
	// tag is an error (the updater then stays silent rather than guessing).
	cases := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"non-200", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "limit", http.StatusForbidden) }},
		{"bad json", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("not json")) }},
		{"missing tag", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"assets":[]}`)) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := newTestClient(t, c.handler).Latest(context.Background()); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestDownload(t *testing.T) {
	// Requirement: a download is saved whole, refuses files over the size
	// limit, and never leaves a partial file behind on failure.
	cases := []struct {
		name     string
		status   int
		body     string
		max      int64
		wantErr  bool
		wantFile bool
	}{
		{name: "ok", status: 200, body: "12345", max: 5, wantFile: true},
		{name: "oversized", status: 200, body: "123456", max: 5, wantErr: true},
		{name: "non-200", status: 404, body: "nope", max: 100, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(c.status)
				_, _ = w.Write([]byte(c.body))
			})
			dest := filepath.Join(t.TempDir(), "out")
			err := client.Download(context.Background(), DownloadOptions{URL: client.baseURL + "/asset", DestPath: dest, MaxBytes: c.max})
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			_, statErr := os.Stat(dest)
			if (statErr == nil) != c.wantFile {
				t.Errorf("file present = %v, want %v", statErr == nil, c.wantFile)
			}
			if c.wantFile {
				if b, _ := os.ReadFile(dest); !strings.EqualFold(string(b), c.body) {
					t.Errorf("content = %q", b)
				}
			}
		})
	}
}
