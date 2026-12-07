# Contributing

Work on a version branch (for example `v0.2-something`) and open a pull request. `main` is production and
changes only on a release merge.

Rules that do not bend:

- Parity with the Mac `AppLog.swift`: category, operation and failure words, message strings and levels must
  match it. Change the Mac source first, then this port.
- No free text. Nothing in a record may hold a title, note, label, path or error message (SPEC 13). Add a
  fixed word to a list instead.
- No network code, no admin rights, no files outside the user's data folder.
- Free tools only. Actions in CI are pinned to commit SHAs.

Before pushing: `gofmt -l .`, `go vet ./...`, `go test ./...`.
