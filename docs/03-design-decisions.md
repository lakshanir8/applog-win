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
10. **Why not an `os.Logger` equivalent (ETW / Event Log).** Both need admin or a manifest install. The file is
    what the Windows reference app already uses and what `cadence doctor` reads.
