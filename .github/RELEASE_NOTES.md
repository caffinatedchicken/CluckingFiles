**CluckingFiles 0.1.0-alpha.38 – Fonts and text styles**

Download `CluckingFiles.exe` and run it. No installer, no admin rights, no network, no telemetry.
Windows SmartScreen may warn because the file is not code-signed: *More info → Run anyway*. Check the download against `CluckingFiles.exe.sha256`.

Try it on a test folder first.

### New in alpha.38 – your own text look (Konfiguration → Udseende)
- **Skrifttype i listerne…** – Windows' font dialog: any installed font and size (6–36 pt) for the file lists.
- **Mapper med fed** (on by default) and **Skjulte filer i kursiv** (off by default) – can be combined.
- **Egen markeringsfarve…** – pick the colour of selected rows (with a skin); the text on it is kept readable automatically. **Skinnets markeringsfarve** goes back.
- All remembered. Text shadow and per-element styling come with Feather Forge.

### New in alpha.37
- Footer: selecting only folders now says "markeret 1 mappe(r)" instead of a misleading "(0 B)".
- The status line no longer repeats the active pane's counts (they are in its footer); it keeps messages, filter info and link targets.

### New in alpha.36 – FeatherBar
- Toolbar buttons **light up softly in the accent colour when the mouse is over them**, with a thin accent line underneath; pressed is a step stronger.
- **Obsidian** uses the palette from the owner's "Obsidian Cockpit" brief (header #101217, panels #141920, text #C7D0DC, antique gold).
- MANTRA Mini Deck and BAWK Pulse are written into the roadmap – they wait for CLUCKLINK.

### New in alpha.35 – the bundled skins
- Konfiguration → Udseende now also has **Ghost Protocol** (cyan), **Radioaktivt Æg** (green), **Crimson Coop** (coral), **Commander 1998** (navy and yellow) and **Porcelæn** (light) – from the owner's design brief. All pass the same readability tests as the others (text 4.5:1, accent and dim text 3:1, selected rows 4.5:1).
- Commander 1998 uses a deeper navy instead of the brief's grey chrome for now: a grey bar needs its own text colour, which comes with the next skin step.
- Playlists (.m3u, .m3u8, .pls) get the audio icon.

### New in alpha.34 – toolbar with BAWK Glyphs
- A row of flat buttons under the menu: refresh · new folder, copy, move, delete · search, compare, bookmarks · terminal, SSH servers. Each has a tooltip with its key. They only run the same commands as the menus.
- Follows the skin and the screen scaling. Turn it off/on under **Vis → Værktøjslinje** (remembered). The keyboard stays in the lists – the buttons never take Tab focus.

### New in alpha.33 – type or paste a path
- **Ctrl+L** turns the path above the pane into a text field: type or paste a path, **Enter** goes there, **Esc** cancels.
- A path to a **file** opens its folder with the file selected. Quotes from Explorer's "Copy as path" are removed, `C:` alone means `C:\`, and `%USERPROFILE%`-style variables are expanded. Nothing is ever run.

### New in alpha.32 – a footer under each pane
- Each pane shows its own line: files (total size) and folders, **what is selected and how big it is**, and **free space on that pane's drive** – also for the pane you are not in.
- The status line at the bottom keeps messages, filter info and link targets.

