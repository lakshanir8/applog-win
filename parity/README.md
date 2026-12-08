# parity

- `mac/AppLog.swift`: the Mac file, verbatim (Cadence commit b720f22). Compared by Go tests, and compiled and run by the `swift-macos` CI job (`swift-mac/`, `mac-extra.golden`).
- `swift/`: the Windows reference `AppLog.swift` verbatim plus a stub `FileRoots.swift` and a generator `main.swift`.
  CI (job `swift-golden`) builds and runs it on Linux with Swift 6.0 and diffs its output with `golden.txt`.
- `golden.txt`: the Swift original's output: vocabulary, 4,752 record lines (every operation x code x outcome x
  five timings), per-category lines, file-sink lines and a 20-step rollover size trace.
  `applog/parity_test.go` makes the Go port print the same and compares byte for byte.
