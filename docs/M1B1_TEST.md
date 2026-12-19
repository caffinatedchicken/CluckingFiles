# M1b-1 Windows checklist (new folder, rename) – 0.1.0-alpha.3

Use a throw-away folder, e.g. `C:\cftest`. Write the result of each line in DEVELOPMENT_STATUS.md.

| # | Do | Expected |
|---|---|---|
| 1 | In `C:\cftest` press **F7**, Enter | folder "Ny mappe"/"New folder" appears and is selected |
| 2 | F7 again, Enter (same name) | message "already exists – nothing was changed", box opens again |
| 3 | F7, type `CON`, Enter | refused, explanation about reserved names |
| 4 | F7, type `test.` | refused, trailing dot explanation |
| 5 | F7, type `a?b` | refused, forbidden characters |
| 6 | Select a file `rapport.txt`, **F2** | box opens with only `rapport` selected |
| 7 | Rename it to the name of another existing file | refused, **both files unchanged** (open them) |
| 8 | Rename `rapport.txt` → `RAPPORT.TXT` | case changes, nothing else |
| 9 | **Shift+F6** on a folder | same rename box |
| 10 | Right-click a file → Rename / New folder | both work; copy/delete etc. greyed out |
| 11 | Menu key or Shift+F10 | same menu |
| 12 | Same folder open in both panes, rename in one | the other pane updates too |
| 13 | Esc in the box | nothing changes |
| 14 | F5 / F6 / F8 / Delete | status line says "comes in the next builds – nothing was changed" |
| 15 | Rename a junction (e.g. made with `mklink /J lnk C:\cftest\Ny mappe`) | the junction gets the new name, target folder unchanged |
| 16 | Size column with a `<LINK→MAPPE>` | text fits |
