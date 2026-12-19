# M1b-3 Windows checklist (copy) – 0.1.0-alpha.6

Left pane `C:\Cftest`, right pane another test folder (e.g. `C:\Cftest\maal`).

| # | Do | Expected |
|---|---|---|
| 1 | Select a file, **F5** | question "Copy “name” to …" with totals; Yes → it appears on the right, same date |
| 2 | F5 the same file again | conflict question; **Yes** → skipped, existing file unchanged |
| 3 | F5 again, answer **No** | copy appears as `name (2).txt`; again → `name (3).txt` |
| 4 | Copy a folder with sub-folders | whole tree arrives, status line says how many files |
| 5 | Copy something big (a few GB) and press **Esc** halfway | status says cancelled; no `.cluckpart` and no half file on the right |
| 6 | Start a big copy and close the window | it cancels and cleans up first, then closes |
| 7 | Copy a folder containing a junction | junction skipped and counted; the target's contents are not copied |
| 8 | Right pane inside the folder you copy (copy a folder into itself) | refused, nothing copied |
| 9 | During a copy press F7 / F8 | "a copy is running – wait or Esc" |
| 10 | Open a copied file | content is the same as the original |
