# 4. Build steps, from zero

Run in a Linux shell with Go 1.22+ and git. Every file named here is in the repo; open it for the exact text.

## 4.1 Get the inputs
1. Download `cadence-win-tool-specs` from Drive (README, `mac/`, `spec/`, `windows/`).
2. Download the Cadence-win bundle parts and the SHA256SUMS file, check them, rebuild and clone:
   ```
   sha256sum -c SHA256SUMS-*.txt
   cat lakshanir8--Cadence-win.bundle.part-0* > cw.bundle
   git clone cw.bundle cw
   git -C cw show origin/ws/win-app:Sources/CadenceCore/Support/FileRoots.swift
   git -C cw show origin/ws/win-app-uitests:Sources/CadenceCore/Support/AppIdentity.swift
   git -C cw show origin/ws/win-app-uitests:Tests/CadenceCoreTests/AppLogTests.swift
   ```
   `FileRoots.swift` gives the Windows data folder rule, `AppIdentity.swift` gives `CadenceWin`, the tests give
   the behaviour to mirror.

## 4.2 Create the Go module
```
mkdir applog-win && cd applog-win && git init -b v0.1-scaffold
printf 'module github.com/lakshanir8/applog-win\n\ngo 1.22\n' > go.mod
mkdir -p applog cmd/applog parity/mac parity/swift/Sources/Gen docs .github/workflows
```

## 4.3 Write the library
- `applog/record.go`: Category, Operation, Code lists (copied from the Swift enums in order), Level, Outcome,
  `Record.Level()` and `Record.Message()`, `NewRecord` clamp, store-failure mapping, `LogResult`.
- `applog/event.go`, `event_windows.go`, `event_other.go`: `EventPayload` (pure level and text mapping),
  `EventLogSink` (advapi32 `RegisterEventSourceW`, `ReportEventW`, `DeregisterEventSource` through `syscall`, no
  dependencies), `Multi`.
- `applog/sink.go`: `Roots`, `DataDir`, `DefaultFile`, `FileSink` (debug skipped, rollover at 1,000,000 bytes,
  failures swallowed), `Diagnostics`, `Stopwatch`, `System`.

## 4.4 Write the CLI
`cmd/applog/main.go`: `log`, `diagnostics [n]`, `path`. `parse` accepts only words from the fixed lists and the
exact argument counts; otherwise exit code 2 and nothing is written.

## 4.5 Vendor the Swift originals
```
cp mac/AppLog.swift      parity/mac/AppLog.swift
cp windows/AppLog.swift  parity/swift/Sources/Gen/AppLog.swift
```
Add `parity/swift/Package.swift` (one executable target), a stub `FileRoots.swift` so the verbatim file compiles
outside Cadence-win, and `main.swift`, which prints the vocabulary, 4,752 record lines (every operation x every
code x four outcomes x timings -5, 0, 12, 249, 250, 1000), a line per category, the file sink's lines for a fixed
sequence and a 20-step rollover size trace.

## 4.6 Tests
`applog/applog_test.go` (behaviour and the Windows `AppLogTests.swift` mirrors), `applog/parity_test.go` (golden),
`applog/source_parity_test.go` (Mac source compared directly), `cmd/applog/main_test.go` (CLI). See doc 5.

## 4.7 Golden file
CI job `swift-golden` runs the Swift generator in the `swift:6.0` container and diffs it with `parity/golden.txt`.
The first run (empty golden) failed on purpose and uploaded the generated output as an artifact; that file was
downloaded and committed as `parity/golden.txt`. From then on a difference in either direction fails CI.

## 4.8 CI (`.github/workflows/ci.yml`)
Actions are pinned to commit SHAs. Jobs:
- `test` (windows-latest): `gofmt -l` clean, `go vet`, `go test`, build `applog.exe`, CLI smoke test (free text
  rejected, diagnostics show the lines), run as a freshly created standard user with a clean environment (see
  doc 5), upload the exe (non-gating).
- `swift-golden` (ubuntu, Swift 6.0): the Swift original's output equals `golden.txt`.
- `swift-windows` (windows-latest): installs Swift with `winget install Swift.Toolchain`, builds with
  `-Xcc -D_ALLOW_COMPILER_AND_STL_VERSION_MISMATCH` (the recipe Cadence-win's own CI uses) and checks that the
  Swift original run on Windows also equals `golden.txt`.
- `swift-macos` (macos-latest): copies the verbatim Mac `AppLog.swift` into `parity/swift-mac` (platform macOS 13, a
  stub `CadenceCore.StoreFailure`), builds and runs it, diffs its output with `golden.txt`, checks the StoreFailure
  mapping, and reads the real os.Logger entries back with `log show`.

## 4.9 Problems met and fixes
| Problem | Cause | Fix |
|---|---|---|
| `gofmt` failed on Windows | git `autocrlf` turned sources into CRLF | `.gitattributes`: `* text=auto eol=lf` |
| Artifact upload failed | The Lakinstinct account's artifact storage quota was full | `continue-on-error` on that step only |
| Commits attributed to an unrelated GitHub user `noreply` | placeholder email `noreply@users.noreply.github.com` | History rewritten to `330763242+Lakinstinct@users.noreply.github.com`, branch force-pushed once with the user's approval |
| Wrong data folder (`Cadence`) | guessed | read `FileRoots.swift` and `AppIdentity.swift`: `CadenceWin` |
| `swift-windows`: `could not build module 'ucrt'` | stock `compnerd/gha-setup-swift` toolchain on this runner image | use the winget install and `-Xcc` flag Cadence-win already proves |
| Standard-user step reported the admin's path | `Start-Process -Credential` inherited the admin environment | add `-UseNewEnvironment` |

## 4.10 Build the exe
```
GOOS=windows GOARCH=amd64 go build -trimpath -o applog.exe ./cmd/applog
```
