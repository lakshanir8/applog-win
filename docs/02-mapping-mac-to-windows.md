# 2. Mapping: Swift to Go

| Swift (AppLog.swift) | Go (`applog`) | Notes |
|---|---|---|
| `enum LogCategory: String` (store, writer, presence, housekeeping, ui) | `type Category string` + `Categories` | Same order. A string type, so the value is the raw word. |
| `enum LogOperation: String` (22 cases, raw values like `write.planAdd`) | `type Operation string` + `Operations` | Same raw words and order. |
| `enum LogCode: String` (9 cases, `newer_schema`, `disk_full`, `agent_not_ready`) | `type Code string` + `Codes` | Same words and order. |
| `LogCode.init(_ kind: StoreFailure.Kind)` | `CodeFor(StoreFailureKind) Code` | Unknown kind becomes `other`. Windows reference keeps this beside the store port; here it is in the library. |
| `enum LogLevel` (debug, info, notice, error) | `type Level` with `String()` | Strings match Swift's case names. |
| `LogRecord.Outcome` (`ok`, `failed(code)`, `retry(code, attempt)`, `gaveUp(code, attempt)`) | `Outcome` built by `OK()`, `Failed`, `Retry`, `GaveUp` | Unexported fields: callers cannot build free text into it. |
| `LogRecord.slowMillis = 250` | `SlowMillis` | |
| `LogRecord.init` (clamps millis with `max(0, ...)`) | `NewRecord` | |
| `LogRecord.level` | `Record.Level()` | Same branch order. |
| `LogRecord.message` | `Record.Message()` | `write.log ok 12ms`, `day.load failed code=busy 3ms`, `... retry code=busy attempt=1 0ms`, `... gave up code=x attempt=n Nms`. |
| `protocol AppLogSink` | `interface Sink` | |
| `OSLogSink` (os.Logger, subsystem + category, debug/info/notice/error) | `EventLogSink` + `EventPayload` | Windows Application event log. Source `CadenceWin` (= `AppLog.subsystem`), category = the record's category, string = `<category> <message>`. Level map: debug not written, info Information, notice Warning, error Error. Event ID = 100 + category index (store 100, writer 101, presence 102, housekeeping 103, ui 104), event category 1..5. |
| `FileLogSink(file:maxBytes:)` | `FileSink` / `NewFileSink` | Same line, same 1,000,000 default, same rollover, same swallowing. |
| `AppLog.system` | `System()` | `Multi{FileSink, EventLogSink}`: the file and the event log. `Multi` fans one record out to several sinks. |
| `AppLog.subsystem`, `fallbackSubsystem` | none | Names the macOS unified-log subsystem only. |
| `Stopwatch` (ContinuousClock) | `Stopwatch` (Go monotonic clock) | |
| `AppLogSink.log(_:_:_ result:since:)` | `LogResult(sink, cat, op, err, watch)` | A `StoreFailure` is logged by kind; any other error is logged as `other`, its text never. |
| `FileRoots.resolve` (Windows branch) | `Roots(env, home)` | `CADENCE_HOME` (with `~`), else `%LOCALAPPDATA%\CadenceWin`, else `<home>\AppData\Local\CadenceWin`. |
| `AppIdentity.dataFolderName = "CadenceWin"` | `DataFolderName` | |
| `FileRoots.logs` | `DefaultFile()` | `<home>\logs\app.log`. |
| (not in Swift) | `Diagnostics(file, n)` | "Copy diagnostics": last n lines, `app.log.1` then `app.log`. |
| (not in Swift) | `cmd/applog` | `log`, `diagnostics [n]`, `path`; rejects anything outside the fixed lists. |

Behavioural details copied from the Swift file sink: debug records are skipped; the timestamp is
`ISO8601DateFormatter` default (`2026-12-08T01:02:03Z`); rollover removes the old `.1` then moves the file; the
size test is `>= maxBytes` before writing the new line; the file is created on demand and opened for append.
