# Security and reliability

A file manager has access to everything. The biggest risk is not an attacker – it is **losing data by accident**. The rules below are requirements, not goals.

## Rules

1. **Nothing is overwritten or deleted silently.** Every conflict is shown before execution (plan, see ARCHITECTURE AD-2) or stops execution and asks.
2. **Delete goes to the Recycle Bin** by default. Permanent delete is its own command with its own confirmation.
3. **Recursive operations never follow links** (junctions, symbolic links, mount points). Deleting a link never deletes its target.
4. **A cross-volume move deletes the source only after the copy is verified.**
5. **Interrupted operations are recoverable:** the journal records what was done; after a crash the app shows the unfinished operation and offers to resume or clean up. It never guesses.
6. **Cancel is safe at any moment:** a cancelled copy removes only its own partial file; nothing that existed before is touched.
7. **No network code runs unless the user turns a network feature on.** No telemetry, no update checks, no crash upload.
8. **Credentials are never stored in plain text** (Windows Credential Manager / DPAPI), never logged, never shown in full.
9. **With a proxy configured there is no silent direct fallback.**
10. **Existing Windows security software is respected.** No attempts to bypass antivirus, Controlled Folder Access, UAC or file locks.

## Threats considered

| Threat | Response |
|---|---|
| Recursive delete escapes through a junction (e.g. into a user profile) | links never followed (rule 3); plan lists links; loop guard |
| Copy over a newer file by mistake | conflict shown with dates and sizes; default is *ask* |
| Crash or power loss during move | copy-verify-delete order (rule 4) + journal (rule 5) |
| **Spoofed file names**: right-to-left override (`U+202E`) making `exe.txt` look like `txt.exe`, look-alike Unicode, trailing spaces | such characters are made visible in the list and in confirmations |
| Names Windows normally refuses (`CON`, `NUL`, trailing dot) | handled via long-path API, flagged in the plan |
| Alternate data streams hiding content | shown in properties; preserved on copy |
| Archive with `../` paths (zip slip) – milestone 4 | every entry path is checked to stay inside the target folder before anything is written |
| Malicious remote server – milestone 5 | host key pinning for SFTP (ask on first use, refuse on change); TLS verified for FTPS/WebDAV, no "ignore certificate" default |
| Running a file the user only meant to select | Enter on a program asks *Run this program?* (can be turned off by the user); programs are started through Windows (`ShellExecuteEx`), so SmartScreen and Mark-of-the-Web warnings still apply |

## Dependencies

Every dependency is checked for licence (GPLv3-compatible), maintenance and what it pulls in, and recorded in docs/RESEARCH.md before it is added. Milestones 1–3 use only the Go standard library and `golang.org/x/sys`.

## Reporting a problem

Open an issue on GitHub. For anything that could cause data loss, say so in the title.
