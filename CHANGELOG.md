# Changelog

## 0.1.0 (unreleased, branch v0.1-scaffold)
- Port of Cadence `AppLog.swift`: 5 categories, 22 operations, 9 failure words, ok / failed / retry / gave up.
- Same message strings and levels (failed missing is info; slow success is notice; presence sample is debug).
- File sink at `%LOCALAPPDATA%\CadenceWin\logs\app.log`, one previous file at 1,000,000 bytes, debug not written,
  write failures swallowed. `CADENCE_HOME` overrides the folder.
- Windows Event Log sink (counterpart of the Mac `OSLogSink`): Application log, source `CadenceWin`, no admin
  needed. `System()` writes the file and the event log.
- `swift-macos` CI job: runs the verbatim Mac `AppLog.swift` on macOS, diffs with `golden.txt`, reads os.Logger back.
- Store failure kinds map onto failure words; `LogResult` never logs error text.
- `applog.exe`: `log`, `diagnostics [n]`, `path`. Anything outside the fixed lists is rejected.
- Tests mirror the Windows `AppLogTests.swift` (line shape, file sink, rollover) plus level, mapping and CLI tests.
