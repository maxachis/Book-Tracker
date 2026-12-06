package update

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// Sums maps a release file's name to its lowercase hex SHA-256, as listed in SHA256SUMS.txt.
type Sums map[string]string

// ErrChecksumMismatch means a download is not the file the release published.
var ErrChecksumMismatch = fmt.Errorf("a downloaded file did not match its checksum")

// "<64 hex>  name" (text mode) or "<64 hex> *name" (binary mode), as sha256sum writes.
var sumsLine = regexp.MustCompile(`^([0-9a-fA-F]{64}) [ *](.+)$`)

// ParseSums reads a SHA256SUMS.txt; lines that are not entries are skipped.
func ParseSums(text string) Sums {
	sums := Sums{}
	for _, line := range strings.Split(text, "\n") {
		if match := sumsLine.FindStringSubmatch(strings.TrimRight(line, "\r")); match != nil {
			sums[match[2]] = strings.ToLower(match[1])
		}
	}
	return sums
}

// VerifyOptions configures Sums.Verify.
type VerifyOptions struct {
	Path string // the downloaded file
	Name string // the name it is listed under
}

// Verify checks the file's SHA-256 against the listed one. An unlisted file fails.
func (s Sums) Verify(opts VerifyOptions) error {
	want, listed := s[opts.Name]
	if !listed {
		return fmt.Errorf("%s is not in the checksum list, so it cannot be verified", opts.Name)
	}
	got, err := fileDigest(opts.Path)
	if err != nil {
		return fmt.Errorf("hash %s: %w", opts.Path, err)
	}
	if got != want {
		return fmt.Errorf("%w: %s", ErrChecksumMismatch, opts.Name)
	}
	return nil
}

func fileDigest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }() // read-only handle; close error is irrelevant
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
