# Architecture

Status: **design** (milestone 0). Decisions marked AD-n; changes to them are recorded here, not silently.

## AD-1 Language and GUI

- **Go** (same toolchain as CLUCKIFY), **standard library + `golang.org/x/sys/windows`** only for milestones 1–3.
- **Native Win32 GUI**, no framework, no WebView. The Win32 layer is taken from CLUCKIFY (same author, both GPLv3) and adapted. One `CluckingFiles.exe`, no installer required.
- File lists use a **virtual list view** (`LVS_OWNERDATA`): only visible rows are drawn, so a folder with 100 000 entries costs the same to show as one with 100. This is a milestone-1 requirement, not a later optimisation.
- Dark and light theme from the start (CLUCKIFY already has the colour plumbing).

## Components

```
cmd/cluckingfiles      main, window, message loop
internal/ui            panes, tabs, list view, dialogs, key bindings
internal/vfs           file system providers behind one interface
  local                Windows file system (milestone 1)
  archive              ZIP/7z as read-only folders (milestone 4)
  remote               SFTP/FTPS/WebDAV (milestone 5, off by default)
internal/ops           the operation engine: plan → confirm → execute → verify
internal/journal       record of running operations, for recovery after a crash
internal/hash          checksums, .sha256 verification
internal/config        settings, key bindings, themes (JSON in %APPDATA%)
```

The UI never touches the file system directly. It asks a `vfs` provider for listings and hands operations to `ops`.

## AD-2 The operation engine: plan first, then act

Every copy, move, delete and rename is done in three steps:

1. **Plan.** Walk the source (without following links, see AD-4), list every item, total size, and every **conflict** (target exists, read-only, locked, name not allowed, path too long for the target). Nothing is changed in this step.
2. **Confirm.** Show the plan: counts, size, conflicts with a decision for each (overwrite / skip / rename / ask), and anything unusual (links, system files, more items than expected). Large or destructive plans need an explicit confirmation.
3. **Execute** in a queue, one operation at a time by default, with progress, pause and cancel. Each step is written to the journal before it is done.

Conflicts found during execution that were not in the plan (a file appeared, a file is locked) **stop and ask**; they are never resolved silently.

## AD-3 Copy, move, delete – Windows primitives

- **Copy:** `CopyFileExW` with a progress routine. Its return values give cancel (partial target deleted) and stop (partial target kept, restartable with `COPY_FILE_RESTARTABLE`). `CopyFile2` (pause with restart header) is evaluated for milestone 3. See docs/RESEARCH.md.
- **Move on the same volume:** rename (`MoveFileExW`), atomic.
- **Move across volumes:** copy → verify (size, optionally SHA-256) → delete source. The source is deleted **only** after the copy of that file is verified. A crash in between leaves both copies, never neither.
- **Delete:** to the **Recycle Bin** by default (`IFileOperation` with undo). Permanent delete is a separate command with its own confirmation.
- Attributes, timestamps and alternate data streams are preserved where Windows' own copy preserves them; security descriptors are not copied (same as Explorer) – documented, not hidden.

## AD-4 Links and recursion

- Recursive operations **never follow** junctions, symbolic links or other reparse points. A link is treated as a single item: copying a link copies the link (or asks), deleting a link deletes the link, never what it points to.
- The plan shows every link it found.
- A depth limit and a visited-set (volume serial + file ID) guard against loops even if a link is missed.

## AD-5 Paths

- Internally all paths are long paths (`\\?\` prefix, UNC as `\\?\UNC\`), so 260 characters is never a limit for the engine. The UI shows normal paths.
- Names Windows cannot handle normally (trailing dot or space, reserved names like `CON`, `NUL`) are shown and handled, and flagged in the plan.

## AD-6 Network is a module that is off

Milestones 1–4 contain **no network code** at all. From milestone 5, remote providers exist but are disabled until the user turns them on. When on: optional proxy (SOCKS5, e.g. CLUCKIFY), **no silent direct fallback** if the proxy is down, credentials only via Windows Credential Manager/DPAPI, never in plain text.

## AD-8 Clipboard, context menu, running programs

- **Clipboard** uses the standard Windows file formats (`CF_HDROP` + preferred drop effect), so copy/cut/paste works both ways with Explorer. Paste is an ordinary operation: it is planned and confirmed like F5/F6.
- **Right-click menu** is CluckingFiles' own (copy, cut, paste, delete, rename, properties). The Windows shell menu (`IContextMenu`) loads other programs' shell extensions into our process, which costs stability and memory; it may come later as an opt-in submenu, never as the default.
- **Enter on a program** runs it via `ShellExecuteExW` after a question *Run this program?* with *Don't ask again* (a setting that can be turned back on). Windows' own protection (SmartScreen, Mark-of-the-Web) still applies, because the file is started the normal Windows way.

## AD-9 Providers and one transfer engine
Every pane shows a *provider* (local, SFTP, FTP/FTPS, WebDAV). All copying – local or remote – goes through `internal/transfer`, which knows nothing about the GUI so CluckLoader can reuse it. Details: docs/TRANSFER_PLAN.md.

## AD-10 Network policy in one place
All remote sockets are opened by `internal/netpolicy` (direct, SOCKS5 with remote DNS, HTTP CONNECT; Proxy Lock fail-closed). A test fails the build if a remote package dials around it. Transfers are labelled **Direct** (server-to-server) or **Relayed via this PC**; switching method, or any downgrade from encrypted to plain, requires the user's choice. Native FXP is disclosed as data outside the local proxy.

## AD-11 CLUCKIFY integration is read-only
CluckingFiles may ask the CLUCKIFY service for its status over the local named pipe (`\\.\pipe\cluckify-svc`, read-only `status` operation, server process checked against the service's PID). It never sends a request that changes CLUCKIFY; binding apps stays in CLUCKIFY where the user approves it. Proxy shortcuts only use loopback addresses and never overwrite a file. Everything is optional and can be turned off.

## AD-7 Resource use

- No background indexing. Folder watching (`ReadDirectoryChangesW`) only for the folders shown.
- Hashing and copying run in worker goroutines; the UI thread only draws.
- Target: under 50 MB RAM with two panes of ordinary folders (to be measured, not promised).

## BAWK fit (later)

- A BAWK manifest would declare: *no network* (milestones 1–4). CLUCKIFY can then block CluckingFiles completely (stage C) as an outside check of that promise.
- `.sha256` verification is built in because every BAWK release ships checksums.