### New in alpha.31 – file icons (BAWK Glyphs)
- Every row gets an icon from the owner's own **BAWK Glyphs / Forged Edition**: folder, ".." (open folder), drive, network share, file – and by type: **audio** (flac, mp3, wav, …), **video** (mkv, mp4, …), **archive** (zip, 7z, rar, …), **code/text** (go, json, md, log, cue, nfo, …).
- The size follows your screen scaling (16 px at 100–125 %, 24 px at 150–175 %, 32 px at 200 %, 48 px above).
- Colours follow the skin: each glyph keeps its hue but is adjusted until it stands out from the background (contrast 3:1, tested for every skin and for Windows' colours).

### New in alpha.30
- When a name is still cut off (narrow window), **hovering it shows the whole name** in a small tip.

### New in alpha.29
- The **name column takes all the free width** (measured from the list itself, so it grows when there is no scroll bar and adjusts when one appears). Size, date and attribute columns are a little narrower – long file names are cut off much less.

### New in alpha.28 – Obsidian and skin fixes (step 1 of the owner's "Obsidian & Feather Forge" design)
- New skin **Obsidian** (Konfiguration → Udseende): graphite with antique gold, gold selection.
- With any skin: **readable column headers** (text in the skin's colour), a **dark tab row** drawn in the skin's shades with a gold underline under the active pane's tab, and **selected rows in the skin's colours** – brighter in the active pane, dimmer in the other.
- Windows' own colours are unchanged. Still native: menus that fold out, dialogs and scroll bars follow Windows where it allows.

### New in alpha.27 – quick drive switch
- **Click the path above a pane** (or Alt+F1 / Alt+F2) → the drive menu. No more going all the way up to change drive.
- Each pane **remembers the last folder per drive**: switching back to C: returns to where you were on C:; the menu shows that folder next to each drive. Choosing the drive you are already on goes to its root. If the remembered folder is gone, it falls back to the drive's root. Remembered between runs.

### New in alpha.26
- Compare folders no longer says "the folders look the same" when the only thing in common is a sub-folder it did not open – it now says so and suggests going into it. The box title no longer shows the key hint.

### New in alpha.25
- **Folders are shown in bold** (also "..", drives and links to folders), so they stand apart from files at a glance (owner wish).

### New in alpha.24 – Compare folders (Shift+F2)
- Værktøjer → **Sammenlign mapper** or **Shift+F2**: compares the two panes by name (case-insensitive), size and time (±2 s for FAT/exFAT). Each pane then has selected what exists only there, is newer there, or differs without a clear winner – press **F5** to copy it across.
- A summary box shows the counts. Folders present on both sides are not opened (yet); links are never followed. Nothing is changed by comparing.
- Honest limit: same size and time counts as "same" – content comparison (checksums) comes next.

### New in alpha.23
- With a skin on, the **menu bar** follows it too (owner-drawn top-level items, hover in the accent shade; Alt+letter still works). The drop-down menus keep Windows' own look; on Windows 11 a thin light line under the bar can remain – Windows draws it.

### New in alpha.22 – skins and language
- Konfiguration → **Udseende**: Windows' farver, Lys, Mørk, Natugle, Hønsehus, Kul (høj kontrast) – and **Egen farve…**: pick one colour and the whole surface becomes shades of it. Text and accent are always kept readable (WCAG contrast is tested for the presets and a sweep of 4096 base colours).
- The active pane's path shows in the accent colour. On Windows 11 the title bar follows the skin.
- Konfiguration → **Sprog**: Følg Windows / Dansk / English (takes effect at next start).
- Honest limits: the menu bar, the tab row and small dialogs keep Windows' own look. Dark lists, scroll bars and buttons use Windows' built-in dark theme names; on older Windows they simply stay light.
- docs/NETWORK.md: what CluckingFiles uses on the network (now: nothing; ssh.exe is its own program and needs its own CLUCKIFY rule), and the planned M5 ports.

### New in alpha.21 – SSH servers (Shift+F9)
- **Shift+F9** or Network → *SSH-servere…*: bookmarks for your own servers (name + `user@host` or `user@host:port`, IPv6 in `[ ]`).
- Each server: **Open SSH** (a tab in Windows Terminal, or a console window) and **apt update + upgrade** (`sudo apt update && sudo apt upgrade`, then the terminal waits for Enter so you can read the result). sudo asks for its password and apt asks before upgrading – in the terminal you see.
- Uses Windows' own `ssh.exe` and your keys. **CluckingFiles never sees, asks for or stores a password**, and opens no connection itself. If `ssh.exe` is missing it says how to add Windows' "OpenSSH Client" – it installs nothing itself.
- Addresses are checked strictly (no leading `-`, no spaces or shell characters), so nothing can be passed to ssh.exe as an option.

### New in alpha.20 – CLUCKIFY integration (optional)
- **Status lamp** at the right of the status line: `🐔 CLUCKIFY: aktiv · 2 bundet · 1 blokeret`, plus `⚠ … kræver opmærksomhed` when an app's identity changed or rules are missing; `stoppet` / `svarer ikke`. Nothing is shown when CLUCKIFY is not installed. Updated every minute. View → *Vis CLUCKIFY-status* turns it off.
- How: CluckingFiles asks the CLUCKIFY service for its status over the local pipe with the **read-only** `status` request, after checking that the pipe belongs to the service process. It never sends anything that changes CLUCKIFY. No network code.
- **Start via CLUCKIFY proxy** (right-click an .exe, or Network menu): makes a Desktop shortcut that starts the app with its own proxy flags – Chrome/Edge/Brave/Vivaldi/Opera and known Electron apps `--proxy-server=socks5://127.0.0.1:PORT --force-webrtc-ip-handling-policy=disable_non_proxied_udp`; Discord through its `Update.exe`. Only proxy addresses on this PC are accepted. Firefox gets an explanation instead (no start flag). Unknown programs only after a warning. Never overwrites a shortcut.
- Afterwards it says honestly whether **CLUCKIFY already locks that program to the same port** (✅), to another port (⚠), or not at all (⚠ – then the flag is only a request, not a guarantee).

### New in alpha.19 – Classic Commander UI, stage 1
- **Menu bar:** File, Edit, View, Navigation, Tabs, Tools, Network, Configuration, Help. Everything that works is there with its key; what does not exist yet is **greyed out and marked "(coming)"** (multi-rename, lock/rename tab, compare, synchronize, archive, network, configuration).
- **Function-key bar** at the bottom, clickable: F3 View · F4 Edit · F5 Copy · F6 Move · F7 New folder · F8 Delete · F9 Terminal · F10 Exit.
- **F3 View** opens a file with its normal viewer – **never runs a program** (it says so). **F4 Edit** opens the file in Notepad – also never runs it. **F9** opens Windows Terminal (or cmd) in the pane's folder. **F10** exits (tabs saved, a running copy is cancelled and cleaned up first).
- **Ctrl+A** select all, **Num −** select none, **Num \*** invert. **Alt+Enter** Windows' Properties. **Alt+F1 / Alt+F2** choose a drive for the left / right pane. **Ctrl+\\** root of the drive.
- **Sort** by clicking a column (again = reverse) or from View: name, type, size, date. **Show hidden files** can be turned off. Both are remembered.
- **Free space** of the drive in the status line. The status line now always has the full width (the key hint moved into the F-key bar).
- Help → About shows the version and where the settings file is.

### Changed in alpha.18 (found by the owner)
- In a search, **all words must match** (`*.epub wicca` = epub files with "wicca" in the name). Inside one word `;` means *or* (`*.epub;*.pdf wicca`). A trailing comma is ignored (`*.epub, wicca` works). Before, words meant *or*, so `*.epub, wicca` only matched by luck.

### New in alpha.17 – search (Alt+F7)
- **Alt+F7** searches the current folder and all sub-folders with one line:
  - name: `*.epub wicca` (all words must match), `*.jpg;*.png` (`;` = or)
  - size: `>100MB`, `<2GB` (B, KB, MB, GB, TB)
  - date: `efter:2026-01-01`, `før:2026-06-01` (or `after:` / `before:`)
  - content: `tekst:"some words"` (or `text:`), case-insensitive, UTF-8/ASCII
- Results appear in the pane (relative paths). **Enter** opens the file's folder with the file selected, **Backspace** goes back. Ctrl+F filters the results; Ctrl+H checksums them. Copy/move/delete work after Enter, in the real folder.
- **Esc** stops and shows what was found so far. Links and junctions are never followed. Folders without access are skipped and counted. At most 5000 results.

### New in alpha.16 – quick filter (Ctrl+F)
- **Ctrl+F** opens a filter field above the pane; the list shows only names that match while you type. Case-insensitive; `*` and `?` are wildcards (`*.mp4`), `;` gives several (`*.jpg;*.png`); without wildcards it means "contains".
- **Enter / ↓** goes to the list with the filter kept; **Esc** removes it. Opening another folder starts unfiltered.
- Status line: `Filter "…": 12 of 340`. F-keys and Ctrl+C/X work on what you see.

### New in alpha.15 – tabs, history, bookmarks
- **Tabs** above each pane: **Ctrl+T** new tab (same folder), **Ctrl+W** close tab, **Ctrl+Tab / Ctrl+Shift+Tab** next/previous, or click a tab. Each tab remembers its folder and selected item.
- **History per tab:** **Alt+←** back, **Alt+→** forward (up to 50 steps).
- **Bookmarks: Ctrl+D** – a menu with your folders (1–9, 0 as hotkeys), *Add this folder*, and *Remove*. Removing a bookmark never touches the folder.
- **Remembered:** tabs and bookmarks are saved in `CluckingFiles.settings.json` – next to the exe when that folder is writable (portable), otherwise in `%APPDATA%\CluckingFiles`. Saved safely (temporary file, then replace). A damaged file is kept as `.broken-…` and the program starts fresh and says so.
- A tab or bookmark whose folder is gone opens the nearest folder that still exists and says so.

### New in alpha.14 – checksums (Ctrl+H)
- **Ctrl+H** (or right-click → *Checksum / verify*) on one or more files: SHA-256, SHA-1 and MD5 in one read, in the background, **Esc** cancels.
- If `file.sha256` (or `.sha1`, `.md5`, `…sum`) lies next to the file, it is compared automatically: **✅ matches** or **❌ does NOT match**.
- **Ctrl+H on a checksum file** (`.sha256`, `SHA256SUMS`, `.md5` …) checks every file it lists: OK / WRONG / missing. Understands `hash  name`, `hash *name`, `SHA256 (name) = hash` and hash-only files. Names that point outside the folder are skipped and reported, never followed. Lines it does not understand are counted, never guessed.
- **Copy SHA-256** or **Save .sha256 file** – never overwrites an existing checksum file.
- MD5 and SHA-1 are shown for old checksum files only; the box says SHA-256 is the one to trust.

### New in alpha.13 – permanent delete (Shift+F8 / Shift+Delete)
- Deletes **without the Recycle Bin**. One question that says so plainly, with totals and names.
- **The safe button comes first: Enter, Esc and the close box all mean Cancel.** You have to click *Delete permanently*.
- Links and junctions are removed as links – never entered, what they point to is never touched.
- Read-only or in-use items are not forced; they are listed afterwards.
- **Esc stops** between files; the status line says how many were already deleted.

### alpha.12 – clipboard diagnostics
- Owner test of alpha.11: Ctrl+C said "1 item on the clipboard", but Ctrl+V (in CluckingFiles and in Explorer) found nothing.
- A new Windows test writes files to the real clipboard and reads them back: **passes** on the GitHub Windows runner, so the data format is right.
- Ctrl+C / Ctrl+V now show the exact Windows error in the status line, to find what is different on the owner's machine.

### New in alpha.11 – clipboard (Ctrl+C / Ctrl+X / Ctrl+V)
- Files go on the **real Windows clipboard**, so it works both ways with Explorer: copy in CluckingFiles → paste in Explorer, and copy or cut in Explorer → paste in CluckingFiles.
- **Ctrl+V in CluckingFiles always uses its own safe engine** – the same question box (*Copy/Move / Skip existing / Keep both / Cancel*), `.cluckpart`, no overwrite, Esc cancels.
- Ctrl+X does nothing by itself – the move happens on Ctrl+V, and a cut is used once (cleared afterwards, like Explorer).
- Right-click → *Paste* when there are files on the clipboard.
- For now the clipboard files must come from one folder (Explorer search results from several folders are refused with a message).

### New in alpha.10 – move (F6)
- **F6** (or right-click → *Move to other pane*) moves the selection to the other pane's folder. Same question box as copy: *Move / Cancel*, or with existing names *Skip existing / Keep both – copy as (2) / Cancel*. Nothing is ever overwritten.
- **Same drive:** one rename per item – instant, nothing is copied. Links move along as links.
- **Another drive:** each file is copied exactly like F5 (`.cluckpart`, size check) and the original is removed **only after its copy is complete**. A source folder is removed only when it is empty. Links stay at the source and are reported; what they point to is never touched.
- **Esc** cancels: finished files are moved, the file in progress is removed from the target and **still at the source**.
- Shift+F6 is still rename.

### Fixed in alpha.9
- The question box grows wide enough for its buttons (the Danish "Spring eksisterende over" stuck out of the box).

### Changed in alpha.8 (found by the owner testing alpha.7)
- The copy question now has **buttons that say what they do**. Before, a name conflict used Yes/No/Cancel where "No" meant "keep both" – pressing "No" made a `(2)` copy, which nobody would expect. Now it is one question with *Copy / Cancel*, or when names already exist *Skip existing / Keep both – copy as (2) / Cancel*. Enter = the first button, Esc = Cancel.

### Fixed in alpha.7 (found by the owner testing alpha.6)
- **Esc did not stop a copy.** After a question box the keyboard focus sat on the main window instead of a list, so Esc (and F-keys) went nowhere. Esc now cancels a running copy wherever the focus is, and the focus goes back to the active list after every question box.

### New in alpha.6 – copy (F5)
- **F5** (or right-click → *Copy to other pane*) copies the selected items to the folder in the other pane. One question first: what, where to, how many files and folders, how much.
- **Nothing is ever overwritten.** If something with the same name is already there you choose: *Skip existing*, *Keep both – copy as (2)*, or *Cancel*.
- Every file is written as `name.cluckpart` and only gets its real name when it is complete and its size is checked – a half file never looks finished.
- **Esc cancels** while copying. Files that were finished stay; the one in progress is removed. Closing the window during a copy cancels it the same way first.
- Progress in the status line: percent, files, current file name.
- Modification times are kept. Links inside folders are **skipped and counted**, never followed (copying links comes later).
- A folder cannot be copied into itself.
- Windows attributes (read-only, hidden) are not copied yet.

### Fixed in alpha.5
- When a folder is deleted or renamed, the other pane no longer stays inside it showing an empty list: it moves up to the nearest folder that still exists and says so in the status line (found by the owner while testing alpha.4).

### New in alpha.4
- **F8 / Delete** (and right-click → *Delete to Recycle Bin*) move the selected items to the Recycle Bin – the same way Explorer does, so they can be restored from there.
- One question first: what will be deleted, and for folders or several items how many files and folders and how much space. Links and junctions are counted separately: **only the link is removed, never what it points to.**
- If anything would be deleted **permanently** instead (the drive has no Recycle Bin, or the item is too big for it), it is refused, or Windows itself asks first – nothing disappears for good without a question.
- Paths over 259 characters are refused for now (the Recycle Bin cannot take them) – nothing is deleted.
- After deleting, the item is checked to be really gone; the status line says what happened.
- **Shift+F8 / Shift+Delete** (permanent delete) is not in this build – it says so and does nothing.

### Still from alpha.3
F7 new folder, F2 / Shift+F6 rename (never replaces anything), refused names explained, right-click menu.

### Not yet
Overwrite on conflict, copying links, attributes.
