# EggVault link – how BAWK apps ask a vault for logins

Status: **proposal, no code.** Owner idea (2026-12-22): CluckingFiles gets
SSH/FTP logins from **EggVault**, the password-protected vault inside MANTRA,
when it is unlocked – otherwise it asks the user. MANTRA is built by Codex;
this note describes both halves so each side can be built separately. It is
written so it also works if EggVault later becomes its own BAWK app.

## Principles

1. **Optional both ways.** CluckingFiles works without EggVault (asks the
   user, or Windows Credential Manager); MANTRA works without CluckingFiles.
   No waiting: if the vault is not running or is locked, the answer comes at
   once and the app falls back.
2. **The vault decides, the vault asks.** Approval dialogs are shown by the
   vault, never by the app that wants the secret.
3. **No secret on disk outside the vault.** CluckingFiles' settings store only
   a reference (`"login": {"vault": "eggvault", "entry": "kimsufi-1"}`). Never
   in logs, crash text, status lines or the clipboard.
4. **Least exposure.** Prefer signing over handing out (SSH agent, below).
5. **Honest limits.** A program running as the same Windows user can try to
   pose as CluckingFiles. Per-program approval and "ask every time" reduce
   this; they cannot remove it. The docs must say so.

## Transport

- Named pipe `\\.\pipe\eggvault-<user SID>`, created by the vault.
- DACL: the current user and SYSTEM only; `PIPE_REJECT_REMOTE_CLIENTS`.
- One JSON object per line, request ≤ 4 KiB, response ≤ 64 KiB, 5 s timeout.
- **Client checks the server:** `GetNamedPipeServerProcessId` → same user,
  image is the vault program the user chose once (path remembered).
- **Server checks the client:** `GetNamedPipeClientProcessId` → full image
  path; approvals are stored per path. A new path, or a path whose program
  changed (size/time/hash – implementer's choice, said in the UI), is asked
  about again.

## Requests (v1)

| Request | Answer | Notes |
|---|---|---|
| `{"v":1,"op":"hello"}` | `{"v":1,"app":"EggVault","version":"…","state":"unlocked"\|"locked","caps":["list","get","ssh-agent"]}` | No approval needed, no secrets |
| `{"v":1,"op":"list","kinds":["ssh","sftp","ftp","ftps","webdav"]}` | entries **without secrets**: `id, name, kind, host, port, user` | Only after the user approved this program once; locked → `{"error":"locked"}` |
| `{"v":1,"op":"get","id":"kimsufi-1","purpose":"sftp"}` | `{"id":…, "user":…, "secret":…}` | Vault shows: *"CluckingFiles wants the login for Kimsufi 1 – Allow once / Always / Deny"*. Deny → `{"error":"denied"}` |

Errors are words, never stack traces: `locked`, `denied`, `unknown-entry`,
`unsupported-version`, `busy`. Unknown fields are ignored; an unknown `v`
is refused. The vault never runs anything a request asks for – there is no
such request.

## SSH: be an agent, not a password dispenser (recommended first step)

Windows' own `ssh.exe` can ask an SSH agent to sign the login, so the
private key never leaves the vault. If EggVault offers an agent pipe and
CluckingFiles starts ssh.exe with `-o IdentityAgent=<that pipe>`, today's
Shift+F9 buttons work with EggVault keys without CluckingFiles ever seeing a
key. *Assumption to verify on Windows:* Win32-OpenSSH accepts a named pipe
path as `IdentityAgent`. The vault must not take over Windows' own
`\\.\pipe\openssh-ssh-agent`.

## In CluckingFiles

- Server profile → "Login: ask me / Windows Credential Manager / EggVault".
- Connecting: `hello` → if unlocked, `get`; if locked, not running or
  denied → say so in the status line and ask the user (never a silent
  failure, never a retry loop).
- Secrets live in memory for one connection and are overwritten afterwards
  (best effort in Go – said honestly).

## Tests (when built)

Vault not running · locked · unlocked + approved · denied · "always" then a
changed CluckingFiles exe (asks again) · wrong program on the pipe (client
refuses) · oversized/malformed answer (refused) · secret absent from logs and
settings files (grep) · SSH agent login with ssh.exe.

## Who builds what

| Part | Who |
|---|---|
| Pipe server, approvals, entries, agent | MANTRA / EggVault (Codex) |
| Client, profile references, fallbacks | CluckingFiles (Claude) – with M5 |
| This document | shared reference; changes are versioned |

## Egg backup – getting everything back after a crash (owner, 2026-12-22)

Goal: an app dies or is reinstalled → logins, server profiles and proxy
choices come back. Owner's rule: **"secure, even if shit happens – rather
that than easy to break or unencrypted."**

- **The app encrypts, nobody else can read.** An "egg" is one file holding
  an app's server profiles, proxy/route choices and secrets, encrypted with
  a passphrase only the user knows. CLUCKIFY (or any other keeper) only
  stores eggs it cannot open.
- **Standard crypto only:** key from the passphrase with **Argon2id**
  (`golang.org/x/crypto/argon2`, BSD-3 – needs a RESEARCH.md entry), data
  sealed with **AES-256-GCM** (Go standard library). Random salt and nonce
  per save. A small versioned header (`BAWKEGG1`, app, created, KDF
  parameters) – authenticated, so a changed header is detected. No custom
  cryptography.
- **Passphrase:** generated by default – a chicken-word phrase like the
  `cluckhead` idea (a–z, hyphens, enough words for ~80 bits), shown once with
  "write it down". The user may choose their own; a weak one gets an honest
  warning.
- **No back door.** Forgotten passphrase = the egg is lost, for everyone,
  CLUCKIFY included. Said plainly when the egg is created.
- **Where eggs live:** first and always: a file the app writes on request
  (the user can put a copy on e.g. their Filen drive). Optional: CLUCKIFY as
  keeper – but stored by the app's own request, readable only by the same
  Windows user, and CLUCKIFY never gets the passphrase.
- **Why not only Windows' own protection (DPAPI / Credential Manager):** it
  is tied to the Windows installation. It survives an app reinstall, **not**
  a Windows reinstall. The passphrase egg survives both. Day to day the app
  may still keep secrets with DPAPI; the egg is the backup.
- **Restore:** fresh install → "Restore from egg" → choose file (or "ask
  CLUCKIFY") → passphrase → shows *what* will be restored (names, hosts,
  count of secrets – no secrets) → user confirms. Never overwrites existing
  profiles silently.
- **Tests:** wrong passphrase · changed byte anywhere (refused) · changed
  header (refused) · old egg version still readable · egg from another app
  refused · nothing secret in logs · restore preview shows no secrets.

## The Nest – one folder for all BAWK eggs (owner, 2026-12-22)

- One folder (anywhere: cloud drive, USB stick) holding one egg per app:
  `CLUCKIFY.egg`, `CluckingFiles.egg`, … plus a plain `NEST.txt` saying what
  it is and how to restore (no secrets).
- One passphrase for the whole Nest is allowed (simplest after a disaster);
  each egg still has its own salt, so one egg's key opens nothing else.
- Restore order suggestion: CLUCKIFY first (network rules and endpoints),
  then the apps that use it.
- Each app restores only its own egg and never touches another app's.
- Optional app lock (PIN/passphrase on start or before using a login) for
  shared Windows accounts – off by default.
