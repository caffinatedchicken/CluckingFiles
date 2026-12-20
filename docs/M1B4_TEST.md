# M1b-4 Windows checklist (move) – 0.1.0-alpha.10

| # | Do | Expected |
|---|---|---|
| 1 | Same drive: select a file, **F6** → Move | gone on the left, there on the right, instantly |
| 2 | Same drive: move a big folder | instant (rename), status says moved |
| 3 | Move onto an existing name → *Skip existing* | nothing changes on either side |
| 4 | Move onto an existing name → *Keep both* | arrives as `name (2)` |
| 5 | **Other drive** (USB stick, second disk): move a folder | files arrive, source folder gone afterwards |
| 6 | Other drive: big file, **Esc** halfway | file still at the source, no half file / `.cluckpart` at the target |
| 7 | Other drive: folder containing a junction | junction stays at the source (so does the folder), message says so; target of the junction untouched |
| 8 | Shift+F6 | still rename |
| 9 | Right-click → Move to other pane | same as F6 |
