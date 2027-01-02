# M1b plan – the operation engine (copy, move, rename, new folder, delete)

Status: **plan, no code.** Required by AGENTS.md before any code that changes files. Read with ARCHITECTURE AD-2 … AD-5 and SECURITY.md.

## 1. Scope

| Command | Keys | Windows primitive |
|---|---|---|
| Copy | F5, Ctrl+C → Ctrl+V | `CopyFileExW` (+ progress) |
| Move | F6, Ctrl+X → Ctrl+V | same volume: `MoveFileExW` (rename); other volume: copy → verify → delete source |
| Rename | F2, F6 on one item to the same folder | `MoveFileExW` without `MOVEFILE_REPLACE_EXISTING` |
| New folder | F7 | `CreateDirectoryW` |
| Delete | F8, Delete | Recycle Bin via `IFileOperation` (`FOFX_RECYCLEONDELETE`) |
| Delete permanently | Shift+F8, Shift+Delete | own walker + `DeleteFileW`/`RemoveDirectoryW` |

Not in M1b: pause/resume (M3), queue of several operations (one at a time for now), undo except via the Recycle Bin.

## 2. Flow

```
selection ──► PLAN (read only) ──► CONFIRM (dialog) ──► EXECUTE (worker) ──► REPORT
                    │                     │                    │
                    └─ conflicts, links,  └─ user decides each └─ journal before each step,
                       cloud files, size     conflict class        stop + ask on anything new
```

### 2.1 Plan (nothing changes)
Walk the selection with `FindFirstFileExW` (large fetch, basic info) **without following links** (AD-4). For every item record: source, target, size, attributes, reparse tag, and one of:

- `ok` – target does not exist
- `exists-same` – target exists, same size and date
- `exists-newer` / `exists-older` – target exists, differs
- `target-is-dir` / `source-is-dir` – type clash (never merged silently)
- `link` – symbolic link or junction: copied as a link (or skipped, user choice), **never** entered
- `cloud` – cloud placeholder (`IO_REPARSE_TAG_CLOUD*`, found on Windows: `C:\comics`, 0x9000701A): reading it makes Windows download it; the plan shows how many such files and their size
- `name-problem` – reserved name (`CON`, `NUL` …), trailing dot/space, too long for the target
- `inside-itself` – copying or moving a folder into itself or a sub-folder → refused
- `same-file` – source and target are the same file (also via different paths: compare volume serial + file ID) → refused

Totals: files, folders, bytes, bytes to download from the cloud, free space on the target volume.

### 2.2 Confirm
One dialog with the totals and, per conflict class, a decision: **ask each / overwrite / skip / rename (keep both)**. Default for every class is *ask each*; for `exists-same` the default is *skip*. Refusals (`inside-itself`, `same-file`, not enough free space) cannot be overridden. Every name is shown through `listing.Visible`.

Delete to the Recycle Bin: confirm with count and size. Permanent delete: a second, red confirmation that names the count, and – above 1 000 items or 1 GB – asks the user to type `DELETE`/`SLET`.

### 2.3 Execute
- Worker goroutine; UI stays responsive; progress dialog with current file, bytes, files, speed, **Cancel**.
- Before each step: write `{op, source, target, phase}` to the journal (`%LOCALAPPDATA%\CluckingFiles\journal.json`, fsync), after: mark done.
- Copy: `CopyFileExW(src, tmpTarget, …, COPY_FILE_FAIL_IF_EXISTS)` into `name.cluckpart`, then rename to the final name (replacing only if the plan said overwrite). A crash never leaves a half file under the real name.
- Cross-volume move: copy (as above) → verify size (and SHA-256 if the user ticked "verify") → delete source file → next file. Folders are removed only when empty and everything inside was moved.
- Anything not in the plan (target appeared, file locked, access denied, disk full) **pauses and asks**: retry / skip / cancel.

### 2.4 Cancel
`PROGRESS_CANCEL` from the progress routine: Windows deletes the partial target; files already done stay; for a move, sources of finished files are already gone and their copies are complete (that is the point of the order). The report lists exactly what was done.

### 2.5 After a crash
> **Moved to M3a (owner, 2027-01-02).** Not built in M1. Torture test T7 proved the safety part (no file lost when killed mid cross-volume move); the journal and recovery dialog come with the transfer engine, which needs the same journal for pause/resume.

At start, an unfinished journal opens a recovery dialog: what finished, which `.cluckpart` files exist, which sources still exist. Options: **resume**, **clean up partial files**, **leave as is**. Nothing is done without the user.

## 3. Failure cases and how each is tested

Tests run in `t.TempDir()` on Windows CI (`windows-latest` runner) and Linux where the case is portable.

| # | Case | Expected | Test |
|---|---|---|---|
| 1 | Copy over existing file, decision *skip* | target unchanged (hash) | unit |
| 2 | Copy over existing, *overwrite* | target = source; no `.cluckpart` left | unit |
| 3 | *Keep both* | `name (2).ext` created, original intact | unit |
| 4 | Folder into itself | refused at plan, nothing written | unit |
| 5 | Same file via two paths (junction) | refused | Windows unit |
| 6 | Junction to a folder with files, recursive delete | junction removed, **target files still exist** | Windows unit (the most important test) |
| 7 | Junction loop (a → b → a) | plan finishes, lists 2 links | Windows unit |
| 8 | Path > 260 characters | copy, move, delete work | Windows unit |
| 9 | Reserved name `NUL.txt`, trailing dot | handled via `\\?\`, flagged | Windows unit |
| 10 | Cancel mid-copy of a large file | no target file, source intact | Windows unit (progress callback cancels at 50 %) |
| 11 | Process killed mid cross-volume move | every file exists at source or target (or both); journal shows state | manual (two volumes / USB stick) |
| 12 | Locked file (open in another process with no sharing) | pause + ask; skip leaves it | Windows unit |
| 13 | Disk full on target | refused at plan if known; otherwise pause + ask, partial file removed | manual (small USB stick / VHD) |
| 14 | Read-only target file, *overwrite* | asks again (read-only is a conflict of its own) | unit |
| 15 | Cloud placeholder in selection | plan shows count and size to download | manual (`C:\comics`) |
| 16 | Recycle Bin delete | item in Recycle Bin, restorable | manual |
| 17 | Spoofed name (RLO) in a conflict dialog | shown with markers | unit (`Visible`) + manual |
| 18 | Copy to Explorer and back via clipboard | same plan/confirm as F5 | manual |

## 4. Windows verification checklist (to be written as docs/M1B_TEST.md)
Cases 6, 10, 11, 13, 15, 16, 18 by hand on real Windows, plus a full session on a throw-away folder tree with a long path, a junction, a locked file and a cloud placeholder.

## 5. Order of work (each a separate alpha, verified before the next)
1. **M1b-1:** New folder + rename (smallest change surface).
2. **M1b-2:** Delete to Recycle Bin.
3. **M1b-3:** Copy (plan, confirm, `.cluckpart`, cancel, journal).
4. **M1b-4:** Move (same volume, then cross-volume) and clipboard.
5. **M1b-5:** Permanent delete (last, because it is the only one without a way back).
