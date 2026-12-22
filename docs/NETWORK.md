# What CluckingFiles uses on the network – for CLUCKIFY rules

Kept up to date with every release, so CLUCKIFY can be set up before a
feature arrives. "None" is a promise checked by CLUCKIFY, not just a claim:
on 2026-12-22 the owner locked `CluckingFiles.exe` to 127.0.0.1:3688 and
CLUCKIFY saw no connections at all.

## Now (0.1.0-alpha.22)

| Program | Direction | Where to | Port | Why |
|---|---|---|---|---|
| `CluckingFiles.exe` | – | **nothing** | – | No network code before M5. |
| `CluckingFiles.exe` | local pipe | `\\.\pipe\cluckify-svc` | – | Read-only CLUCKIFY status for the lamp. A named pipe on this PC, not a network port. |
| `C:\Windows\System32\OpenSSH\ssh.exe` | outgoing TCP | your own servers (SSH bookmarks) | 22, or the port you saved | Shift+F9 starts **Windows' own** ssh.exe. It is its own program, so it needs its own CLUCKIFY rule – a lock on CluckingFiles.exe does not cover it, and does not stop it. |

Note: do **not** *bind* ssh.exe to a CLUCKIFY endpoint – ssh.exe cannot speak SOCKS5/HTTP CONNECT, so a binding blocks it instead of proxying it (docs/CLUCKLINK.md §2.3).

Tip for CLUCKIFY: allow `ssh.exe` only to the two Kimsufi addresses on the
SSH port, and keep CluckingFiles.exe strictly locked (it needs nothing).

## Planned (M5 – not built yet)

| Feature | Port (default) | Notes |
|---|---|---|
| SFTP pane | TCP 22 (or custom) | From CluckingFiles.exe itself. Host keys checked (known_hosts), never silently accepted. |
| FTP / FTPS explicit | TCP 21 + passive data ports from the server | Plain FTP only after a clear warning. |
| FTPS implicit | TCP 990 + passive data ports | |
| WebDAV | TCP 443 (HTTPS) | |
| Through CLUCKIFY | SOCKS5 on 127.0.0.1:<port> | Per server profile; if the proxy is down the transfer stops – no direct fallback. |
| Server→server ("FXP spirit") | none from the PC | rsync/scp run **on server A** over SSH; data goes A→B directly. |

When M5 lands this table moves to "Now", with the exact behaviour verified.
