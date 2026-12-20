<p align="center">
  <img src="https://img.shields.io/github/v/release/javimosch/remotecmd-cli" alt="Release">
  <img src="https://img.shields.io/badge/language-Go-00ADD8" alt="Go">
  <img src="https://img.shields.io/badge/license-MIT-green" alt="License">
  <img src="https://img.shields.io/github/stars/javimosch/remotecmd-cli?style=social" alt="Stars">
</p>

<h1 align="center">remotecmd-cli — Remote execution for your entire fleet</h1>

<p align="center">
  <b>One binary. Zero open ports. JSON output. Speaks MCP.</b><br>
  Execute commands on 1 or 100 machines with a single command.<br>
  Built for AI agents — an MCP server, structured JSON, deterministic timeouts.
</p>

> WebSocket relay + token auth. NAT-proof. Agent-friendly.

<p align="center">
  <a href="https://rcmd.intrane.fr"><b>☁️ Hosted relay — €5/mo, unlimited targets</b></a>
</p>

## Quick start

```bash
# On a VPS — start a relay (one time)
remotecmd-cli relay daemon start --port 3032 -daemon

# On any target machine — connect to the relay
remotecmd-cli pair listen --name myserver
# Paste the one-liner on the target. Done.

# From anywhere — execute commands
remotecmd-cli --target myserver --cmd 'uptime'

# JSON output, zero parsing
# {"ok":true,"stdout":"myserver\n","exit_code":0,"duration_ms":8}
```

**Install:** `curl -sSL https://github.com/javimosch/remotecmd-cli/releases/latest/download/remotecmd-cli-linux-amd64 -o /usr/local/bin/remotecmd-cli && chmod +x /usr/local/bin/remotecmd-cli`

## MCP: let an AI agent drive it

`rcmd mcp` runs a stdio MCP server exposing four tools — `rcmd_list_targets`,
`rcmd_exec`, `rcmd_cp`, `rcmd_health` — so an agent can operate your machines
through the same relay you use, with no SSH and no inbound ports.

```json
{ "mcpServers": { "rcmd": { "command": "remotecmd-cli", "args": ["mcp"] } } }
```

