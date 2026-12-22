# CLUCKLINK – Stage A: discovery findings and protocol proposal

Status: **research and proposal only – no code yet.** Owner brief:
"CLUCKLINK – CLUCKIFY Integration & Connection Manager" (2026-12-22).
Every statement below is marked *verified (code read)*, *assumption* or
*proposal*.

## 1. What exists today (verified by reading both repositories)

CLUCKIFY has two processes, and the information the brief wants is split
between them:

| Information | Where it lives | Reachable for CluckingFiles today? |
|---|---|---|
| Endpoints: id, name, listen address, enabled, profile | `Cluckify.exe` (runs CLUCKPROXY) – `config.Endpoint`, stored in `%APPDATA%\Cluckify\config.json` | **No IPC.** Only by reading the config file |
| Protocols per endpoint | CLUCKPROXY speaks HTTP, HTTPS CONNECT **and** SOCKS5 on the same port | Implicit – the same for every endpoint |
| VPN adapter binding, kill switch (enabled + adapter), DenyDirect | per profile (`config.Profile`) | config file only; *live* state (adapter up, kill switch tripped) only inside Cluckify.exe |
| DNS: system / DoH preset / custom URL, AllowFallback | per profile (`config.DNSConfig`) | config file only |
| Upstream proxy: type, address, username, **password (DPAPI)** | per profile | config file – the password field must never be read or shown |
| Filtering profile, lists, rules, CLUCKGUARD | per profile | config file only |
| Connection statistics | in memory in Cluckify.exe | **No** |
| WFP state, program blocks and **program→endpoint bindings** (`app-bind`), canary, tamper/loss warnings | `cluckify-svc` (service) | **Yes** – the pipe `\\.\pipe\cluckify-svc` (`status`, read-only for normal users). CluckingFiles already uses it for the lamp |

So: the service knows *which program is bound to which port*; the user
program knows *what that port does*. Neither offers "list my endpoints"
over IPC.

## 2. Gaps and an important finding

1. **No endpoint discovery IPC** – needs a protocol extension in CLUCKIFY
   (section 3). Reading `config.json` would only show what is *configured*,
   not what is *running*, and would couple CluckingFiles to a file format
   that is not an interface.
2. **"Verified" needs live state** (endpoint listening, adapter up, kill
   switch not tripped). Only Cluckify.exe has it.
3. **Today's SSH buttons use Windows' `ssh.exe`, which cannot speak SOCKS5
   or HTTP CONNECT by itself** (it would need a `ProxyCommand` helper such as
   `nc`/`connect`, which Windows does not ship). Consequence – and a trap:
   if CLUCKIFY *binds* `ssh.exe` to an endpoint, ssh.exe may then only reach
   127.0.0.1:<port> and **its connections to the servers are blocked**, not
   proxied. Fail-closed, so safe, but it will look broken. Real proxied SSH
   needs CLUCKTERM's own SSH client (Stage D) or a GPL-compatible helper –
   decided then, not now.
4. CLUCKPROXY's per-endpoint DNS applies to names the *proxy* resolves.
   With SOCKS5 the client must send the host name (ATYP 3), not an IP, or
   the client's own DNS is used. Stage C must enforce "remote DNS".

## 3. Proposal: CLUCKLINK v1 (read-only, versioned)

*Proposal – to be implemented in CLUCKIFY only after 0.3.0 stable, with
the owner's approval.*

- **Server:** `Cluckify.exe` (where CLUCKPROXY runs), not the service.
- **Pipe:** `\\.\pipe\clucklink-<user SID>`; DACL: the current user and
  SYSTEM only; `PIPE_REJECT_REMOTE_CLIENTS`. Same framing as cluckify-svc:
  one JSON object per line, request ≤ 4 KiB, response ≤ 1 MiB, 5 s timeout.
- **Client checks:** `GetNamedPipeServerProcessId` → the server process runs
  as the same user and its image is named `Cluckify.exe`; malformed,
  oversized or unknown-version answers are rejected.
- **Requests:** `{"v":1,"op":"hello"}` → `{"v":1,"app":"CLUCKIFY","version":"…","caps":["endpoints","stats"]}`;
  `{"v":1,"op":"endpoints"}` → list below. Nothing else. No request can
  change anything; creating endpoints or rules stays inside CLUCKIFY's own
  UI with its own approval.
- **Endpoint object (no secrets, ever):**

```json
{ "id": "ep-default", "name": "VPN", "listen": "127.0.0.1:3687",
  "enabled": true, "listening": true, "protocols": ["http-connect", "socks5"],
  "profile": "VPN only",
  "adapter": { "name": "ProtonVPN", "up": true },
  "killSwitch": { "enabled": true, "tripped": false },
  "denyDirect": true,
  "dns": { "mode": "doh", "provider": "quad9" , "fallback": false },
  "upstream": { "type": "", "configured": false },
  "stats": { "open": 3, "allowed": 120, "blocked": 4 },
  "warnings": [] }
```

  Never sent: upstream address/user/password, DoH bootstrap secrets, rules,
  destinations, logs.
- **Status words** (the brief's distinction), computed by the client:
  `configured` (in the list, not listening) · `available` (listening) ·
  `verified` (listening, and if a VPN adapter is bound: up and kill switch
  armed and not tripped) · `degraded` (listening, but a warning) ·
  `unavailable` (not listening / CLUCKIFY not running).
  "Verified" here means *CLUCKIFY reports* it – it is not OS-level
  enforcement. That only exists for programs CLUCKIFY binds through WFP,
  which the service pipe already reports; the UI shows both, separately.
- **Compatibility:** unknown fields ignored; unknown `v` rejected; `caps`
  lets MANTRA, CluckNS, CLUCKBOX etc. use only what they understand.
  Every app stays usable without CLUCKIFY.

## 4. Stages mapped to CluckingFiles' roadmap

| Brief stage | Where | Needs |
|---|---|---|
| A – Discovery | this document | done when the owner has read it |
| B – Connection Manager | CluckingFiles: Network → CLUCKIFY → Connection Manager; routing profiles (Direct / CLUCKIFY endpoint id / manual HTTP CONNECT / manual SOCKS5; Require proxy; global → per-protocol → per-server) | CLUCKLINK v1 for discovery; manual endpoints can come first |
| C – Shared connection engine | CluckingFiles `internal/netroute`: dial with cancel, timeouts, SOCKS5 with remote DNS, CONNECT, no fallback | this is network code → **M5** per AGENTS.md |
| D – CLUCKTERM | built-in SSH terminal (key/password via Credential Manager, host-key check, no auto-run commands) | M5; SSH library to be researched (GPL-compatible) |
| E – File transfers | SFTP/FTP(S)/WebDAV on the engine | M5b–M5f, already in TRANSFER_PLAN.md |
| F – Standard | protocol doc moved to CLUCKIFY's repo as the reference | after v1 has run for a while |

## 5. Decisions for the owner

1. CLUCKLINK pipe in `Cluckify.exe` **after 0.3.0 stable** (proposal), not
   during the rc week.
2. Until then, the Connection Manager (Stage B) can start with manually
   entered endpoints and routing profiles – no discovery, honestly labelled
   "configured, not verified".
3. CLUCKTERM / proxied SSH waits for M5; today's ssh.exe buttons stay
   direct and should **not** be bound in CLUCKIFY (section 2.3).
