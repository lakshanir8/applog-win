# 3. Design decisions

1. **Go, not Swift.** The deliverable is a standalone exe a standard user can run, using free tools. Go builds a
   single static `applog.exe` with no runtime, no installer and no admin. Swift on Windows needs a multi-GB
   toolchain. The Swift original still runs in CI as the oracle (decision 6).
2. **Privacy by construction.** Same idea as the Mac file: no function accepts a string that reaches the log.
   Category, operation and code are string types whose values are fixed lists; `Outcome` fields are unexported;
   the CLI rejects any word outside the lists (exit code 2, nothing written); `LogResult` collapses any
   non-store error to `other`.
3. **Same data folder as Cadence-win.** `FileRoots.resolve` on Windows uses `%LOCALAPPDATA%\CadenceWin`. The
   first version of this port guessed `%LOCALAPPDATA%\Cadence`; reading `FileRoots.swift` and `AppIdentity.swift`
   from the bundle showed the real name, and it was corrected.
4. **Standard user, no admin.** Everything lives under the user's own `%LOCALAPPDATA%`. No registry, no service,
   no event log source (creating one needs admin), no Program Files, no network. Modes 0700/0600 are requested as
   on the Mac; on Windows the profile's inherited ACL (owner, SYSTEM, Administrators) is what protects them.
5. **Logging never breaks the caller.** Every file error is swallowed, as in the Swift sink.
6. **Prove parity against the original, not against a re-typed copy.** The Swift file is vendored verbatim, run in
   CI, and its output is the golden file the Go port must match byte for byte (see doc 5).
7. **LF line endings, enforced by `.gitattributes`.** The Swift sink writes `\n`. A first CI run failed on
   Windows because `autocrlf` turned the sources into CRLF and `gofmt -l` flagged them; `* text=auto eol=lf`
   fixed it and also keeps the golden file comparable.
8. **Actions pinned to commit SHAs** (SPEC 13, supply chain), with the tag in a comment. Tags were resolved with
   the GitHub tags API.
9. **Artifact upload does not gate CI.** The Lakinstinct account's artifact storage was full; the upload is
   `continue-on-error`. Tests are the gate.
10. **Event Log sink for `os.Logger`.** The Application event log is the Windows counterpart of the unified log.
    It needs no admin to write: `RegisterEventSourceW` with a source name that is not registered files the
    entry under Application, so a standard user can log. The cost is that Event Viewer shows Windows' "description
    cannot be found" preamble around the string; registering a message file needs admin and is not done. The
    entry carries one string, `<category> <message>`, built only from a `Record`, so it holds no free text.
    Mapping (see doc 2): debug is not written (os.Logger keeps debug in memory only, the file sink drops it, and
    a presence sample every half minute would flood a shared system log); info is Information; notice is Warning
    (os.Logger persists notice by default); error is Error. The event ID is 100 plus the category's position, so
    a filter by category works without a message file.
11. **Both sinks, not either.** `System()` writes the file (the support "copy diagnostics" source, which a user can
    read without Event Viewer) and the event log (central tools). A failure in one never stops the other.
