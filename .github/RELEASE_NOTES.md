**CluckingFiles 0.1.0-alpha.2 – browse only**

Download `CluckingFiles.exe` and run it. No installer, no admin rights, no network, no telemetry.
Windows SmartScreen may warn because the file is not code-signed: *More info → Run anyway*. Check the download against `CluckingFiles.exe.sha256`.

### New in alpha.2
- Error messages in plain Danish or English ("Access denied – Windows does not allow listing this folder"), with Windows' own text as a detail line. An empty card reader or DVD drive says so.
- When a link is selected, the status line shows where it points (→ C:\Users).
- The key hint at the bottom no longer gets cut off; it hides when the window is narrow.

### What this build does
- Two panes with your home folder on the left and `C:\` on the right.
- **Tab** switches pane, **Enter** opens a folder or file, **Backspace** goes up (above a drive: the drive list), **Ctrl+R** refreshes, typing a name jumps to it.
- Folders first, natural sort (file2 before file10), size, date and attributes.
- Links and junctions are marked `<LINK>` / `<LINK→DIR>`.
- Hidden spoofing characters in names (right-to-left override, zero-width, trailing dots/spaces) are shown, not hidden.
- **Enter on a program asks before running it.** Windows' SmartScreen still applies.

### What it does not do yet
**Nothing in this build changes any file.** Copy, move, rename, delete and new folder come with the operation engine in the next builds. The "don't ask again" checkbox for programs comes with settings storage.
