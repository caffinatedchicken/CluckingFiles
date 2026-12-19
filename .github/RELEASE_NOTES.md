**CluckingFiles 0.1.0-alpha.5 – delete to the Recycle Bin**

Download `CluckingFiles.exe` and run it. No installer, no admin rights, no network, no telemetry.
Windows SmartScreen may warn because the file is not code-signed: *More info → Run anyway*. Check the download against `CluckingFiles.exe.sha256`.

Try it on a test folder first.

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
Copy and move (next), permanent delete (last).
