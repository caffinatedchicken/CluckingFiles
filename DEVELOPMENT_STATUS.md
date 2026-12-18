# Development status

## M0 – Planning (2026-12-18)
- Vision, architecture (AD-1 … AD-7), security rules, roadmap, contributor rules written.
- Research: existing open-source dual-pane managers, Go libraries for later milestones, Windows copy APIs – docs/RESEARCH.md.
- **Implemented:** nothing yet. **Verified on Windows:** nothing yet.

### Decisions by the owner (2026-12-18)
- **Keys:** Total Commander style (F5 copy, F6 move/rename, F7 new folder, F8 delete) **and** the usual Windows keys (Ctrl+C / Ctrl+X / Ctrl+V, Delete, F2 rename, Alt+Enter properties).
- **Right-click menu:** copy, cut, paste, delete, rename, properties – like other apps.
- **Enter on a program runs it**, after a "Run this program?" question with a checkbox *Don't ask again* (setting, can be turned back on).
- **Executable name:** `CluckingFiles.exe`.
