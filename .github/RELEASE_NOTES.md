**CluckingFiles 0.1.0-beta.1 – first beta: it never loses a file**

Download `CluckingFiles.exe` and run it. No installer, no admin rights, no network, no telemetry.
Windows SmartScreen may warn because the file is not code-signed: *More info → Run anyway*. Check the download against `CluckingFiles.exe.sha256`.

### Why "beta" now
Milestones 1 and 2 are done, and the promise of milestone 1 – **never lose a file** – has been tested the hard way with
`tools/m1-torture-test.ps1`, which builds nasty folders, tells you what to do, and checks every result with SHA-256:

| Test | Result |
|---|---|
| Path over 260 characters – copy, delete | ✅ |
| Names with æøå, emoji, right-to-left override, `NUL.txt`, trailing dot | ✅ (trailing dot fixed in alpha.39) |
| Spoofed name shown as `invoice⟦202e⟧txt.exe` | ✅ |
| **Delete a folder with a junction – the target survives** | ✅ |
| Junction loop not followed | ✅ |
| Locked file: asked, never half-moved | ✅ |
| Cancel a 1 GB copy – no partial file | ✅ |
| **Killed in the middle of a move to a USB stick – 0 of 300 files lost** | ✅ |
| 100 000 files in one folder | ✅ |
| Recycle Bin | ✅ |

### Since alpha.38
- **alpha.39:** names that end with a dot or a space (`trailing dot.`) can be copied, moved and deleted. Found by the torture test.
- README with an honest status.

### Known limitation
After a crash or a forced close in the middle of a move, CluckingFiles does not yet tell you. Files that were already
copied may exist in both places and one `.cluckpart` file may remain in the target. **Nothing is lost**, but you tidy
up yourself. A recovery dialog comes with the transfer engine (milestone 3).

Made by one hobby developer with AI help; tested on one PC and in Windows Sandbox. Try it on a test folder first.
