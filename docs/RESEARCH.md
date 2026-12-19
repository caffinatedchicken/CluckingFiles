# Research (milestone 0, 2026-12-18)

Purpose: learn from existing work and pick dependencies before writing code. No code is copied from other projects; they are references for behaviour and edge cases.

## Existing open-source dual-pane file managers

| Project | Language | Licence | Relevance |
|---|---|---|---|
| Open Salamander (github.com/OpenSalamander/salamander) | C++, Windows-only | GPLv2-or-later (compatible with GPLv3) | Closest reference: a fast, mature Windows two-panel manager, open-sourced in 2023. Good source for how Windows edge cases are handled. |
| Double Commander | Object Pascal (Lazarus) | GPL-2.0-or-later | Mature, cross-platform, Total Commander-inspired; feature reference (multi-rename, sync, compare). |
| file-commander (VioletGiraffe) | C++/Qt | see repo | Cross-platform TC-like with plugins. |
| Saladin (mimecorg) | C++ | see repo | Small Windows dual-pane manager with shell integration. |
| Files (files-community) | C#/WinUI | MIT | Modern UI; not orthodox, but shows what users expect today. |

Licence of each must be re-checked before anything more than "reading for ideas" happens.

## Windows APIs (milestones 1–3)

- **`CopyFileExW` + `LPPROGRESS_ROUTINE`**: progress callback. Returning `PROGRESS_CANCEL` deletes the partial target; `PROGRESS_STOP` keeps it and the copy can be restarted later when `COPY_FILE_RESTARTABLE` was used (same source and target names). Source: Microsoft Learn, CopyFileEx / LPPROGRESS_ROUTINE.
- **`CopyFile2`**: newer API with an explicit pause action that writes a restart header (not combinable with `COPY_FILE_RESTARTABLE`). Candidate for the M3 pause/resume queue.
- **`MoveFileWithProgressW`**: across volumes, a cancel leaves the source intact.
- **`IFileOperation`**: Recycle Bin delete with undo (COM; the only part of M1 that needs COM).
- **`ReadDirectoryChangesW`**: change notification for visible folders.
- **`GetFileInformationByHandleEx`** (file ID + volume serial): loop guard for link detection.

## Go libraries (later milestones)

| Library | Use | Licence | Notes |
|---|---|---|---|
| Go standard library `archive/zip` | ZIP read/write (M4) | BSD-3 | first choice |
| github.com/bodgit/sevenzip | 7z read (M4) | BSD-3-Clause | pure Go, read-only; handles encrypted and split archives, validates CRC |
| github.com/pkg/sftp + golang.org/x/crypto/ssh | SFTP (M5) | BSD-2-Clause / BSD-3 | widely used |
| github.com/jlaffaye/ftp | FTP, FTPS explicit (`DialWithExplicitTLS`) and implicit (`DialWithTLS`) (M5b) | ISC | most used Go FTP client, CI with CodeQL; FXP needs raw control commands – to be checked whether its API exposes them or a thin own control layer is needed |
| github.com/studio-b12/gowebdav | WebDAV client (M5c) | BSD-3-Clause | pure Go, actively released (v0.13 in 2026), basic and digest auth; custom `http.Transport` needed for `netpolicy` dialing |
| golang.org/x/net/proxy | SOCKS5 dialer (M5a) | BSD-3 | sends host names to the proxy (remote DNS) |
| golang.org/x/net/webdav, pkg/sftp server, a small FTP test server (candidate fclairamb/ftpserverlib, MIT – to be checked) | in-process test servers | BSD / MIT | tests only, not shipped |
| Credential Manager / DPAPI | secrets (M5a) | – | Windows APIs via `syscall`, no library |

pkg/sftp: latest stable v1.13.10 (Oct 2025), a v2 alpha exists – stay on v1 until v2 is stable.

**FXP:** no maintained Go library does FXP. It is plain FTP control commands (`PASV` on one server, `PORT` on the other, `RETR`/`STOR`). Secure FXP uses the non-standard `SSCN` or `CPSV` extensions, supported by only some servers; both can be open to man-in-the-middle attacks because the servers usually do not verify each other's certificates. Many servers disable FXP by default because it enables FTP bounce attacks.

All are permissive licences, compatible with GPLv3.

## Decisions taken from this research
- Build on Windows' own copy primitives instead of a hand-written copy loop (AD-3): they already implement restartable copies, alternate streams and progress.
- Archives and remote access come from small pure-Go libraries, not from bundling 7-Zip DLLs or other native binaries.
