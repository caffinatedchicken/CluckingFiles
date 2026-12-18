# M1a test checklist – browsing (0.1.0-alpha.1)

Nothing in this build changes files, so these tests are safe.

- [ ] Starts without warnings other than SmartScreen; title shows the version; icon shown in the taskbar.
- [ ] Left pane = your user folder, right pane = `C:\`; the active pane label has ▶.
- [ ] **Tab** switches pane (▶ moves); typing letters jumps to a matching name.
- [ ] **Enter**/double-click opens folders; **Backspace** and `..` go up and select the folder you came from; above `C:\` the drive list appears.
- [ ] A folder with many files (e.g. `C:\Windows\System32`) scrolls smoothly and opens quickly.
- [ ] Sizes, dates, attributes look right; folders before files; `file2` before `file10`.
- [ ] A junction (e.g. `C:\Users\<you>\Application Data` or `C:\Documents and Settings`) shows `<LINK→DIR>`; opening it gives "access denied" or its target, never a crash.
- [ ] A folder you may not read (e.g. `C:\System Volume Information`) shows an error and stays where you were.
- [ ] Enter on a `.txt` opens it in its normal program; Enter on an `.exe` asks first, **No** does nothing.
- [ ] Ctrl+R after deleting the shown folder in Explorer jumps to the nearest existing parent and says so.
- [ ] Moving the window to a monitor with different scaling keeps text sharp.
- [ ] Task Manager: memory use with both panes open (note the number).
