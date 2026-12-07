# 1. Sources and scope

## Inputs

All inputs came from the Drive folder `Instinct - Work / cadence-win-tool-specs` and from the Cadence-win git bundle.

| Input | What it is |
|---|---|
| `mac/AppLog.swift` | The Mac original, Cadence repo commit b720f22 (CadenceUI/Logging). Uses `os.Logger`. |
| `windows/AppLog.swift` | The port already running in Cadence-win (branch ws/win-app, commit 80e41b8): same file with a file sink added and the store-failure mapping moved elsewhere. |
| `spec/SPEC-13-privacy-and-threats.md` | Privacy rules: counts and timestamps, never content, keystrokes, app names, prompts. |
| `spec/SPEC-7.4-where-it-lives.md` | Data folder layout: `logs/` rotated at 1 MB, folder 0700, files 0600. |
| `spec/SPEC-4.6-the-window.md` | The failure sorting (busy, denied, newer schema, disk full, corrupt, missing, collector) that the failure words follow. |
| Cadence-win bundle (`lakshanir8--Cadence-win.bundle.part-000..011`, 12 parts, SHA256SUMS verified) | Source of `FileRoots.swift`, `AppIdentity.swift` and `AppLogTests.swift` on branch ws/win-app-uitests. Reassembled with `cat part-0* > cw.bundle; git clone cw.bundle`. |

## Behaviour to replicate

- A log line is built only from a record: a fixed category, a fixed operation, an outcome (`ok`, `failed`, `retry`,
  `gave up`), a fixed failure word, an attempt number and milliseconds. No field can hold free text.
- Levels: `failed missing` is info (a first run, not an error), other failures and `gave up` are error, `retry` is
  notice, a success of 250 ms or more is notice, a presence sample is debug.
- File sink: one line `<ISO8601 UTC> <category> <message>`; debug is not written; at 1,000,000 bytes the file
  moves to `app.log.1`; a write failure is swallowed.

## Scope

In: the AppLog behaviour above, Windows file location and permissions, a "copy diagnostics" read, a small CLI.
The Windows counterpart of the Mac `os.Logger` sink: the Application event log (source `CadenceWin`), written
alongside the file.
Out: the presence pipeline and the live idle reader (`GetLastInputInfo`), which belong to a separate tool.
