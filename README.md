# CluckingFiles

**A lightweight, fast, dual-pane file manager for Windows 10/11 (x64).**
Part of **The BAWK Collective**. WE ARE THE BAWK. *Resistance is fowl-tile.*

> **Status: 0.1.0-beta.1 – milestones 1 and 2 done, first beta.** Made by one hobby developer with AI help and tested
> by the owner on one PC and in Windows Sandbox. Not code-signed. See [DEVELOPMENT_STATUS.md](DEVELOPMENT_STATUS.md)
> and [ROADMAP.md](ROADMAP.md).

## Honest status

**Works and verified on Windows** (owner, with `tools/m1-torture-test.ps1`, which checks every result with SHA-256):
two panes, tabs, copy/move/rename/delete, Recycle Bin, search, checksums, folder compare, SSH bookmarks, skins –
and the nasty cases: paths over 260 characters, names with æøå, emoji, a right-to-left override (shown as
`⟦202e⟧`, so `invoice⟦202e⟧txt.exe` cannot pose as a `.txt`), reserved names and a trailing dot; deleting a folder
with a junction never touches what the junction points to; junction loops are not followed; locked files are asked
about and never half-moved; cancel leaves no partial file; a 100 000-file folder stays smooth.
**Killed in the middle of a move to a USB stick, no file was lost:** the source of each file is deleted only after its
copy is verified, and an unfinished file only ever exists under a temporary `.cluckpart` name.

**Known limitation:** after a crash or a forced close in the middle of a move, CluckingFiles does not yet tell you –
files that were already copied may exist in both places, and one `.cluckpart` file may remain in the target. Nothing
is lost, but you have to tidy up yourself. A journal with a recovery dialog (resume / clean up / leave as is) comes
with the transfer engine in milestone 3.

**Not yet:** pause/resume and a queue (M3), batch rename, quick view, network transfers (M5). No telemetry, ever.

## What it is

An orthodox (two-panel) file manager in the tradition of Norton Commander and Total Commander, with its own interface and its own code:

- two panes, tabs, keyboard first
- copy, move, rename, delete, create – with clear confirmations and a transfer queue
- search, filtering, batch rename, folder compare
- checksums, including **one-click verification against a `.sha256` file** (every BAWK release ships them)

## What it promises

- **Never overwrites or deletes silently.** Every operation shows what it will do before it does it. Delete goes to the Recycle Bin unless you explicitly ask otherwise.
- **Offline first.** No network code runs unless you turn a network feature on. No telemetry, no ads, no accounts, no subscriptions.
- **Small and native.** One executable, native Windows controls, low RAM and CPU. No web runtime, no framework.
- **Independent.** Works on its own. When CLUCKIFY is present it can be used as a proxy (later milestones), with no silent direct fallback.

## Why another file manager

Total Commander is excellent but closed source: nobody outside its author can check what its FTP code or plugins do with connections and passwords. CluckingFiles is open (GPLv3), offline by default, and built to fit the BAWK idea – an app declares what it needs, and CLUCKIFY can enforce it. A file manager sees every file you have; that makes "no network unless you ask" a security property, not a slogan.

## Documents

| | |
|---|---|
| [ARCHITECTURE.md](ARCHITECTURE.md) | design, components, the operation engine |
| [SECURITY.md](SECURITY.md) | threat model and safety rules |
| [ROADMAP.md](ROADMAP.md) | milestones |
| [DEVELOPMENT_STATUS.md](DEVELOPMENT_STATUS.md) | what is done and verified |
| [AGENTS.md](AGENTS.md) | rules for anyone (human or AI) working on the code |
| [docs/RESEARCH.md](docs/RESEARCH.md) | existing projects, libraries and Windows APIs evaluated |

## License

GPLv3 – see [LICENSE](LICENSE). Every dependency must be GPLv3-compatible.
