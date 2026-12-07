# applog-win

Windows port of Cadence's `AppLog.swift`. A log line holds a fixed category, a fixed operation, an outcome
(`ok`, `failed`, `retry`, `gave up`), a fixed failure code, an attempt number and milliseconds. Nothing else,
so titles, notes and paths cannot reach the log (SPEC 13).

- Library: Go package `applog`. Executable: `applog.exe` (`log`, `diagnostics [n]`, `path`).
- Log file: `%LOCALAPPDATA%\Cadence\logs\app.log`, one previous file `app.log.1` past 1 MB. Standard user, no admin.
  `CADENCE_DATA_DIR` overrides the folder.
- Line: `2026-12-08T01:02:03Z writer write.log ok 12ms`. Debug records (presence samples under 250 ms) are not written.
- No network code.

License: GPL-3.0 (see LICENSE).
