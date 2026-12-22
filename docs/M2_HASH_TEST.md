# Checksum checklist – 0.1.0-alpha.14

| # | Do | Expected |
|---|---|---|
| 1 | Select a file, **Ctrl+H** | box with SHA-256, SHA-1, MD5; status "Checksum klar" |
| 2 | *Kopiér SHA-256*, paste in Notepad | the 64-character hash |
| 3 | *Gem .sha256-fil* | `name.sha256` appears, selected |
| 4 | Ctrl+H on the file again | box says **✅ Passer med name.sha256** |
| 5 | Change one byte in the file (or rename another file to its name), Ctrl+H | **❌ Passer IKKE** |
| 6 | Ctrl+H on `name.sha256` itself | "1 af 1 fil(er) OK" (or FORKERT after step 5) |
| 7 | A big file (the 1.9 GB mp4), Ctrl+H, **Esc** halfway | "Checksum annulleret – intet blev skrevet" |
| 8 | Download a program with a published SHA-256 (e.g. a CluckingFiles release + its `.sha256`), put both in one folder, Ctrl+H on the `.sha256` | OK |
| 9 | Several files, Ctrl+H → *Gem* | `checksums.sha256` with one line per file; a second save makes `checksums (2).sha256` |
