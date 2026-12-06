# update tests

- `version_test.go` — `ParseVersion` accepts `X.Y.Z`/`vX.Y.Z` and rejects `dev` and malformed text; `CompareVersions` orders numerically; `String` drops the `v`.
- `sums_test.go` — `ParseSums` reads `sha256sum` output (text/binary mode, CRLF); `Verify` accepts a match and rejects unlisted files and mismatches (with `ErrChecksumMismatch`).
- `replace_test.go` — `ReplaceExecutable` swaps the exe, keeps the old one as `.old`, tolerates a stale `.old`, and restores the original if the swap fails; `CleanupLeftovers` removes `.old`/`.download` and tolerates their absence.
- `release_test.go` — the GitHub client (against `httptest`) reads the latest release and sends the right headers, errors on non-200/bad JSON/missing tag, and `Download` enforces the size limit and leaves no partial file.
- `updater_test.go` — the state machine: newer → available; same/older/dev/offline/bad tag → idle; install success → ready with exe replaced; checksum mismatch and other errors → failed with the right message; Start ignored when idle or already downloading; retry from failed; Finish relaunches only when ready.
