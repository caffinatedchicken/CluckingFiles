# Development status

## 0.1.0-beta.1 – first beta (2027-01-02)
- **Torture test T7 verified on the owner's PC (16:50):** 300 files × 2 MB moved from `C:` to a USB stick (`D:`), CluckingFiles killed by the script at about a third: **source 201 · target 0 · both 99 · LOST 0 · .cluckpart 1.** Sources were not deleted before their copies were verified; the unfinished file existed only as `.cluckpart`. With the Sandbox run of alpha.39 (T1–T6, T8, T9 green) **all nine torture tests pass: M1 ("never lose a file") verified on Windows.**
- **T7b:** after the restart CluckingFiles said nothing about the interrupted move – the journal and recovery dialog of M1b §2.5 were never built. **Owner decision:** move them to M3a (the pause/resume journal is the same journal), release the beta with this written as a known limitation (README, release notes).
- README status brought up to date (it still said "planning, nothing implemented").

## 0.1.0-alpha.39 – names ending with a dot or a space (2026-12-29)
- **Found by the M1 torture test, T2 (owner, Windows Sandbox, alpha.38):** copying the `names` folder copied 4 of 5 files; `trailing dot.` failed with *"CreateFile … The system cannot find the file specified"*. CluckingFiles reported it clearly and lost nothing, but M1b plan case #9 promised such names would work. Cause: the verbatim `\\?\` prefix was only added to paths of 240+ characters, and Windows' normal path parsing strips a trailing dot or space.
- New `internal/winpath.Verbatim`, used by both `ops.long` and `listing.longPath`: verbatim form also when any name ends with a dot or a space; only for absolute, clean paths. Unit test on every platform; Windows test copies "trailing dot." and "space at end " (CI windows-latest). First CI run on windows-latest: the new test's own checks passed (copy worked), but Go's `t.TempDir` cleanup (os.RemoveAll, no verbatim paths) could not delete the trailing-dot files and retried until the 10-minute timeout – the same bug, in Go's test helper. The test now removes them verbatim first. **Verified on Windows (owner, Windows Sandbox, 23:14): full torture run on alpha.39 – FAIL 0.** T1 ✅ (long path copy, delete, source untouched), **T2 ✅ all five hard names incl. "trailing dot." copied with the same content**, T2b ✅ RLO shown as `invoice⟦202e⟧txt.exe` in the list, T3 ✅ junction delete kept all target files, T4 ✅ loop skipped (16 s), T5 ✅ asked, locked file intact, all-or-nothing rename, T6 ✅ cancel left no partial file, T8 ✅ 100 000 files (~11 s incl. scrolling), T9 ✅ Recycle Bin. **Still open before 0.1.0-beta.1: T7 (process killed mid cross-drive move) on the owner's PC with a second drive.** The owner has no USB stick or second disk, so T7 can now create a temporary virtual disk (VHDX) itself when run as administrator – written and syntax-checked. First try in the Sandbox (00:15): the owner typed the example drive `E:\`, which does not exist – the script kept it and failed four times with a script error (not a CluckingFiles result). Fixed: a drive that does not exist is reported and the virtual disk is offered instead. Then (00:21): the virtual disk was created and attached, but Windows Sandbox's storage service never let PowerShell manage it (two tries; the script removed it again each time) – a Sandbox limitation. Such a case is now reported as SKIPPED, not FAIL. **T7 not run yet – needs the owner's own PC (as administrator, virtual disk) or a second drive.**

## M1 torture test script (2026-12-29)
- Owner has used alpha.38 daily since 2026-12-23 without problems. To verify the M1 promise properly, `tools/m1-torture-test.ps1` + docs/M1_TORTURE_TEST.md: builds long paths, hard names, junctions, a junction loop, a locked file, a 1 GB file, a 600 MB payload and a 100 000-file folder, and checks each result with SHA-256. Covers M1b plan cases 6–12, 16, 17. Script written and syntax-checked. **First run in Windows Sandbox (owner, 22:30):** T1 reported FAIL three times although CluckingFiles had copied the folder correctly – a bug in the script, not in CluckingFiles: the loop variable `$t` overwrote the target path `$T` (PowerShell variable names ignore case). Fixed; the first result file keeps the three false FAILs. **Full run on alpha.38 (owner, 22:55):** T1 ✅, T2 ❌ `trailing dot.` (real bug → alpha.39), T2b ❌ (test design: the conflict dialog lists only the top-level folder "names", so it could not show the spoofed file – the list view uses `listing.Visible`; test now checks the list) – **owner screenshot 23:16: the list shows `invoice⟦202e⟧txt.exe` and `trailing dot·` – spoofed name and trailing dot are visible: verified**, **T3 junction delete ✅ – all files behind the junction survived**, T4 ✅, T5 ✅ asked and kept the locked file; T5c "0 of 2 free files moved" is correct (same-drive folder move is one rename, all or nothing – test now accepts that and fails only on a split), T6 ✅, T7 skipped (Sandbox has one drive), T8 ✅ (~24 s incl. scrolling 100 000 files), T9 ✅.

## Owner evidence 2026-12-23 – CLUCKIFY lamp with a real binding
- alpha.38 locked by the owner to CLUCKIFY endpoint 127.0.0.1:3688 (profile bound to ProtonVPN, kill switch on, DoH via AdGuard DNS). The status lamp showed **"CLUCKIFY: aktiv · 1 bundet · 0 blokeret"** – lamp and service-pipe reading verified with a real binding. CLUCKAUDIT for the endpoint: loopback only, SOCKS5/HTTP, no interception, adapter binding and kill switch verified; kill-switch failure, DNS fail-closed, port and LAN restrictions simulated; forwarding assumed (honestly marked).

## 0.1.0-alpha.38 – fonts and text styles (2026-12-23)
- Owner wishes for his test week: font, bold/italic per kind, selection colour (shadow later with Feather Forge).
- Lists get their own font (settings list_font / list_font_pt, ChooseFontW with size limits) and bold/italic/bold-italic variants chosen per row in custom draw (folders bold unless no_bold_folders; hidden italic if italic_hidden). Own selection colour (ChooseColor) replaces the skin's, SelText re-checked by theme.Finish. Lists keep their font after DPI changes. **Not verified on Windows yet.**

## 0.1.0-alpha.37 – footer polish (2026-12-23)
- Owner screenshot of alpha.36 (Ghost Protocol): toolbar hover glow + tooltip "Flyt til anden rude (F6)", per-pane footers with each drive's free space – **footers, hover and Ghost Protocol verified on Windows.** Fixes from it: folder-only selection no longer shows "(0 B)"; Danish plural; status line no longer duplicates the footer counts.

## 0.1.0-alpha.36 – FeatherBar glow (2026-12-23)
- Owner brief "Obsidian Cockpit & FeatherBar". Done now: hover state on toolbar buttons (button subclass, TrackMouseEvent/WM_MOUSELEAVE), accent-tinted fill + accent underline when hot/pressed; Obsidian palette updated to the brief. Already in place from earlier releases: glyph toolbar, grouped spacing, tooltips with keys, thin accent underline on the active tab, muted inactive tabs. Roadmap: Mini Deck, BAWK Pulse, toolbar customisation, tab close/lock, density presets. **Not verified on Windows yet.**

## 0.1.0-alpha.35 – five bundled skins (2026-12-23)
- Owner saw alpha.34 working on Windows: toolbar with glyphs, dimmer selection in the inactive pane. **Toolbar verified.**
- Presets ghost, radioegg, crimson, cmd1998, porcelain from the brief's palette seeds; Muted chosen per skin; all pass TestPresetsReadable and TestSelectionReadable. Limitation: cmd1998's grey chrome needs a per-surface foreground (Window text ≠ Surface text) – planned. Playlists → audio glyph.

## 0.1.0-alpha.34 – toolbar (2026-12-23)
- Owner-drawn BUTTONs (BS_OWNERDRAW, no tab stop) with BAWK Glyphs tinted for the skin (Window background), pressed state, tooltips (tooltips_class32, TTF_IDISHWND|TTF_SUBCLASS). Commands: existing ones only. Toggle Vis → Værktøjslinje (settings hide_toolbar). Icons rebuilt with the list glyphs on skin/DPI change. **Not verified on Windows yet.**

## 0.1.0-alpha.33 – go to path, Ctrl+L (2026-12-23)
- Per-pane path EDIT over the label (like the filter box); Enter → os.Stat → folder: navigate; file: its folder with the file selected; error → plain message, field stays. Quotes trimmed, "C:" → "C:\\", %VAR% expanded by a small own function (not os.ExpandEnv, which would eat "$" in names like $Recycle.Bin). Esc restores the label. **Verified on Windows by the owner (2026-12-23): "Ctrl+L virker".**

## 0.1.0-alpha.32 – pane footers (2026-12-23)
- Per-pane STATIC footer under each list (muted skin colour): counts and total size, selected count/size (LVM_GETNEXTITEM, ".." skipped, folders counted separately), free space of that pane's drive. Updated with the status line and on selection changes in either pane. Free space moved from the status line to the footers. **Not verified on Windows yet.**

## 0.1.0-alpha.31 – BAWK Glyphs in the lists (2026-12-23)
- Owner supplied "BAWK Glyphs / Forged Edition v0.1" (24 glyphs, SVG + PNG 16–64, own artwork, free to use in BAWK projects; SVGs checked: no scripts, no external links). Kept in assets/glyphs-svg; nine PNG glyphs × 4 sizes embedded via internal/icons.
- `internal/icons`: glyph per entry (kind + extension groups), size per DPI, alpha-weighted average colour, `Readable` (move toward text colour until 3:1 against the surface), `Tint` (alpha kept). Tests: mapping, sizes, every glyph loads at every size and is visible on every preset and on white.
- GUI: shared image list (LVS_SHAREIMAGELISTS) of 32-bit icons (CreateDIBSection + CreateIconIndirect, straight alpha), rebuilt on skin change and DPI change; LVN_GETDISPINFO fills iImage. **Seen working on Windows by the owner (2026-12-23, Obsidian, 100 % scaling):** gold folders, open folder for "..", audio glyphs on FLAC, plain file glyph on Cover.jpg. Idea from that screenshot: an image glyph for covers (jpg/png) is missing from the set.

## 0.1.0-alpha.30 – full names on hover (2026-12-23)
- Owner tested alpha.29: in a wide window the long names now show in full ("pops out"); in a narrow one they are still cut, as expected. Added LVS_EX_LABELTIP so a cut name shows in full on hover. **Wider names verified on Windows; the tip not yet.**

## 0.1.0-alpha.29 – wider names (2026-12-23)
- Owner compared alpha.28 (Obsidian) with Total Commander side by side: Obsidian, readable headers, dark tabs with gold underline and skinned selection seen working. Names were cut while the attribute column stood half empty → `fitColumns`: name width = list client width − fixed columns (100/120/42 at 96 dpi), re-fitted after every listing (scroll bar may appear). **Not verified on Windows yet.**

## 0.1.0-alpha.28 – Obsidian and skin fixes (2026-12-23)
- Owner design brief "Obsidian & the Feather Forge" (docs not yet split out); step 1: semantic selection colours in `internal/theme` (Selection/SelText via Finish, contrast-tested incl. a sweep), Obsidian preset with the brief's palette.
- GUI: SetWindowSubclass on lists (header NM_CUSTOMDRAW text colour) and tab controls (own WM_PAINT while skinned, accent underline for the active pane); list custom draw sets selected-row colours (CDIS_SELECTED cleared, clrText/clrTextBk). Repaint on pane switch. **Not verified on Windows yet.**

## 0.1.0-alpha.27 – quick drive switch (2026-12-22)
- Owner wish: changing drive meant going all the way up. Path label is now clickable (SS_NOTIFY → STN_CLICKED) and opens the drive menu; per-pane `driveLast` map (settings.Pane.DriveLast, key = settings.DriveKey) recorded in afterNav, shown in the menu, used when switching; current drive checked, choosing it again = root; missing folder → root. Test for DriveKey and persistence. **Verified on Windows by the owner (2026-12-23): "precis som det skal".**

## 0.1.0-alpha.26 – compare fixes (2026-12-22)
- Owner tested alpha.25 on Windows: album on D: vs a copy in C:\Tools – "9 same, 2 only right" selected the two missing tracks, F5 copied them, compare again → "11 same, looks the same". **Compare verified on Windows.**
- Found by the owner's screenshots: parent folders with only a shared sub-folder were reported as "look the same" (0 files compared) – now an honest message; the key hint is removed from the box title.

## 0.1.0-alpha.25 – folders in bold (2026-12-22)
- NM_CUSTOMDRAW on the file lists: rows that open as a folder get a bold font (CDRF_NEWFONT). **Not verified on Windows yet.**

## 0.1.0-alpha.24 – compare folders (2026-12-22)
- `listing.Compare`: by lower-case name; Same / OnlyLeft / OnlyRight / LeftNewer / RightNewer / Differs / KindDiffers; ±2 s tolerance; folders by presence only; selection lists for each side. Tests.
- GUI: Shift+F2 and Værktøjer → Sammenlign mapper (was "kommer"); selects in both panes, summary box, note when a filter/hidden setting limits what was compared. Read-only.
- **Not verified on Windows yet** – docs/COMPARE_TEST.md.

## 0.1.0-alpha.23 – skinned menu bar (2026-12-22)
- Owner saw alpha.22 dark skin working (lists, labels, F-key bar, status, accent path); asked for the white menu bar to follow. Top-level items now MF_OWNERDRAW with WM_MEASUREITEM/WM_DRAWITEM, bar background via SetMenuInfo(MIM_BACKGROUND), WM_MENUCHAR for Alt+letter. Rebuilt when a skin is switched on/off. **Not verified on Windows yet.** The tab row is still light (next).

## CLUCKLINK Stage A (2026-12-22)
- Owner brief received. Both repositories inspected; findings and a read-only CLUCKLINK v1 pipe proposal in docs/CLUCKLINK.md. No code. Key finding: Windows ssh.exe cannot use a proxy, so binding it in CLUCKIFY blocks it.

## 0.1.0-alpha.22 – skins, language, network overview (2026-12-22)
- `internal/theme`: presets, `FromBase` (shades of one colour with contrast repair), WCAG luminance/contrast, COLORREF – tests incl. a 4096-colour sweep.
- GUI: Udseende/Sprog submenus in Konfiguration; WM_CTLCOLOR* painting, ListView colours, DarkMode_Explorer/ItemsView theme names for dark skins, DWM caption colour (Win11), ChooseColor for "Egen farve…". Settings: theme, theme_base, lang.
- docs/NETWORK.md for CLUCKIFY rules; MANTRA plugin idea in ROADMAP (no MANTRA code touched).
- **Not verified on Windows yet** – docs/SKINS_TEST.md.

## 0.1.0-alpha.21 – SSH server bookmarks (2026-12-22)
- Owner wish: a PuTTY/KiTTY-like way to work on the two Kimsufi servers (apt update/upgrade, Ampache, Docker). A built-in terminal pane is M5 work (network code, terminal emulation); now: bookmarks that start Windows' own `ssh.exe` in Windows Terminal (`wt new-tab`) or a console.
- `internal/servers`: strict `user@host[:port]` / IPv6 parsing (rejects option injection like `-oProxyCommand=…`, spaces, shell characters, bad ports), ssh argument building (`-p`, `-t` when a command is given), Windows command-line quoting, the apt command with a pause that contains no `;` (Windows Terminal separator) and no double quotes – tests.
- GUI: Shift+F9 / Network menu: per server *Åbn SSH* and *apt update + upgrade*, *Tilføj server…* (name, then address), *Fjern*; saved in settings (no passwords, ever). Missing ssh.exe → explanation, no install.
- **Verified on Windows by the owner (2026-12-22):** added the Ampache server (LAMP stack), logged in via the SSH tab, ran apt update – works. apt-upgrade button pause, the second server and remove still to report.

## 0.1.0-alpha.20 – CLUCKIFY integration (2026-12-22)
- Owner's choice: status lamp, start via proxy, network via CLUCKIFY (the last belongs to M5 – noted in docs/TRANSFER_PLAN.md already: per-profile CLUCKIFY routes).
- `internal/bawk`: app classification (Chromium, Electron, Discord via Squirrel `Update.exe`, Firefox, unknown), loopback-only endpoint parsing, shortcut building, parsing of CLUCKIFY's status answer (pipe protocol v1 fields) with summary and per-exe binding lookup – tests incl. Windows paths on any OS.
- GUI: lamp via SCM (`CluckifyService`) + pipe `status` request with server-PID check and 20 s hard deadline, on a worker goroutine, polled every 60 s through a 1 s UI timer; hidden when not installed; View toggle saved. Proxy shortcut via COM IShellLinkW/IPersistFile on the Desktop (SHGetKnownFolderPath), free name, honest result text comparing with CLUCKIFY's binding (AD-11).
- **Not verified on Windows yet.** Checklist docs/CLUCKIFY_TEST.md.
- **Independent evidence (owner, 19:01, CLUCKAUDIT self-test of CLUCKIFY 0.3.0-rc.2):** owner locked `CluckingFiles(20).exe` to 127.0.0.1:3688 (strict proxy lock, "5 filtre, verificeret"); "WFP-proxyhåndhævelse: ingen forbindelser observeret" for CluckingFiles during the test – CLUCKIFY saw **no network connections at all** from CluckingFiles (the status lamp uses a local named pipe, not the network). Port 3688 is ready for M5 remote access.

## 0.1.0-alpha.19 – Classic Commander UI, stage 1 (2026-12-22)
- Owner's brief "Classic Commander UI" (menu bar, toolbar, dual-pane workspace, F-key bar, design principles), implemented incrementally. **Stage 1:** native menu bar (9 menus, every item routed through `runCommand`, unfinished items greyed with "(coming)"), clickable F-key bar (F3–F10), F3 view (shell open, programs refused), F4 Notepad, F9 terminal (wt.exe or cmd.exe, working dir = pane), F10 exit via WM_CLOSE (save + safe cancel), Ctrl+A / Num− / Num*, Alt+Enter properties (ShellExecuteEx "properties"), Alt+F1/F2 drive menu, Ctrl+\\ root, column-click and menu sorting (`listing.SortBy`: name/type/size/date, folders first, natural tie-break, reverse; tested), hide-hidden toggle, free space via GetDiskFreeSpaceExW, About; sort and hidden saved in settings. All WM_SYSKEYDOWN now pass through handleKey; unhandled Alt keys go on to Windows (menu mnemonics, Alt+F4). Key-hint label replaced by the F-key bar; status line full width (fixes the empty status line in a narrow window).
- In the search-results view the file-changing commands from menus are blocked too.
- **Stage 2 (not started):** customizable toolbar with own icons, locked/renamed tabs, editable path field, command line, multi-rename, compare/sync, configuration dialogs, user key bindings.
- **Tested:** listing.SortBy; all earlier tests; Windows CI below. GUI: docs/UI_STAGE1_TEST.md.
- **Seen on Windows (owner, 18:45):** menu bar with all 9 Danish menus, F-key bar F3–F10 under both panes, tabs, status line "29 mapper, 76 filer, 980 MB · 11 GB ledig af 310 GB" (checklist 1, 12, 15). Remaining lines not reported yet.

## 0.1.0-alpha.18 – search words are AND (2026-12-22)
- **Owner test of alpha.17 (17:52):** `*.epub, wicca` in D:\epubz → 8 results, label and status correct; but the comma became part of `*.epub,` and words were OR, so only `wicca` matched – right result by luck. **Change:** name terms are AND, `;` inside a term is OR, trailing commas ignored (tests: `*.epub, wicca`, `*.epub;*.txt wicca`, `*.epub;*.txt`). Search view, Enter/Backspace verified by the screenshot.
- **Verified on Windows (owner, 18:35):** `*.epub;*.pdf wicca` in D:\\epubz → the same 8 wicca books, label `🔍 "*.epub;*.pdf wicca" i D:\\epubz (8)`. Noted: in a narrow window the status line was empty while the key hint still showed – to look at (layout when the window is narrow).

## 0.1.0-alpha.17 – M2: search (2026-12-22)
- `ops.ParseQuery` (names as filter alternatives, `>`/`<` sizes with units, `efter:/før:/after:/before:` dates in 2026-12-22, 22-12-2026, 22.12.2026, `tekst:/text:` with quotes; errors for anything unclear), `ops.Search` (WalkDir, links/junctions never followed and not listed, unreadable counted, folders match by name only when no size/text criteria, content streamed in 1 MiB chunks with overlap, case-insensitive UTF-8/ASCII – UTF-16 text files are **not** searched yet, max 5000 results, cancel).
- GUI: Alt+F7 (WM_SYSKEYDOWN passed through), one-line query box with examples in the status line, background job with live count, results view in the pane (🔍 label), Enter → folder with the item selected, Backspace → back, F2/F5/F6/F7/F8/Del/Ctrl+C/X/V blocked in the results view with an explanation (names there are relative paths), Ctrl+F and Ctrl+H allowed.
- **Tested:** parser, name/size/date/text (incl. æøå across a chunk border), links never followed, cancel – Linux `-race`; Windows CI below. **Not verified on Windows yet.**

## 0.1.0-alpha.16 – M2: quick filter (2026-12-22)
- `listing.Match` (case-insensitive contains; `*`/`?` wildcards on the whole name via `path.Match`; `;` for alternatives; bad patterns never match) with tests incl. æøå. Pane keeps `all` and the filtered `entries`; `..` always stays; navigating to another folder clears the filter; refresh keeps it.
- GUI: Ctrl+F shows an EDIT over the folder label, EN_CHANGE filters live, Enter/↓ to the list, Esc clears (in the field or in the list); status line shows "Filter: n of m".
- **Not verified on Windows yet.**

## 0.1.0-alpha.15 – M2: tabs, history, bookmarks (2026-12-22)
- `internal/settings`: tabs per pane (path + selected item + active tab), bookmarks (case-insensitive no duplicates), per-tab history (50 steps, browser-style forward clearing). File next to the exe when writable, else `%APPDATA%\CluckingFiles`; saved via temp file + replace; damaged file kept as `.broken-<time>` and reported. Tests: round trip with æøå, broken file not trusted and not touched by Load, active index clamp, history.
- GUI: SysTabControl32 above each pane (`TCS_FOCUSNEVER`, click switches), Ctrl+T / Ctrl+W / Ctrl+Tab / Ctrl+Shift+Tab, Alt+←/→ (WM_SYSKEYDOWN passed through for the arrows), Ctrl+D bookmark menu (numbered, add, remove submenu), missing folders open the nearest existing parent with a message; state saved on bookmark change, tab open/close and window close.
- **Tested:** settings package on Linux; Windows CI below. GUI: checklist docs/M2_TABS_TEST.md.
- **Partly verified on Windows (owner, 17:26):** ten tabs in the left pane with folder names (`C:`, `lodhf`, `Cftest`, `wer124` …), right pane on D:, Ctrl+D → add gave "Bogmærke tilføjet: C:\\" (checklist 1, 2, 6). 17:27: closed and restarted – tabs came back (9). Not yet reported: history keys (5), remove bookmark (8), missing folder (10).

## 0.1.0-alpha.14 – M2: checksums (2026-12-22)
- `ops.HashFile` (SHA-256/SHA-1/MD5 in one pass, links and folders refused, cancel, progress), `ops.ParseSumFile` (GNU `hash  name` / `hash *name`, BSD `ALGO (name) = hash`, hash-only; BOM, comments; unknown lines counted, never guessed; algorithm from hex length), `ops.VerifySumFile` (relative to the checksum file's folder; absolute or `..` names skipped and reported), `ops.WriteSumFile` (`O_EXCL`, never overwrites).
- GUI: Ctrl+H / context menu; one file → box with all three sums, automatic comparison with a sibling `.sha256/.sha1/.md5`, *Copy SHA-256* / *Save .sha256* / *Close*; checksum file → verify all; several files → list + save `checksums.sha256` (free name if taken). Background via a new generic job (status-line progress, Esc, safe close). `askChoiceW` for wider boxes; `clipText` (CF_UNICODETEXT).
- **Tested:** official test vectors (empty, "abc") for all three algorithms, all parse formats, verify OK/WRONG/missing/skipped, bare hash file, no overwrite, cancel – Linux `-race`; Windows CI below. Checklist docs/M2_HASH_TEST.md.
- **Verified on Windows (owner, 17:15):** Ctrl+H on the downloaded `CluckingFiles.exe` with `CluckingFiles.exe.sha256` beside it → SHA-256 `f3b51f6b…a56bfe0b`, "✅ Passer med CluckingFiles.exe.sha256" (checklist 1, 4, 8); box layout fits the 64-character hash. Owner pasted the copied hash (2).

## 0.1.0-alpha.13 – permanent delete (2026-12-20)
- `ops.DeletePermanent`: own walk, never enters links (removes the link itself with `os.Remove`), does not force read-only/in-use items (reported), cancel between items. Tests: link target survives (junction via `mklink /J` on Windows, symlink on Linux), cancel deletes nothing.
- GUI: Shift+F8 / Shift+Delete, `askChoiceSafe` with *Cancel* first and Enter/Esc/close = Cancel, background job with progress and Esc, result and errors afterwards.
- Checklist docs/M1B6_TEST.md. With this all planned M1b operations exist.
- **Verified on Windows (owner, 14:56–14:57):** box shows the warning with *Annullér* focused; Enter → "Intet blev slettet" (2); Shift+F8 + Esc → nothing deleted (3); click *Slet permanent* on a copy of `1 test.mp4` (1.9 GB) → gone and **not** in the Recycle Bin (4). Not yet: junction inside a folder (5), read-only (6), Esc during a big delete (7).

## 0.1.0-alpha.12 – clipboard diagnostics (2026-12-20)
- **Owner test of alpha.11 (12:23–12:42):** Ctrl+C status "1 element(er) på udklipsholderen"; Ctrl+V in Explorer does nothing; Ctrl+V in CluckingFiles: "Ingen filer på udklipsholderen". → our clipboard data is not there (or not readable) on the owner's machine.
- `clipWrite`/`clipRead` split out with real error values; new `TestClipboardRoundTrip` (writes CF_HDROP + Preferred DropEffect with a hidden owner window, reads back, æøå path, cut = move): **PASS on the Windows CI runner** – the format is correct. CI now also runs `./cmd/...` tests.
- Status line now shows the Windows error from OpenClipboard / EmptyClipboard / SetClipboardData / GetClipboardData. - **Owner test of alpha.12 (12:59):** Ctrl+C → Ctrl+V inside CluckingFiles ✅ (question box shown), CluckingFiles → Explorer ✅, Explorer → CluckingFiles ✅ (checklist 1, 2).
- **Unexplained:** the alpha.11 failure was not reproduced, and the write/read code is effectively the same in alpha.12 (only error reporting added). Not counted as fixed – possible external cause (another program holding or clearing the clipboard). The status-line diagnostics stay so a repeat shows the exact Windows error. - **13:02:** Explorer Ctrl+X → CluckingFiles Ctrl+V showed *Move*, file moved (3); CluckingFiles Ctrl+X → Explorer Ctrl+V moved it back (Explorer did the move). **Clipboard verified in all four directions.**

## 0.1.0-alpha.11 – clipboard (2026-12-20)
- Ctrl+C / Ctrl+X put the selection on the Windows clipboard as `CF_HDROP` (+ `Preferred DropEffect` copy/move), so Explorer can paste it. Ctrl+V reads `CF_HDROP` + effect from any program and runs it through `runTransfer` (same plan, question box, engine, cancel) – never through the shell. A cut is cleared after it is used. Files from several folders are refused for now; cut + paste into the same folder does nothing and says so. Context menu Paste enabled when the clipboard has files.
- `transfer` split into `transfer` (F5/F6) and `runTransfer(srcDir, names, dst, move)`; after a move every pane showing the source folder is refreshed.
- **Tested:** `go vet` for Windows; no unit tests possible for the clipboard (needs a desktop session). Checklist docs/M1B5_TEST.md. **Not verified on Windows yet.**

## 0.1.0-alpha.10 – M1b-4: move (2026-12-20)
- `ops.Move`: same drive = `MoveFileExW` without replace per top-level item (nothing copied); on `ERROR_NOT_SAME_DEVICE` (other drive, or a mount point inside a drive) → `moveAcross`: per file copy exactly as `Copy` (`.cluckpart`, `O_EXCL`, size check) then remove the source file; source folder removed only when empty; links stay at the source and are reported; cancel leaves the current file at the source. Conflicts as copy (skip / keep both), never overwrite.
- GUI: F6 / context menu "Move to other pane", same question box and progress as copy, both panes refreshed afterwards; Shift+F6 stays rename.
- **Tested:** 4 new move tests (same-drive rename, conflicts skip/keep both, cross-drive path incl. link staying and its target untouched, cancel keeps source) on Linux `-race`; Windows CI below. Checklist docs/M1B4_TEST.md; the cross-drive lines need a second drive or USB stick.
- **Verified on Windows (owner, 11:46), cross-drive to a Filen cloud drive (D:):** folder `test` (1 file, 609 MB) moved C:\Cftest → D:\Cftest; file arrived with its original date (2026-12-10 23:09), source folder removed, status "Flyttede 1 element(er)" (checklist 5). Side effect seen: junction `minjunction2` pointed at the moved folder and now shows `<LINK>` (dangling) – normal Windows behaviour; CluckingFiles does not search for links elsewhere that point into what is moved. 11:47: `1 test.mp4` (1.9 GB) F6 to D: (Filen), **Esc** halfway → "Annulleret. 0 fil(er) blev flyttet helt; alt andet ligger stadig i kilden"; file still on C: with size and date unchanged, nothing on D: (no half file, no `.cluckpart`) (checklist 6). **M1b-4 core behaviour verified – copy, move, rename, new folder and delete to the Recycle Bin all verified on Windows.**
- Known: read-only files cannot be removed from the source after copying (reported, both copies stay); attributes not copied.

## 0.1.0-alpha.9 – question box fits its buttons (2026-12-19)
- **Verified on Windows (owner, alpha.8, 23:25):** copying onto an existing name → *Skip existing* copied nothing (no file, no `.cluckpart`, no `(2)`); *Cancel* copied nothing. Labelled buttons understood without explanation.
- **Found:** the first button stuck out of the box (button widths larger than the fixed 500 px box). **Fix:** buttons are measured first and the box widens to fit; text wrap estimate follows the width. **Verified on Windows (owner, 2026-12-20 11:37):** the three Danish buttons fit inside the box.

## 0.1.0-alpha.8 – copy question with labelled buttons (2026-12-19)
- **Owner test of alpha.7 (23:19–23:20):** copying a file that already existed gave `Stream (2).mp4` next to `Stream.mp4`; the owner did not experience it as a question about the existing file and pressed "No" – which, in the Yes/No/Cancel box, meant "keep both". **Finding: a "No" button that creates a file is a design error.**
- **Change:** new `askChoice` box with labelled buttons; copy is one question: *Copy / Cancel*, or with conflicts *Skip existing / Keep both – copy as (2) / Cancel* (text states that nothing is overwritten). Enter = first button, Esc and the close box = Cancel.
- Not yet re-tested on Windows.

## 0.1.0-alpha.7 – fix: Esc did not cancel a copy (2026-12-19)
- **Owner test of alpha.6 (23:12):** F5 copy of a file worked. **Esc during a 1.9 GB copy did not stop it.** "No" in the conflict step left no visible result – to retest (probably the same cause: no keyboard focus on a list after the first question box, so the second F5 went nowhere).
- **Cause:** keys are handled only when the focused window is a pane list; after `MessageBox` the focus returns to the main window, so Esc was ignored.
- **Fix:** Esc cancels a running copy regardless of focus; `focusActive()` puts the focus back on the active list after new folder, rename, delete, copy and when a copy finishes.
- **Verified on Windows (owner, 23:17):** Esc during a 1.9 GB copy → "Cancelled. 0 file(s) were copied completely; no half files were left", and no trace in the destination (no half file, no `.cluckpart`). Still to retest: "No" = keep both → `name (2)`.

## 0.1.0-alpha.6 – M1b-3: copy (2026-12-19)
- `ops.PlanCopy` (totals, top-level conflicts, refuses copying a folder into itself – case-insensitive), `ops.Copy` (context cancel, atomic progress, never overwrites: conflict = skip or keep both as `name (2).ext`; each file written to `name.cluckpart` with `O_EXCL`, size checked, mod time kept, renamed into place without replace; unfinished part removed on cancel or error; a leftover `.cluckpart` from someone else is never overwritten; links skipped and reported; errors per item, the rest continues).
- GUI: F5 / context menu, confirmation, Yes/No/Cancel conflict choice, background copy with 200 ms status updates, Esc cancels, other operations blocked while copying, closing the window cancels and cleans up before closing.
- **Tested:** 6 new copy tests (basic + content + mod time, conflicts skip/keep-both (2)/(3), into itself, cancel before and during a 64 MB file leaves no half file, links skipped, leftover part untouched) on Linux with `-race`; Windows CI run below. GUI: checklist docs/M1B3_TEST.md.
- Not yet: attributes (read-only/hidden) not copied, overwrite, links, move.

## 0.1.0-alpha.5 – fix: other pane inside a deleted/renamed folder (2026-12-19)
- **Verified on Windows (owner, alpha.4, 21:06–21:14):** file deleted with F8 appears in the Recycle Bin with original location `C:\Cftest` and is restored by Explorer (checklist 1–2); **junction test (6): `slet-mig` → `C:\Cftest\test` deleted to the Recycle Bin, `test` and `cftest2.txt` still there afterwards.**
- **Found:** the other pane was inside `C:\Cftest\slet-mig` when it was deleted and kept showing it (empty list) instead of moving up.
- **Fix:** `refreshOthers` refreshes every other pane whose folder is the changed folder *or inside it*; `refresh` already walks up to the nearest existing folder and says so. Used after new folder, rename and delete.
- **Fix verified on Windows (owner, 22:37):** right pane inside `C:\Cftest\slet-test`, folder deleted from the left pane → right pane moved up to `C:\Cftest` by itself. **M1b-2 done.**

## 0.1.0-alpha.4 – M1b-2: delete to the Recycle Bin (2026-12-19)
- `ops.PlanDelete` (counts files, folders, bytes, links; never enters links – junction = `ModeIrregular`, symlink = `ModeSymlink`; stops counting after 200 000 entries or 3 s and says "at least"; changes nothing), `ops.HasRecycleBin` (`SHQueryRecycleBinW` on the drive root), `ops.Recycle` via `SHFileOperationW` `FO_DELETE` with `FOF_ALLOWUNDO | FOF_NOCONFIRMATION | FOF_WANTNUKEWARNING` – our own confirmation replaces Windows', but Windows still warns if anything would be destroyed instead of recycled; afterwards every path is checked to be gone. Paths > 259 characters refused (shell limit).
- GUI: F8 / Delete / context menu with one confirmation (name or count, totals, links line, up to 8 names); Shift+F8 / Shift+Delete only say permanent delete comes later.
- **Tested:** plan test on Linux; on the Windows CI runner: recycle a file, and **recycle a junction – target file must survive** (see CI log). GUI: checklist docs/M1B2_TEST.md for the owner.

## 0.1.0-alpha.3 – M1b-1: new folder and rename (2026-12-19)
- `internal/ops` (first package that changes files): `CheckName` (empty, `.`/`..`, forbidden characters and control characters, reserved names also with extension and `COM¹²³`, trailing space/dot, >255 UTF-16 units, direction/zero-width characters), `NewFolder` (never touches an existing item), `Rename` via `MoveFileExW` **without** replace (Windows refuses atomically; `os.Rename` is not used because it replaces on Windows), case-only rename allowed, links renamed themselves, `\\?\` prefix for long paths.
- GUI: F7, F2 / Shift+F6, modal name box (Enter/Esc/Tab), right-click and menu-key context menu (copy/cut/paste/delete/properties greyed), other pane refreshes when it shows the same folder, size column wider (`<LINK→MAPPE>`).
- **Tested:** ops unit tests pass on Linux (incl. `-race`); a new `windows-latest` CI job runs them on Windows before the exe is built. **GUI not tested here** (Wine crashes in the build environment) – checklist docs/M1B1_TEST.md for the owner.
- **Partly verified on Windows (owner, 20:32, screenshot):** new folders created in `C:\Cftest`, a folder renamed to a name with ø (`Cftest2omdøbt`), size column fits `<LINK→MAPPE>` (checklist 1, 9-ish, 16). 20:37: rename onto an existing file refused with "already exists – nothing was changed", both files still listed with unchanged dates (checklist 7; files were empty, so content not compared); `CON` refused with the reserved-name text (3); `a?b` refused with the forbidden-characters text (5). 20:39: `test.` refused with the trailing-dot text, shown as `test·` (the dot made visible) (4). The `test` folder from 20:37 was typed without a dot. 20:41: junction `minjunction` (→ `C:\Cftest\test`, shown `<LINK→MAPPE>`, attribute L) renamed to `minjunction2` with F2 (15); `minjunction2.` with a trailing dot was refused first, as it must be. 20:44 full-screen shot: `minjunction2` and the target folder `test` both listed, `test` unchanged (15 confirmed); F5/F8 status message shown (14). Not yet reported: 11–13 (menu key, both panes, Esc) – minor. **M1b-1 core behaviour verified.**

## Remote / FXP – plan written (2026-12-19)
- Owner's brief "Advanced File Transfer & FXP" turned into docs/TRANSFER_PLAN.md: provider interface, GUI-free transfer engine (M3a), server manager, per-profile proxy routes with Proxy Lock, FXP and secure FXP with disclosure, relayed cross-protocol transfers, test plan, milestones M3a–M5f.
- Libraries researched (docs/RESEARCH.md): jlaffaye/ftp (ISC), studio-b12/gowebdav (BSD-3), pkg/sftp (BSD-2), x/net/proxy (BSD-3); FXP has no Go library and needs own control commands.
- **Implemented:** nothing. **Tested:** nothing. Order unchanged: M1b local operations come first.

## M1b – plan written (2026-12-18)
- docs/M1B_PLAN.md: plan → confirm → execute → report; conflict classes incl. cloud placeholders (found on Windows: `C:\comics`, reparse tag 0x9000701A – correctly shown as a normal folder by alpha.2); `.cluckpart` temp files; journal; 18 failure cases with tests; work order new folder/rename → Recycle Bin → copy → move → permanent delete. **No code yet.**
- Pending small fix: size column too narrow for "<LINK→MAPPE>".

## 0.1.0-alpha.2 – M1a polish (2026-12-18)
- Plain-language errors in both languages (`listing.Why`: denied / not found / drive not ready / other) with the raw error as detail; link target in the status line (`listing.LinkTarget`, reads the link without following it); key hint shortened, hidden below 760 px, labels end with "…" instead of being cut.
- Tests: `Why`, `LinkTarget`. **Verified on Windows (owner, 22:36):** plain-language access-denied dialog with detail line, link target "→ C:\Users" in the status line, hint not cut off.

## 0.1.0-alpha.1 – M1a: browsing only (2026-12-18)
- Native Win32 window, two virtual list views (owner data), Danish/English by Windows UI language, DPI-aware (per monitor), long-path aware manifest, own icon.
- Tab / Enter / Backspace / Ctrl+R / type-to-find; drive list above roots; natural sort; size, date, attributes.
- Links: only symbolic links and junctions (reparse tag) count as links; OneDrive placeholders etc. are ordinary entries. Navigating into a folder link is allowed (browsing is not recursive).
- Spoofing characters in names made visible (`listing.Visible`).
- Enter on a program asks first (MessageBox); "don't ask again" waits for settings storage.
- **No file is changed by this build** – the operation engine (M1b) is not started.
- Tests: listing (parent paths incl. UNC, natural sort, size format, program detection, spoofing, links not followed).
- **Verified on Windows (owner, 2026-12-18):** fast smooth scrolling in `C:\Windows\System32`; `C:\Documents and Settings` (compatibility junction with a deny-list ACE) shows "access denied" and stays put, no crash; Task Manager memory 2.7 MB (active private working set) with both panes open, CPU ~0.1 %.
- Found: the access-denied message mixes Danish and Go's English error text → friendly text with the raw error as detail. Idea: show a selected link's target in the status line ("→ C:\Users").

## M0 – Planning (2026-12-18)
- Vision, architecture (AD-1 … AD-7), security rules, roadmap, contributor rules written.
- Research: existing open-source dual-pane managers, Go libraries for later milestones, Windows copy APIs – docs/RESEARCH.md.
- **Implemented:** nothing yet. **Verified on Windows:** nothing yet.

### Decisions by the owner (2026-12-18)
- **Keys:** Total Commander style (F5 copy, F6 move/rename, F7 new folder, F8 delete) **and** the usual Windows keys (Ctrl+C / Ctrl+X / Ctrl+V, Delete, F2 rename, Alt+Enter properties).
- **Right-click menu:** copy, cut, paste, delete, rename, properties – like other apps.
- **Enter on a program runs it**, after a "Run this program?" question with a checkbox *Don't ask again* (setting, can be turned back on).
- **Executable name:** `CluckingFiles.exe`.
