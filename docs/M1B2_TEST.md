# M1b-2 Windows checklist (delete to Recycle Bin) – 0.1.0-alpha.4

Use `C:\Cftest`. Write the result of each line in DEVELOPMENT_STATUS.md.

| # | Do | Expected |
|---|---|---|
| 1 | Select one file, **F8** | question "Move “name” to the Recycle Bin?"; Yes → gone from the list, status line says so |
| 2 | Open the Recycle Bin | the file is there; **Restore** puts it back |
| 3 | Select a folder with files, **Delete** | question shows files, folders and size |
| 4 | Ctrl/Shift-select several items, F8 | count + list of names in the question |
| 5 | Answer **No** | nothing changes |
| 6 | **The junction test:** `mklink /J slet-mig C:\Cftest\test`, put a file in `test`, select `slet-mig`, F8 | question says 1 link, only the link is removed; afterwards `test` and its file are still there |
| 7 | Right-click → Delete to Recycle Bin | same as F8 |
| 8 | Shift+F8 / Shift+Delete | status line: permanent delete comes later – nothing changed |
| 9 | (if you have one) USB stick or network drive | either refused ("no Recycle Bin") or Windows asks before permanent delete – never silent |
| 10 | Same folder in both panes, delete in one | the other updates |
