**CluckingFiles 0.1.0-alpha.3 – new folder and rename**

Download `CluckingFiles.exe` and run it. No installer, no admin rights, no network, no telemetry.
Windows SmartScreen may warn because the file is not code-signed: *More info → Run anyway*. Check the download against `CluckingFiles.exe.sha256`.

**This is the first build that changes files** – only by creating folders and renaming. Try it on a test folder first.

### New in alpha.3
- **F7** new folder, **F2** (or Shift+F6) rename. A small box asks for the name; for files only the part before the extension is selected.
- **Rename never replaces anything.** If the name is taken, nothing happens and you are told. Changing only upper/lower case (photo.JPG → photo.jpg) works.
- Names Windows would mangle are refused with a plain explanation: `< > : " / \ | ? *`, reserved names (CON, NUL, COM1 … also `NUL.txt`), a trailing space or dot, more than 255 characters, and invisible direction or zero-width characters that make a name look like something else.
- Renaming a link renames the link itself, never what it points to.
- Long paths (over 260 characters) work.
- **Right-click menu** (also the menu key or Shift+F10): Open, Rename, New folder. Copy, cut, paste, delete and properties are shown greyed out until they arrive.
- F5, F6, F8 and Delete say "comes in the next builds – nothing was changed".
- Wider size column, so `<LINK→MAPPE>` fits.

### What it does not do yet
Copy, move and delete (next M1b steps). The "don't ask again" checkbox for programs comes with settings storage.
