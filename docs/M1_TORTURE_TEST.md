# M1 torture test – "never lose a file"

Script: `tools/m1-torture-test.ps1` (Windows PowerShell 5.1 or 7, no administrator rights).

```
powershell -ExecutionPolicy Bypass -File .\m1-torture-test.ps1          # all tests
powershell -ExecutionPolicy Bypass -File .\m1-torture-test.ps1 -NoMany  # skip the 100 000-file folder
```

It builds a throw-away tree in `Desktop\CF-test` (refuses any folder it did not make), tells the owner what to do in
CluckingFiles for each test, and checks the outcome itself with SHA-256. Every attempt is written to
`Desktop\CF-test-result-<time>.txt`; a repeated test never replaces an earlier result. Cleanup removes junctions as
links first and only deletes folders named `CF-test*`.

| Test | Case (M1b plan §3) | Checked by the script |
|---|---|---|
| T1 | Path > 260 characters: copy, delete (#8) | hashes of the copy, source untouched |
| T2 | æøå, emoji, RLO, `NUL.txt`, trailing dot (#9, #17) | names and hashes; RLO marker in the conflict dialog asked |
| T3 | **Delete a folder containing a junction (#6)** | every file behind the junction still there |
| T4 | Junction loop (#7) | copy not followed into the loop |
| T5 | Locked file, no sharing (#12) | file intact at the source, the free files moved |
| T6 | Cancel mid-copy of a 1 GB file (#10) | no partial file, no `.cluckpart` |
| T7 | Process killed mid cross-volume move (#11) | every file at source or target with the right hash |

No USB stick or second disk? T7 offers a temporary virtual disk (VHDX, created with `diskpart`, attached and formatted
with the built-in Storage cmdlets, removed afterwards). That needs PowerShell started as administrator. It is a real
NTFS volume with its own drive letter, so the move is a real cross-volume copy-verify-delete.
| T8 | 100 000-file folder | owner's judgement |
| T9 | Recycle Bin (#16) | file found in the Recycle Bin |
