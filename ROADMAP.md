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
- **M3a – transfer engine** (`internal/transfer`, GUI-free, reusable by CluckLoader), local provider only: persistent queue, pause/resume also after restart, parallel workers, retry with backoff (retries reported, never hidden), bandwidth limit, speed/ETA, `.cluckpart` temp names, verification, history. **Includes the crash journal and recovery dialog** (resume / clean up partial files / leave as is), moved here from M1b §2.5 by the owner on 2027-01-02: the journal that pause/resume needs is the same journal, so it is built once. See docs/TRANSFER_PLAN.md.
- **M3b** – queue window, drag and drop between panes, right-click transfer actions.
- Batch rename with live preview and undo.
- Folder compare (size, date, optional hash).
- Quick view: text, images.

## M4 – Archives (still no network)
- ZIP read/write (Go standard library), 7z read (BSD-3 library, see research). Archives browsed like folders.
- Zip-slip protection; size and ratio limits against archive bombs.

## M5 – Remote (off by default) – full plan in docs/TRANSFER_PLAN.md
- **M5a** – network module, `netpolicy` (direct / SOCKS5 with remote DNS / HTTP CONNECT, **Proxy Lock fail-closed**, per-profile route, e.g. A via one CLUCKIFY port and B via another), secrets via Credential Manager/DPAPI, server manager (folders, Quick Connect, host-key and certificate checks, export without passwords), **SFTP**.
- **M5b** – FTP and FTPS (explicit + implicit), passive only under a proxy, server-given data addresses not trusted, plain FTP only with a visible warning.
- **M5c** – WebDAV over HTTPS.
- **M5d** – relayed remote-to-remote and cross-protocol transfers (streamed through this PC, each leg's encryption and proxy shown).
- **M5e** – native FXP (FTP↔FTP), capability detection (`FEAT`, probe), secure FXP (`SSCN`/`CPSV` + `PROT P`), disclosure that FXP data flows between the servers outside the local proxy; no silent downgrade – relay or plaintext only after asking.
- **M5f** – server-side transfers via your own server (idea, owner 2026-12-18): CluckingFiles sends the *command* (lftp `mirror --use-pget-n`, aria2c, rclone) to a server you have SSH access to; first use case audiobook on FTP → Audiobookshelf library on the owner's Kimsufi server. Passwords never on a command line. Cloud providers via an **optional, user-installed `rclone.exe`** (MIT).
- BAWK manifest describing exactly which network access is used.

## M6 – Later
Directory synchronisation, duplicate finder, skins, CLUCKLINK compatibility.

## Not planned
Cloud-drive integrations with vendor accounts, telemetry, auto-update that runs without asking, shell-extension DLLs injected into Explorer.


## Ideas (not planned, no code)
- **MANTRA Mini Deck** (owner brief "Obsidian Cockpit & FeatherBar", 2026-12-23): an optional, collapsible area at the right of the toolbar – cover, artist/track, previous/play/next, album roulette, progress; "locate album in CluckingFiles", "play selected folder in MANTRA". Hidden when MANTRA is not there. Needs CLUCKLINK (authenticated, permission-scoped) and a MANTRA side (Codex).
- **BAWK Pulse**: MANTRA sends lightweight visualisation values over CLUCKLINK (no audio); CluckingFiles only renders them per skin – VU meters, spectrum, LED meters, pulsing accent – with intensity/refresh settings, a static mode, and no updates while hidden or minimised.
- From the same brief, for CluckingFiles itself later: rearrange/add/remove/resize toolbar buttons (Feather Forge), tab close buttons and lock indicators, compact/comfortable presets.
- **BAWK Nest ("Reden")** (owner, 2026-12-22): whole-setup disaster recovery. Every BAWK app can put its egg (settings, profiles, routes, secrets – passphrase-encrypted, see docs/NEST.md) in one shared folder, e.g. on a cloud drive. After a dead PC: install the apps → point at the Nest → passphrase once → each app shows what it will restore → confirm. No tweaking. Until then: copy `CluckingFiles.settings.json` by hand.
- **EggVault logins** (owner, 2026-12-22): SSH/FTP logins from EggVault (MANTRA's vault) when unlocked, otherwise ask. Proposal both halves: docs/EGGVAULT_LINK.md. MANTRA side is Codex's (after 2026-12-26). Plus **egg backup**: passphrase-encrypted backup of profiles and logins (Argon2id + AES-GCM), restorable after a crash or a new Windows; CLUCKIFY may keep eggs it cannot open.
- **CLUCKLINK Connection Manager** (owner brainstorm, 2026-12-22): see CLUCKIFY endpoints, route each server/protocol through one, "never connect directly". Findings and protocol proposal: docs/CLUCKLINK.md. Fits with M5; discovery pipe in CLUCKIFY after 0.3.0.
- **MANTRA plugin** (owner, 2026-12-22): play music from MANTRA inside CluckingFiles – e.g. a small now-playing strip or "play this folder in MANTRA". Needs a documented, local-only interface from MANTRA first; CluckingFiles will not touch MANTRA's code or files on its own.
- **apt upgrade without sudo** for servers where you log in as root.
