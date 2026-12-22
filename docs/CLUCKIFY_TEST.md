# CLUCKIFY integration checklist – 0.1.0-alpha.20

| # | Do | Expected |
|---|---|---|
| 1 | Start with CLUCKIFY running | right end of the status line: `🐔 CLUCKIFY: aktiv · N bundet · M blokeret` matching CLUCKIFY's own dashboard |
| 2 | Stop the CLUCKIFY service (if you want to test it) | within a minute: `stoppet`; start it again → `aktiv` |
| 3 | View → Vis CLUCKIFY-status off | lamp gone, status line wider; on again → back |
| 4 | Right-click chrome.exe (or Brave/Edge) → *Start via CLUCKIFY-proxy…*, port 3686 | Desktop shortcut "chrome (CLUCKIFY 3686).lnk"; the box says ✅ if CLUCKIFY locks chrome.exe to 127.0.0.1:3686, otherwise ⚠ |
| 5 | Start the shortcut, open a "what is my IP" page | the proxy's exit IP |
| 6 | Same for Discord.exe (in its app-… folder) | shortcut targets Update.exe with --process-start-args |
| 7 | firefox.exe | explanation, no shortcut |
| 8 | notepad.exe | warning first; Cancel is the default |
| 9 | Type 10.0.0.5:3686 as port | refused (only this PC) |
| 10 | Make the same shortcut twice | the second gets "(2)", the first is untouched |
