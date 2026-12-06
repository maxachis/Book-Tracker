package update

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func digestOf(data string) string {
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

func TestParseSums(t *testing.T) {
	// Requirement: SHA256SUMS.txt as written by `sha256sum` (text or binary
	// mode, LF or CRLF) is understood; non-entry lines are ignored.
	hash := digestOf("x")
	text := hash + "  book-tracker.exe\r\n" + "garbage line\n" + hash + " *other.bin\n"
	sums := ParseSums(text)
	if sums["book-tracker.exe"] != hash || sums["other.bin"] != hash || len(sums) != 2 {
		t.Errorf("ParseSums = %v", sums)
	}
}

func TestSumsVerify(t *testing.T) {
	// Requirement: only a file whose SHA-256 matches its listed entry may be
	// installed; unlisted files and mismatches are rejected, mismatches with
	// the ErrChecksumMismatch sentinel so the user gets the dedicated message.
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	if err := os.WriteFile(path, []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name         string
		sums         Sums
		wantErr      bool
		wantMismatch bool
	}{
		{name: "match", sums: Sums{"book-tracker.exe": digestOf("content")}},
		{name: "mismatch", sums: Sums{"book-tracker.exe": digestOf("other")}, wantErr: true, wantMismatch: true},
		{name: "unlisted", sums: Sums{}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.sums.Verify(VerifyOptions{Path: path, Name: "book-tracker.exe"})
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if errors.Is(err, ErrChecksumMismatch) != c.wantMismatch {
				t.Errorf("errors.Is mismatch = %v, want %v", !c.wantMismatch, c.wantMismatch)
			}
		})
	}
}
