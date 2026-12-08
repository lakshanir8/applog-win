# 5. Tests and proof

## 5.1 Go tests (all run on a Windows runner in CI)

| Test | What it checks |
|---|---|
| `TestVocabularyIsFixed` | 5 categories, 22 operations, 9 codes; the multi-word codes. |
| `TestMessages` | The four message shapes with exact strings. |
| `TestNegativeMillisClampToZero` | The `max(0, ...)` clamp. |
| `TestLevels` | Every level rule including the 249/250 ms edge and presence sample debug. |
| `TestFileLineFormatAndDebugDropped` | Exact file line with a fixed clock; debug not written. |
| `TestRotationKeepsOnePreviousFile` | One `.1` file only. |
| `TestWriteFailureIsSwallowed` | Unwritable location does not panic or return an error. |
| `TestDiagnosticsTailAcrossRotation`, `TestDiagnosticsMissingFileIsEmpty` | The "copy diagnostics" tail. |
| `TestDataFolderMatchesWindowsFileRoots` | `CADENCE_HOME`, `~`, `%LOCALAPPDATA%\CadenceWin`, fallback. |
| `TestEveryOperationAndOutcomeIsShapedLikeALogLine` | Mirror of the Windows `AppLogTests`: the regex over all operations x codes x outcomes. |
| `TestFileSinkOneShapedLinePerRecord` | Mirror: one shaped line per record, no free text. |
| `TestFileRollsOverAtItsLimit` | Mirror: maxBytes 200, 20 records, size < 400, `.1` exists. |
| `TestStoreFailureKindsMapToWords`, `TestLogResultNeverLogsErrorText` | Kind mapping; an error carrying a path and a title is logged as `other` only. |
| `TestParseAcceptsOnlyFixedVocabulary` (CLI) | Fixed words in, free text and wrong counts out. |
| `TestVocabularyEqualsMacSource` | Parses `parity/mac/AppLog.swift` and compares the three enum lists, in order, and `slowMillis`. |
| `TestMacAndWindowsReferenceShareTheRecordLogic` | The `LogRecord` block (level and message) and the enum blocks are textually identical between the Mac file and the Windows reference. |
| `TestEventPayloadMapsLevelsAndText` | Level to event type, ID, category and text for each level, including `failed missing` (Information) and a presence sample (not written). |
| `TestEventPayloadMatchesSwiftGolden` | For every record line in `golden.txt` (made by the real Swift): written exactly when the Swift level is not debug, type chosen by the Swift level, text equal to `<category> <Swift message>`. |
| `TestEventLogRoundTripOnWindows` (Windows runner) | Writes through the real Event Log under a unique test source and reads it back with `Get-WinEvent`: IDs, levels and exact strings; the debug record is absent. |
| `TestParityWithSwiftGolden` | The Go port prints `parity/golden.txt` byte for byte (4,768 lines). |

## 5.2 The parity proof

The Swift file is the specification, so it is the oracle:
1. `swift-golden` runs the verbatim Swift `AppLog.swift` on Linux and compares its output with `golden.txt`.
2. `swift-windows` runs the same Swift on a Windows runner and compares with the same `golden.txt`, so the Swift
   file sink behaves the same on Windows as on Linux.
3. `test` runs the Go port on Windows and compares it with the same `golden.txt`.
4. `swift-macos` runs the verbatim MAC `AppLog.swift` (`parity/mac/AppLog.swift`) on a macOS runner, and its
   category, operation, code, slowMillis, record and category-line output equals the same `golden.txt` lines. It also
   checks the `StoreFailure` mapping (`parity/mac-extra.golden`, mirrored by `TestLogResultMatchesMacExtraGolden`).
Four runs agree on one file, so the Go port equals the Swift original on every combination listed in the
golden file: all 22 x 9 x 4 x 6 record lines (level and message), the file lines and the rollover sizes.

The Mac file itself is tied in by `TestVocabularyEqualsMacSource` and
`TestMacAndWindowsReferenceShareTheRecordLogic`: its vocabulary equals Go's, and its record logic equals the
Windows reference that the golden file was produced from.

## 5.3 Standard user, not admin
CI creates a local user in the `Users` group only, copies the exe to a folder that user can write, runs it with
that user's own credentials, profile and a new environment, and checks: the log path is under that user's
`AppData\Local\CadenceWin\logs`, the file exists, diagnostics show the lines, and the process token has no high
integrity level and no enabled Administrators group.

## 5.4 Event Log proof on the runner
- Go test above (`TestEventLogRoundTripOnWindows`): write 5 records, read 4 back, debug absent.
- CI CLI smoke: `applog.exe log` as the runner writes to `CadenceWin`; `Get-WinEvent` finds Id 101/Information and
  Id 100/Error with the exact strings; no free text appears.
- Standard-user step: the freshly created Users-only account runs `applog.exe log housekeeping job.backup failed
  denied 7`; the admin shell then finds Id 103/Error with `housekeeping job.backup failed code=denied 7ms`, so a
  standard user can write the event log.

## 5.4 Mac readback
`swift-macos` logs through the real `OSLogSink` under a unique subsystem and reads the entries back with
`log show --style ndjson --info`. `readback.py` checks that each non-debug record appears with the expected category
and message (87 entries matched on the first run). Debug is not persisted by os.Logger, so it is not read back.

## 5.5 Known limits
- Event Viewer shows Windows' "description for Event ID cannot be found" text around the entry, because no message
  file is registered (registering one needs admin).
- The Event Log and os.Logger are different OS facilities, so their entries are never byte-compared with each other.
  Both are tied to the same `golden.txt` messages: `swift-macos` reads the real os.Logger entries back with
  `log show` (5.4), and `TestEventLogRoundTripOnWindows` plus the CI steps read the real Event Log back with
  Get-WinEvent.
- The "better than the Mac" parts are additive and do not change a Mac behaviour: the CLI, `Diagnostics`, the
  rejection of words outside the lists and `LogResult` collapsing foreign errors to `other`.
