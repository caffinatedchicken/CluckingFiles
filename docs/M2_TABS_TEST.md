# Tabs, history, bookmarks checklist – 0.1.0-alpha.15

| # | Do | Expected |
|---|---|---|
| 1 | Start | a tab row above each pane, one tab each, named after the folder |
| 2 | **Ctrl+T** | a second tab with the same folder; the tab name follows when you open folders |
| 3 | Click between tabs / **Ctrl+Tab** / **Ctrl+Shift+Tab** | each tab shows its own folder and selected item |
| 4 | **Ctrl+W** | tab closes; on the last tab: "Det er den sidste fane" |
| 5 | Open A → B → C, **Alt+←** twice, **Alt+→** once | C → B → A, then B |
| 6 | **Ctrl+D** → *Tilføj …* | bookmark added (status line) |
| 7 | Another folder, **Ctrl+D** → the bookmark (or its number) | jumps there |
| 8 | **Ctrl+D** → *Fjern* → the bookmark | gone from the menu; the folder still exists |
| 9 | Close CluckingFiles, start again | same tabs, same folders, bookmarks still there; `CluckingFiles.settings.json` next to the exe |
| 10 | Bookmark `C:\Cftest\test`, delete that folder, use the bookmark | opens `C:\Cftest` and says the folder is gone |
