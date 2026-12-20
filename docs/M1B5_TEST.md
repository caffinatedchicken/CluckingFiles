# Clipboard checklist – 0.1.0-alpha.11

| # | Do | Expected |
|---|---|---|
| 1 | Select a file in CluckingFiles, **Ctrl+C**, paste in an **Explorer** window | Explorer copies it |
| 2 | In **Explorer**, copy a file (Ctrl+C), click a CluckingFiles pane, **Ctrl+V** | CluckingFiles' question box "Copy … to …"; Copy → it arrives |
| 3 | Explorer **Ctrl+X** a file → CluckingFiles Ctrl+V | question says *Move*; afterwards gone from the Explorer folder; Ctrl+V again: "no files on the clipboard" |
| 4 | CluckingFiles Ctrl+X → Ctrl+V in the other pane | moved; nothing moved before Ctrl+V |
| 5 | Ctrl+V a file into a folder where it already exists | *Skip existing / Keep both / Cancel* – never overwritten |
| 6 | Right-click in a pane after Ctrl+C | *Paste* is enabled |
| 7 | Ctrl+X, then Ctrl+V in the same folder | "already in … – nothing to move" |
