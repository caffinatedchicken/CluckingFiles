# Rules for contributors and AI agents

Read README.md, ARCHITECTURE.md and SECURITY.md first. The security rules are requirements.

## Working method
- **One milestone at a time.** Do not start the next milestone before the current one is verified on Windows and recorded in DEVELOPMENT_STATUS.md.
- **Planning before code** for anything that touches the operation engine: describe the change, the failure cases and how they are tested.
- **Do not claim what is not verified.** "Implemented" and "verified on Windows" are different states and are written down separately.
- Repeated test attempts must not hide instability: if something only works on the second try, that is a finding.

## Code
- Go, `gofmt`, `go vet` clean. Milestones 1–3: standard library + `golang.org/x/sys/windows` only.
- No new dependency without an entry in docs/RESEARCH.md (licence, maintenance, size, why).
- The UI never changes files itself; everything goes through `internal/ops`.
- Every destructive code path has a test that uses a temporary directory, including links, long paths and cancellation.
- No network code before milestone 5. After that: off by default, no silent direct fallback, no credentials in plain text or logs.
- No telemetry of any kind.

## Never
- Overwrite, delete or move a file without it being in a confirmed plan.
- Follow a link during a recursive operation.
- Delete the source of a cross-volume move before the copy is verified.
- Change Windows security settings or work around antivirus, UAC or locks.

## Communication
Documentation in English. The project owner communicates in Danish.
