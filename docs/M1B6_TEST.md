# Permanent delete checklist – 0.1.0-alpha.13

Only in C:\Cftest, on throw-away files.

| # | Do | Expected |
|---|---|---|
| 1 | Select a file, **Shift+F8** | box "Slet … PERMANENT?" with *Annullér* first |
| 2 | Press **Enter** | nothing deleted, status "Intet blev slettet" |
| 3 | Shift+F8 again, press **Esc** | nothing deleted |
| 4 | Shift+F8, click **Slet permanent** | gone, and **not** in the Recycle Bin |
| 5 | Folder with a junction inside (`mklink /J`) → Shift+F8 → Slet permanent | folder gone; the junction's target folder and its files still there |
| 6 | A read-only file (Properties → Read-only) → Shift+F8 → Slet permanent | not deleted, listed as could not be deleted |
| 7 | Big folder, Esc during the delete | stops, status says how many were deleted |
