# CluckingFiles

**A lightweight, fast, dual-pane file manager for Windows 10/11 (x64).**
Part of **The BAWK Collective**. WE ARE THE BAWK. *Resistance is fowl-tile.*

> **Status: planning (milestone 0).** Nothing is implemented yet. See [DEVELOPMENT_STATUS.md](DEVELOPMENT_STATUS.md) and [ROADMAP.md](ROADMAP.md).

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
