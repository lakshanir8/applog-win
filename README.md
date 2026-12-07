# applog-win

[![ci](https://github.com/lakshanir8/applog-win/actions/workflows/ci.yml/badge.svg?branch=v0.1-scaffold)](https://github.com/lakshanir8/applog-win/actions/workflows/ci.yml)

Windows port of Cadence's `AppLog.swift`, for "copy diagnostics" support flows. A log line holds a fixed
category, a fixed operation, an outcome (`ok`, `failed`, `retry`, `gave up`), a fixed failure word, an attempt
number and milliseconds. Nothing else, so titles, notes and paths cannot reach the log (SPEC 13).

```
2026-12-08T01:02:03Z writer write.log ok 12ms
2026-12-08T01:02:04Z store day.load failed code=busy 3ms
2026-12-08T01:02:05Z presence presence.deliver retry code=busy attempt=1 0ms
```

- Library: Go package `github.com/lakshanir8/applog-win/applog`. Executable: `applog.exe`.
- Standard user, no admin, no network code, no dependencies.
- Log file: `%LOCALAPPDATA%\CadenceWin\logs\app.log` (same folder rules as the Cadence-win `FileRoots`:
  `CADENCE_HOME` wins, `~` is expanded, fallback `<home>\AppData\Local`). One previous file `app.log.1` once
  the file reaches 1,000,000 bytes. Debug records (a presence sample under 250 ms) are not written.
- Event Log: every record that `os.Logger` would persist also goes to the Windows Application event log, source
  `CadenceWin` (info = Information, notice = Warning, error = Error; debug not written). No admin needed.
- A failed write never breaks the caller.

## CLI

```
applog log <category> <operation> ok <ms>
applog log <category> <operation> failed <code> <ms>
applog log <category> <operation> retry|gaveup <code> <attempt> <ms>
applog diagnostics [n]     last n lines (default 200), previous file first
applog path
```

Anything outside the fixed lists exits with code 2 and writes nothing.

## Library

```go
sink := applog.System()
w := applog.NewStopwatch()
err := doStoreWork()
applog.LogResult(sink, applog.CatStore, applog.OpDayLoad, err, w) // only a StoreFailure kind is logged
sink.Log(applog.NewRecord(applog.CatWriter, applog.OpWriteLog, applog.OK(), 12))
text := applog.Diagnostics(file, 200)
```

## Parity

Vocabulary, levels and messages follow the Mac `AppLog.swift` (Cadence commit b720f22) and the Windows
reference (Cadence-win ws/win-app). See [CONTRIBUTING](CONTRIBUTING.md) and the [CHANGELOG](CHANGELOG.md).

License: GPL-3.0, see [LICENSE](LICENSE).