It speaks the MCP [2026-07-28 revision](https://modelcontextprotocol.io/specification/2026-07-28/changelog)
— stateless, `server/discover`, per-request `_meta` — and still answers the
older `initialize` handshake, so clients that have not migrated keep working.

**On credentials:** this repo gives an agent the same token you hold, which
reaches every target that token reaches, with no expiry. That is fine on a
machine you trust and for a fleet you own. If you want to hand an agent a
credential that is scoped to named machines, expires on its own, can be
read-only, and leaves an audit trail you can read, that is what the
[hosted relay](https://rcmd.intrane.fr) adds — `rcmd agent-token --targets web1
--expires 4h` and a revoke command. Self-hosting stays free and unlimited.

## Why not SSH?

SSH needs open ports, key management, VPN for NAT, and its output is text — AI agents can't parse it reliably. remotecmd uses a WebSocket relay: daemons connect *out* (no inbound ports), the relay routes commands by name + token, and every command returns structured JSON.

---

## How it works

```
Client ──ws──► Relay Hub ◄──ws── Target Daemon
```

1. Run a relay on any VPS (one `daemon start` command)
2. Daemons on your servers connect *out* to the relay
3. Clients send commands to the relay → relay routes to the target
4. Result comes back as JSON — always structured, never text to parse

- **Zero inbound ports** — daemons connect out. No firewall rules.
- **Token auth** — auto-generated per target. No SSH keys.
- **Agent-first** — every command returns `{"stdout":"...","exit_code":0}`
- **NAT-proof** — works from anywhere (Tailscale, corporate proxy, 4G)

---

## Install

```bash
# Linux/amd64
curl -sSL https://github.com/javimosch/remotecmd-cli/releases/latest/download/remotecmd-cli-linux-amd64 \
  -o ~/.local/bin/remotecmd-cli && chmod +x ~/.local/bin/remotecmd-cli

# Linux/arm64
curl -sSL https://github.com/javimosch/remotecmd-cli/releases/latest/download/remotecmd-cli-linux-arm64 \
  -o ~/.local/bin/remotecmd-cli && chmod +x ~/.local/bin/remotecmd-cli

# macOS (Apple Silicon)
curl -sSL https://github.com/javimosch/remotecmd-cli/releases/latest/download/remotecmd-cli-darwin-arm64 \
  -o /usr/local/bin/remotecmd-cli && chmod +x /usr/local/bin/remotecmd-cli
```

**Windows** (PowerShell):

```powershell
Invoke-WebRequest -Uri "https://github.com/javimosch/remotecmd-cli/releases/latest/download/remotecmd-cli-windows-amd64.exe" `
  -OutFile "$env:USERPROFILE\remotecmd-cli.exe"
```

Or build from source:

```bash
git clone https://github.com/javimosch/remotecmd-cli.git
cd remotecmd-cli && go build -o remotecmd-cli .
```

### Convenience aliases

```bash
remotecmd-cli alias install
# Installs: rc (full CLI), rcx (execute, incl. --targets/--group),
#           rcl (list + health), rcs (daemon status), rcc (copy),
#           rcg (groups), rcd (daemon mgmt), rcr (relay mgmt)
```

---

## Quick Start

### Step 1 — Start a relay

On any VPS or machine reachable by both sides:

```bash
remotecmd-cli relay daemon start --port 3032 -daemon
```

### Step 2 — Add a target machine

**Option A: Pair (easiest — send one line to any machine)**

```bash
remotecmd-cli set-relay --url http://<relay-host>:3032 --name myclient
remotecmd-cli pair listen --name myserver
```

It prints a one-liner. Send it to the remote machine — they paste it:

```
curl -sSL https://raw.githubusercontent.com/javimosch/remotecmd-cli/master/install.sh \
  | sh -s -- --relay http://<relay-host>:3032 --code a1b2c3d4
```

**Option B: Manual (if you already have shell access)**

```bash
# On the target:
remotecmd-cli set-relay --url http://<relay-host>:3032 --name myserver
remotecmd-cli daemon start -daemon
# copy the printed token

# On your client:
remotecmd-cli set-relay --url http://<relay-host>:3032 --name myclient
remotecmd-cli add-target --name myserver --token <token>
```

### Step 3 — Execute commands

```bash
# Single target (legacy syntax)
remotecmd-cli --target myserver --cmd 'df -h'

# Single target (new syntax)
remotecmd-cli exec --target myserver --cmd 'hostname'

# Streaming mode
remotecmd-cli exec --target myserver --cmd 'journalctl -f' --stream --timeout 60

# With aliases
rcx myserver 'uptime'
rcx myserver 'docker ps' 15
```

---

## Command exit status

By default a completed command can leave the CLI exit status at zero even when the
remote process fails. For scripts, use `--propagate-exit` with either single-target
syntax, including `--stream`. The CLI prints the result before exiting with the
remote status (0–255). A failed reply without a usable process status returns 1.
Local configuration and relay errors keep their existing exit codes.

For multiple targets, `--propagate-exit` returns 1 if any target fails or is missing,
in both JSON and table mode. Check each result for the individual code.

In buffered command replies, `ok: true` means the daemon returned a result.
A successful command also needs `exit_code: 0`. The CLI includes zero explicitly
even when reading an older reply. Streamed commands report the code in the
`complete` event. A failure to start a command may have no process status.

## Multi-Target Execution

This is where remotecmd-cli really shines. Run commands across your fleet in one shot.

### By comma-separated targets

```bash
remotecmd-cli exec --targets web1,web2,db1 --cmd 'uptime'
```

### By named group

```bash
# Create groups
remotecmd-cli group create prod-web --targets web1,web2,web3
remotecmd-cli group create prod-db --targets db1,db2

# Execute on a group
remotecmd-cli exec --group prod-web --cmd 'systemctl reload nginx'

# Execute on all prod machines (target can be in multiple groups)
remotecmd-cli exec --targets web1,web2,db1,db2 --cmd 'date'
```

### Output formats

**Table (default, for humans):**

```
$ remotecmd-cli exec --targets web1,db1 --cmd 'hostname' --format table
TARGET               | STATUS | OUTPUT/ERROR
---------------------|--------|----------------------------------------
web1                 | OK     | web1.example.com
db1                  | OK     | db1.internal
```

**JSON (for agents and scripts):**

```json
{
  "type": "multi_result",
  "results": {
    "web1": {"ok": true, "stdout": "web1.example.com", "exit_code": 0, "duration_ms": 5},
    "db1":  {"ok": true, "stdout": "db1.internal", "exit_code": 0, "duration_ms": 4}
  }
}
```

### Group management

```bash
remotecmd-cli group create --name <n> --targets <t1,t2,...>    # Create group
remotecmd-cli group add --name <n> --targets <t1,t2,...>       # Add targets to group
remotecmd-cli group remove --name <n> --targets <t1,t2,...>    # Remove targets from group
remotecmd-cli group delete --name <n>                          # Delete group
remotecmd-cli group list                                        # List all groups
remotecmd-cli list-targets                                      # List targets + groups
```

---

## File Transfer

Copy files and directories to remote targets:

```bash
# Single file
remotecmd-cli cp --target myserver --src ./config.yaml --dst /etc/app/config.yaml

# Directory (auto-detected, uses tar archive + base64)
remotecmd-cli cp --target myserver --src ./dist --dst /var/www/app

# With streaming progress
remotecmd-cli cp --target myserver --src ./large-file --dst /tmp/large-file --stream

# Using the rcc alias
rcc myserver ~/.ssh/config ~/.ssh/config
rcc myserver /app/dist /app/dist --stream
```

---

## Pairing Flow

The `pair` command is the fastest way to add a machine you don't yet have shell access to:

```
You (client)                      Remote machine
─────────────────                 ─────────────────────────────────────
remotecmd-cli pair                (receives one-liner from you)
  listen --name vps1
     │                             curl ... | sh -s -- --relay ... --code abc123
     │ registers code "abc123"              │
     │ on relay                             │ installs binary
     │                                      │ sets relay config
     │                                      │ saves pair code
     │                                      │ starts daemon
     │                                      │
     │◄──────── pair message ──────────────┘
     │          (code + token + hostname)
     │
  adds target "vps1"
  prints: Peer connected!
```

- Pair codes are **one-time use**
- Daemon auto-starts on boot via systemd user service (falls back to nohup)

### Windows targets

Windows 10/11 is supported. The daemon runs `cmd /c` for command execution (not `sh -c`), so use Windows command syntax:

```cmd
:: On the Windows target:
remotecmd-cli.exe set-relay --url http://<relay-host>:3032 --name win-pc
remotecmd-cli.exe daemon start

:: From your client:
rcx win-pc "hostname"
rcx win-pc "whoami"
rcx win-pc "ver"
```

**Boot persistence** — install a scheduled task that starts the daemon at system boot as SYSTEM:

```cmd
:: If the config was created by a regular user, point SYSTEM to it:
set RCMD_CONFIG_DIR=%USERPROFILE%\.remotecmd
remotecmd-cli.exe daemon schtasks install
```

This creates a Windows scheduled task (`remotecmd-daemon`) that:
- Starts at system boot (no login required)
- Runs as SYSTEM (survives user logoff)
- No battery restrictions, no 72h time limit
- Embeds `RCMD_CONFIG_DIR` in the wrapper so SYSTEM finds the config

Remove with `remotecmd-cli.exe daemon schtasks remove`.

---

## Streaming

Without `--stream`, output is buffered and returned as JSON after the command exits.

With `--stream`, stdout and stderr are forwarded **line by line** in real time:

```bash
# Watch a build in real time
remotecmd-cli exec --target myserver --cmd 'make all' --stream --timeout 300

# Follow logs
remotecmd-cli exec --target myserver --cmd 'journalctl -f -u nginx' --stream --timeout 3600
```

**JSONL Streaming (for agents):**

```bash
rcx myserver 'long-cmd' --stream
# Output: {"event":"chunk","data":{"stream":"stdout","data":"line"}}
#         {"event":"complete","data":{"ok":true,"exit_code":0,"duration":123}}
```

---

## Commands Reference

```
EXECUTE (single):
  remotecmd-cli --target <n> --cmd <cmd> [--timeout <s>] [--stream]    Legacy syntax
  remotecmd-cli exec --target <n> --cmd <cmd> [--timeout <s>] [--stream]  New syntax

EXECUTE (multi-target):
  remotecmd-cli exec --targets <t1,t2,...> --cmd <cmd> [--timeout <s>] [--format json|table]
  remotecmd-cli exec --group <name> --cmd <cmd> [--timeout <s>] [--format json|table]

FILE TRANSFER:
  remotecmd-cli cp --target <n> --src <path> --dst <path> [--stream]

GROUPS:
  remotecmd-cli group create --name <n> --targets <t1,t2,...>
  remotecmd-cli group add --name <n> --targets <t1,t2,...>
  remotecmd-cli group remove --name <n> --targets <t1,t2,...>
  remotecmd-cli group delete --name <n>
  remotecmd-cli group list

PAIRING:
  remotecmd-cli pair listen [--name <n>] [--timeout <s>] [--code <c>]
  remotecmd-cli pair accept --code <c>

CONFIGURATION:
  remotecmd-cli set-relay --url <u> --name <n>
  remotecmd-cli add-target --name <n> --token <t>
  remotecmd-cli remove-target --name <n>
  remotecmd-cli list-targets [--refresh] [--json] [--no-health]

ALIASES:
  remotecmd-cli alias install       Install rc / rcx / rcl / rcs / rcc / rcg / rcd / rcr
  remotecmd-cli alias uninstall     Remove installed aliases

RELAY:
  remotecmd-cli relay daemon start [--port 3032] [-daemon]
  remotecmd-cli relay daemon stop
  remotecmd-cli relay daemon status

DAEMON:
  remotecmd-cli daemon start [-daemon]
  remotecmd-cli daemon stop
  remotecmd-cli daemon status
```

### Convenience aliases

| Alias | Equivalent | Description |
|-------|-----------|-------------|
| `rc` | `remotecmd-cli` | Full CLI shortcut |
| `rcx <target> <cmd> [--stream] [timeout]` | `exec --target <t> --cmd <c>` | Execute on one target (default 10s) |
| `rcx --targets <t1,t2> <cmd> [timeout]` | `exec --targets <list> --cmd <c>` | Execute across many targets (table) |
| `rcx --group <name> <cmd> [timeout]` | `exec --group <g> --cmd <c>` | Execute across a group (table) |
| `rcl [--refresh] [--json] [--no-health]` | `list-targets` | List targets with health (auto-probes stale nodes >1h) |
| `rcs <target>` | `exec --target <t> --cmd 'status check'` | Check daemon status via PID file |
| `rcc <target> <src> <dst> [--stream]` | `cp --target <t> --src <s> --dst <d>` | Copy files/directories |
| `rcg list\|create\|add\|remove\|delete` | `group <sub>` | Manage target groups |
| `rcd start\|stop\|status\|systemd` | `daemon <sub>` | Manage the local daemon |
| `rcr start\|stop\|status\|systemd` | `relay daemon <sub>` | Manage the local relay hub |

---

## Output Format

**Single-target (buffered):**

```json
{
  "ok": true,
  "stdout": "myserver\n",
  "stderr": "",
  "exit_code": 0,
  "duration_ms": 8
}
```

**Multi-target (JSON):**

```json
{
  "type": "multi_result",
  "results": {
    "web1": {"ok": true, "stdout": "OK", "exit_code": 0, "duration_ms": 5},
    "web2": {"ok": false, "error": "target not connected"}
  }
}
```

---

## Architecture

```
┌────────────┐   WebSocket   ┌─────────────┐   WebSocket   ┌──────────────────┐
│   Client   │──────────────►│  Relay Hub  │◄──────────────│  Target Daemon 1 │
│ (one-shot)  │              │  (always on)│              │  (persistent bg) │
└────────────┘               │              │              └──────────────────┘
                             │              │              ┌──────────────────┐
                             │              │◄──────────────│  Target Daemon 2 │
                             │              │              └──────────────────┘
                             │              │              ┌──────────────────┐
                             │              │◄──────────────│  Target Daemon N │
                             │              │              └──────────────────┘
                             └─────────────┘
                                    │
                         routes by target name
                         + token verification
                         + multi-target fan-out
```

**Relay** — stateless hub. Routes single commands by target name. For multi-target, fans out to N daemons, collects results, and returns an aggregated response.

**Daemon** — runs on each target. Connects out to relay (no inbound ports). Forks a shell on command, returns structured JSON.

**Client** — one-shot WebSocket connection. Sends command, waits for result.

---

## Use Cases

| Scenario | Command |
|----------|---------|
| Quick health check | `rcx myserver 'uptime && df -h'` |
| See which remotes are down | `rcl` (auto-probes stale nodes >1h; `rcl --refresh` to force) |
| Fleet health check | `remotecmd-cli exec --group all --cmd 'uptime' --format table` |
| Rolling restart | `remotecmd-cli exec --group web --cmd 'systemctl restart nginx'` |
| Deploy to remote | `remotecmd-cli exec --target app1 --cmd 'cd /app && git pull && pm2 restart all' 60` |
| Stream build logs | `remotecmd-cli exec --target build --cmd 'make' --stream --timeout 300` |
| Follow app logs | `remotecmd-cli exec --target prod --cmd 'tail -f /var/log/app.log' --stream` |
| Copy config to all | `for t in web1 web2 web3; do rcc "$t" ./app.conf /etc/app/app.conf; done` |
| Add friend's machine | `remotecmd-cli pair listen --name friend` → share one-liner |

---

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| `target not connected` | Daemon not running or wrong relay URL | Check `daemon status` on target; verify relay URL matches |
| `pair code not found` | Code already used or listener timed out | Run `pair listen` again for a fresh code |
| `curl: (23) Failure writing output` | Binary busy (systemd running it) | install.sh stops service first; re-run one-liner |
| Token mismatch | Target re-started with new token | Re-add target: `add-target --name <n> --token <new>` |
| Streaming stops early | Default timeout hit | Add `--timeout <seconds>` |
| Group target not resolved | Target not in config | Add target first with `add-target`, then add to group |

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go — single static binary, no runtime deps |
| Transport | WebSocket (`gorilla/websocket`) |
| Auth | Token per target (auto-generated) |
| Persistence | `~/.remotecmd/config.json` |
| Daemon | systemd (Linux), schtasks (Windows), PID file + nohup (fallback) |
| Streaming | `StdoutPipe` + `bufio.Scanner`, line-by-line forwarding |
| Multi-target | Relay-level fan-out with result aggregation |
| Releases | GitHub Actions → multi-arch binaries (linux/darwin/windows, amd64/arm64) |

---

## Roadmap

See [docs/vision.md](docs/vision.md) for the full vision and roadmap.

Recent milestones:
- **v2.4**: Relay shared-secret auth, TLS support, static Alpine binaries, file transfer, tunneling
- **v2.5**: Windows 10/11 support (cmd.exe execution, schtasks persistence, RCMD_CONFIG_DIR), detached background process, reliable PID checks

Upcoming:
- Shared core library extraction (cloud + self-hosted from one codebase)
- Machin/MFL lightweight client for constrained targets

---

## License

MIT — [Javier Leandro Arancibia](https://github.com/javimosch)

## Support

[![Support me on Ko-fi](https://storage.ko-fi.com/cdn/brandasset/v2/support_me_on_kofi_badge_beige.png)](https://ko-fi.com/javimosch)


## Admitting new nodes on a relay that has a secret

A relay started with `RELAY_SECRET` refuses nodes that do not present the secret, except:

| way in | set with | scope |
|---|---|---|
| exempt name | `RELAY_SECRET_EXEMPT` at start, or `relay add-exempt <name>` / `remove-exempt` / `list-exempt` (a file re-read on change: **no restart**) | the name alone |
| known node | automatic: the first time a node joins with an activation key the relay stores `name -> sha256(token)` in `known-nodes.json`; `relay list-nodes`, `relay forget-node <name>` | name + token |
| activation key | `relay add-key <key>` / `remove-key` (hot-reloaded); the node sends it in its register message (saved by `pair accept --activation-key`, or `install.sh --activation-key`) | any new name |

Nothing here lets an unauthenticated connection act as a client (execute, file transfer, tunnels, `pair_listen`). Before this, an activation key was only read in the pair message, which a
node could only send after registering, which the secret refused: a new node could not pair on a relay with a secret, and adding an exempt name needed a relay restart.
