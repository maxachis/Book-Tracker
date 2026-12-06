package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func isChecksumMismatch(err error) bool { return errors.Is(err, ErrChecksumMismatch) }

// install downloads the release's exe, verifies it against the release's
// checksum list, and swaps it in for the running exe. On failure the running
// exe is untouched and no download is left behind.
func (u *Updater) install(ctx context.Context, target Release) error {
	sums, err := u.fetchSums(ctx, target)
	if err != nil {
		return err
	}
	exeAsset, ok := target.Asset(ExeAssetName)
	if !ok {
		return fmt.Errorf("the release has no %s", ExeAssetName)
	}
	download := u.opts.Exe + DownloadSuffix
	err = u.opts.Releases.Download(ctx, DownloadOptions{URL: exeAsset.BrowserDownloadURL, DestPath: download, MaxBytes: MaxExeBytes})
	if err != nil {
		return err
	}
	if err := sums.Verify(VerifyOptions{Path: download, Name: ExeAssetName}); err != nil {
		_ = os.Remove(download) // best-effort: never leave an unverified exe beside the app
		return err
	}
	if err := ReplaceExecutable(ReplaceOptions{Exe: u.opts.Exe, Replacement: download}); err != nil {
		_ = os.Remove(download) // best-effort: the swap failed, drop the unused download
		return err
	}
	return nil
}

// fetchSums downloads and parses the release's checksum list.
func (u *Updater) fetchSums(ctx context.Context, target Release) (Sums, error) {
	asset, ok := target.Asset(ChecksumsAssetName)
	if !ok {
		return nil, fmt.Errorf("the release has no %s", ChecksumsAssetName)
	}
	tmp, err := os.CreateTemp(filepath.Dir(u.opts.Exe), sumsTempPattern)
	if err != nil {
		return nil, err
	}
	path := tmp.Name()
	_ = tmp.Close()                        // only the name is needed; Download reopens it
	defer func() { _ = os.Remove(path) }() // best-effort temp cleanup
	err = u.opts.Releases.Download(ctx, DownloadOptions{URL: asset.BrowserDownloadURL, DestPath: path, MaxBytes: MaxChecksumsBytes})
	if err != nil {
		return nil, err
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseSums(string(text)), nil
}
