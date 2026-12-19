# CluckingFiles – remote access, transfer engine and FXP (plan)

Status: **planned – no network code exists yet.** Written 2026-12-19 from the owner's brief "Advanced File Transfer & FXP". Nothing in this document is implemented, tested or verified unless DEVELOPMENT_STATUS.md says so with evidence.

Order stays as agreed: stable local file management first (M1b → M4), then remote connectivity, then queues across providers, and FXP and cross-protocol transfers last.

## 1. Words used here

| Word | Meaning |
|---|---|
| **Provider** | Something a pane can show: local disk, SFTP, FTP/FTPS, WebDAV. |
| **Direct (server-to-server)** | The data goes straight from server A to server B. Nothing passes through this PC. Only native FXP (FTP↔FTP) and same-server copy. |
| **Relayed** | The PC downloads from A and uploads to B at the same time, as one stream. No full local copy is kept. Works between any two providers. |
| **Leg** | One connection a transfer uses (control or data, to A or to B). Each leg has its own encryption and proxy state, shown in the UI. |

The plan view and the queue always say **Direct** or **Relayed via this PC**. Nothing switches between them without asking.

## 2. Components

```
cmd/cluckingfiles  (Win32 GUI)
   │
internal/ops        plan → confirm → execute (M1b, local)
internal/transfer   queue, workers, retry, limits, journal   ← GUI-free, reusable by CluckLoader
internal/provider   interface + local implementation
internal/remote/... sftp, ftp, webdav  (built only when network is enabled; off by default)
internal/netpolicy  dial rules: direct / SOCKS5 / HTTP CONNECT, Proxy Lock, DNS rule
internal/secret     DPAPI / Credential Manager
internal/profiles   server manager storage (no secrets in the file)
```

### Provider interface (sketch)
`Stat`, `List` (streamed, for huge folders), `OpenRead(path, offset)`, `CreateTemp(dir, name) → writer + commit/abort`, `Rename`, `Remove`, `Mkdir`, `Caps()`.

`Caps()` reports what this provider can do *on this server*, found by asking rather than guessing: resume read (FTP `REST`, SFTP offset, HTTP `Range`), resume write, server-side hash (FTP `HASH`/`XSHA256`/`XMD5`, none for most SFTP/WebDAV), server-side copy (WebDAV `COPY`, SFTP `copy-data` extension where offered), FXP role support (FTP only).

### Transfer engine
- **Queue** persisted as a small JSON journal next to the portable exe (or `%APPDATA%\CluckingFiles` when installed). Never contains passwords – only a profile id.
- **Jobs → items**: a folder job expands into items when it starts, so a 100 000-file job does not sit in memory as a plan.
- **Workers**: configurable parallel count (global and per server, default 2 per server).
- **Pause / resume / cancel** per job and per item. Resume after restart uses the provider's offset support; when a side cannot resume, the item restarts and the UI says so.
- **Retry with backoff**: 3 tries by default, 2 s → 8 s → 30 s, jittered. Every retry is logged and counted in the item's history – a transfer that only succeeded on try 3 is shown as such, never as a clean success.
- **Bandwidth limit**: token bucket, global and per job.
- **Speed and ETA**: moving average over 5 s.
- **Temp names**: writes go to `name.cluckpart`, renamed on success (same rule as local M1b). When a server cannot rename (rare WebDAV setups), the item is marked "written in place" before it starts.
- **Verification**: if both sides offer the same hash, compare; otherwise size + optional read-back hash, chosen by the user. The result is stated precisely: "verified by SHA-256 on both servers", "size only", "not verified".
- **Conflicts**: same classes as M1b (overwrite, skip, rename, newer, ask), plus "resume if smaller" for partial files.
- **History**: finished jobs kept with per-item errors in plain language and the raw error as detail.

## 3. Server manager
- Folders, Quick Connect, host, port, protocol, starting directory, connection and transfer settings.
- **Host keys (SFTP)**: first connection shows the fingerprint and asks; stored in the profile; a changed key blocks the connection with a clear warning. No "accept all".
- **TLS (FTPS, WebDAV)**: system certificate store; a self-signed certificate can be pinned by fingerprint after asking. Expired or mismatched certificates block.
- **Secrets**: Windows Credential Manager (`CredWriteW`/`CredReadW` via advapi32) or DPAPI (`CryptProtectData`) – both reachable with the Go standard `syscall` package, no extra library needed. Profiles file holds no secrets.
- **Export/import**: JSON without passwords by default; with passwords only by explicit choice, encrypted with a passphrase the user types.

## 4. Network policy and CLUCKIFY

Each profile has its own route:

| Route | Notes |
|---|---|
| Direct | Default only if the user picks it. |
| SOCKS5 | Host names sent to the proxy (remote DNS); no local lookup. |
| HTTP CONNECT | For SFTP, FTPS control and WebDAV; FTP data channels where the proxy allows. |
| CLUCKIFY preset | A SOCKS5 profile pointing at a CLUCKIFY port the user chooses (e.g. 127.0.0.1:3687 for A and 127.0.0.1:3688 for B – examples, not hardcoded). |

**Proxy Lock (fail-closed)**: when on, every leg for that profile must go through its proxy. Proxy down → the connection fails with "Proxy not reachable – nothing was sent". No direct retry, ever. Implemented in one place (`netpolicy.Dial`) so no code path can open a socket around it; a unit test fails the build if any remote package imports `net` dialing directly.

**FTP specifics under a proxy**
- Passive mode only; active (`PORT`) is refused under a proxy.
- The address a server returns in `PASV`/`EPSV` is **not trusted**: data connections go to the control host the user configured. A server pointing the data channel at another address (another host, a private or loopback range) is refused and reported – this is the "unexpected server-provided data endpoint" test.
- IPv6: `EPSV`; a profile may be set to IPv4 only so traffic cannot slip out over IPv6 outside the proxy.

**Native FXP and the proxy – disclosed, not hidden**: with FXP the control connections go through each profile's proxy, but the **data flows between the two servers** and is outside this PC's proxy and outside CLUCKIFY. The confirmation dialog says so in both languages before the first FXP transfer to a pair of servers, and the queue shows a "data outside proxy" mark.

## 5. FXP

- **Capability detection**: `FEAT` on both servers (look for `SSCN`, `CPSV`, `PROT`), then a tiny probe transfer when the user asks for FXP the first time. Many servers refuse FXP by default to prevent FTP bounce attacks; a refusal is shown as "server B does not allow site-to-site transfers" with the server's reply.
- **Plain FXP**: `PASV` on the source, `PORT <source address>` on the destination, `STOR` on destination, `RETR` on source.
- **Secure FXP**: `SSCN ON` (or `CPSV` in place of `PASV`) so the servers negotiate TLS between themselves, with `PROT P` on both. **Caveat shown to the user:** the two servers usually do not verify each other's certificates, so the data channel is encrypted but not authenticated between them.
- **Never a silent downgrade**: if secure FXP is not possible, the choices are (1) relay through this PC with each leg encrypted, (2) plain FXP with an explicit "data unencrypted between servers" warning, (3) cancel. Option 2 is never pre-selected.

## 6. Relayed and cross-protocol transfers
- A reader on A and a writer on B joined by a bounded buffer (default 4 MiB); no full local copy.
- Each leg keeps its own encryption and proxy rules; the plan shows both, e.g. "SFTP (encrypted, via 127.0.0.1:3687) → FTPS (encrypted, via 127.0.0.1:3688)".
- Plain FTP on either leg shows a warning before the transfer, as for any plain FTP use.
- Resume uses offsets on both sides where both support it.

## 7. Tests (required before any of this is called working)

Automated, in-process, on CI (Windows and Linux), with no internet:
- SFTP server from `pkg/sftp` + `x/crypto/ssh`; FTP/FTPS from a small GPLv3-compatible test server (candidate: fclairamb/ftpserverlib, MIT – to be checked); WebDAV from `golang.org/x/net/webdav`.
- A fake SOCKS5 proxy that records every request: asserts host names arrive unresolved (DNS leak test) and that killing the proxy mid-transfer stops the transfer with no direct packets (a test listener on the server side counts any connection that did not come through the proxy).
- PASV pointing elsewhere → refused. IPv6-only server under IPv4-only profile → refused.
- Interrupt at every stage → `.cluckpart` left, original untouched, resume works.
- Retry counts reported, not hidden.

On real servers (owner, with checklist `docs/M5_TEST.md`, written when M5 starts): the two Kimsufi boxes, one FXP pair if available, CLUCKIFY with two ports.

## 8. Milestones (replaces the old single M5 bullet list)

| Step | Content | Depends on |
|---|---|---|
| M1b | Local operation engine (unchanged plan) | – |
| M3a | `internal/transfer` with local provider only: queue, journal, pause/resume after restart, retry, limits, ETA, history | M1b |
| M3b | Queue window, drag and drop between panes, right-click transfer actions | M3a |
| M5a | Network module (off by default), `netpolicy` with Proxy Lock, secrets, server manager, **SFTP** | M3a |
| M5b | **FTP / FTPS** (explicit + implicit), passive-only rules, plaintext warning | M5a |
| M5c | **WebDAV over HTTPS** | M5a |
| M5d | **Relayed remote-to-remote and cross-protocol** transfers | M5b, M5c |
| M5e | **Native FXP**, capability detection, secure FXP, disclosure dialog | M5b |
| M5f | Server-side transfers via your own server (SSH command, existing idea); optional rclone | M5a |

Each step ships only after its checklist is run on Windows and recorded.
