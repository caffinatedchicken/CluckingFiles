# Roadmap

Each milestone is released only after it is **verified on real Windows** (a checklist in `docs/`, run by a person, results recorded in DEVELOPMENT_STATUS.md). Reliability before feature count.

## M0 – Planning ✅ (this)
Vision, architecture, security rules, research, milestones.

## M1 – Local MVP: two panes that never lose a file
- Window with two panes, drive list, path bar, status line; dark and light theme.
- Virtual list view: name, size, date, attributes; sorting; folders first.
- Keyboard: Tab switches pane, Enter opens, Backspace goes up, Insert/Space selects, F5 copy, F6 move/rename, F7 new folder, F8 delete (Recycle Bin), Shift+F8 permanent delete – plus Windows keys: Ctrl+C/X/V (clipboard, also to and from Explorer), Delete, F2 rename, Alt+Enter properties.
- Right-click menu: copy, cut, paste, delete, rename, properties.
- Enter on a program runs it after a confirmation with *Don't ask again*.
- Operation engine: plan → confirm → execute, conflict handling, progress, cancel, journal.
- Long paths, link safety, copy-verify-delete for cross-volume moves.
- Folder refresh on change (`ReadDirectoryChangesW`) for visible folders.
- **Windows verification:** a checklist covering long paths, junction loops, locked files, cancel at every stage, power-off simulation (kill the process mid-move), Recycle Bin, Unicode names, 100 000-file folder.

## M2 – Daily use
- Tabs per pane, folder history, bookmarks (local).
- Quick filter in a pane; search (name, size, date, content) with results as a list.
- Checksums (SHA-256, SHA-1, MD5 for compatibility) and **verify against `.sha256`/`.sha1`/`.md5` files**.
- File properties, configurable key bindings.

## M3 – Power tools
- Transfer queue with pause/resume (restartable copies).
- Batch rename with live preview and undo.
- Folder compare (size, date, optional hash).
- Quick view: text, images.

## M4 – Archives (still no network)
- ZIP read/write (Go standard library), 7z read (BSD-3 library, see research). Archives browsed like folders.
- Zip-slip protection; size and ratio limits against archive bombs.

## M5 – Remote (off by default)
- SFTP first (BSD-licensed Go libraries), then FTPS and WebDAV. Plain FTP only with a visible warning.
- Server bookmarks; credentials via Windows Credential Manager.
- Optional proxy (SOCKS5 with remote DNS; CLUCKIFY preset), no silent direct fallback.
- BAWK manifest describing exactly which network access is used.
- **Any-to-any transfers (idea, owner 2026-12-18):** every pane can be a provider (local, FTP/SFTP, cloud); F5 between two panes copies between them. True FXP (server to server, no data through the PC) only FTP↔FTP; same-provider server-side copy where the provider offers it; everything else streams through the PC (download and upload at once) – shown in the plan. Cloud providers via an **optional, user-installed `rclone.exe`** (MIT) so the base exe stays small; FTP/SFTP built in. Proton Drive via rclone is beta and has no official API – to be checked against Proton's official Drive CLI when M5 starts.
- **Server-side transfers via your own server (idea, owner 2026-12-18):** when one side is a server you have SSH access to, CluckingFiles sends the *command* (lftp `mirror --use-pget-n`, aria2c, rclone) to that server, which pulls from the other side segmented; the PC only orchestrates and shows progress. First use case: audiobook on an FTP server → Audiobookshelf library folder on the owner's Kimsufi server (Audiobookshelf picks it up by watching its library folder). Passwords never on a command line (prompt/netrc/agent).

## M6 – Later
Directory synchronisation, duplicate finder, skins, CLUCKLINK compatibility.

## Not planned
Cloud-drive integrations with vendor accounts, telemetry, auto-update that runs without asking, shell-extension DLLs injected into Explorer.
