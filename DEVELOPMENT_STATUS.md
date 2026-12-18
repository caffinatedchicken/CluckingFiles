# Development status

## 0.1.0-alpha.1 – M1a: browsing only (2026-12-18)
- Native Win32 window, two virtual list views (owner data), Danish/English by Windows UI language, DPI-aware (per monitor), long-path aware manifest, own icon.
- Tab / Enter / Backspace / Ctrl+R / type-to-find; drive list above roots; natural sort; size, date, attributes.
- Links: only symbolic links and junctions (reparse tag) count as links; OneDrive placeholders etc. are ordinary entries. Navigating into a folder link is allowed (browsing is not recursive).
- Spoofing characters in names made visible (`listing.Visible`).
- Enter on a program asks first (MessageBox); "don't ask again" waits for settings storage.
- **No file is changed by this build** – the operation engine (M1b) is not started.
- Tests: listing (parent paths incl. UNC, natural sort, size format, program detection, spoofing, links not followed). **Verified on Windows: not yet** – checklist docs/M1A_TEST.md.

## M0 – Planning (2026-12-18)
- Vision, architecture (AD-1 … AD-7), security rules, roadmap, contributor rules written.
- Research: existing open-source dual-pane managers, Go libraries for later milestones, Windows copy APIs – docs/RESEARCH.md.
- **Implemented:** nothing yet. **Verified on Windows:** nothing yet.

### Decisions by the owner (2026-12-18)
- **Keys:** Total Commander style (F5 copy, F6 move/rename, F7 new folder, F8 delete) **and** the usual Windows keys (Ctrl+C / Ctrl+X / Ctrl+V, Delete, F2 rename, Alt+Enter properties).
- **Right-click menu:** copy, cut, paste, delete, rename, properties – like other apps.
- **Enter on a program runs it**, after a "Run this program?" question with a checkbox *Don't ask again* (setting, can be turned back on).
- **Executable name:** `CluckingFiles.exe`.
