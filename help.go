package main

import "fmt"

func printHelp() {
	fmt.Printf(`remotecmd-cli — remote command execution via WebSocket relay

EXECUTE (single target):
  remotecmd-cli --target <name> --cmd <command> [--timeout <s>] [--stream]    Single target (legacy)
  remotecmd-cli exec --target <name> --cmd <command> [--timeout <s>] [--stream]  Single target (new)

EXECUTE (multi-target):
  remotecmd-cli exec --targets <t1,t2,...> --cmd <command> [--timeout <s>] [--format json|table]
  remotecmd-cli exec --group <name> --cmd <command> [--timeout <s>] [--format json|table]

  --propagate-exit  Exit with the remote status, or 1 if any of multiple targets failed.

FILE TRANSFER:
  remotecmd-cli cp --target <name> --src <path> --dst <path>  Copy file or directory to remote target

TUNNEL (port forwarding):
  remotecmd-cli tunnel --target <name> --local <port> --remote <host:port> [-daemon]  Start a tunnel
  remotecmd-cli tunnel start --target <name> --local <port> --remote <host:port>      Start a tunnel
  remotecmd-cli tunnel stop  --target <name> --local <port>                            Stop a background tunnel
  remotecmd-cli tunnel status                                                          List running background tunnels

TARGET CONFIGURATION:
  remotecmd-cli add-target --name <n> --token <t>    Add a known target
  remotecmd-cli remove-target --name <n>              Remove a target
  remotecmd-cli list-targets [--refresh] [--json] [--no-health]
                                                     List targets with health (auto-probes stale nodes >1h)
  remotecmd-cli set-relay --url <u> --name <n>        Configure relay connection

GROUP MANAGEMENT:
  remotecmd-cli group create --name <n> --targets <t1,t2,...>  Create a target group
  remotecmd-cli group add --name <n> --targets <t1,t2,...>     Add targets to a group
  remotecmd-cli group remove --name <n> --targets <t1,t2,...>  Remove targets from a group
  remotecmd-cli group delete --name <n>                        Delete a group
  remotecmd-cli group list                                     List all groups

ALIAS:
  remotecmd-cli alias install                         Install convenience aliases (rc, rcx, rcl, rcs, rcc, rcg, rcd, rcr)
  remotecmd-cli alias uninstall                       Remove installed aliases

  rc  - remotecmd-cli (full access)
  rcx - execute: rcx <target> <cmd> [--stream] [timeout] | rcx --targets <list> <cmd> | rcx --group <g> <cmd>
  rcl - list targets with health: rcl [--refresh] [--json] [--no-health]
  rcs - check daemon status on target
  rcc - copy files/dirs: rcc <target> <src> <dst> [--stream]
  rcg - group mgmt: rcg list|create|add|remove|delete
  rcd - daemon mgmt: rcd start|stop|status|systemd|schtasks
  rcr - relay mgmt:  rcr start|stop|status|systemd

RELAY (run on relay hub machine):
  remotecmd-cli relay daemon start [--port 3032] [--host <addr>]  Start relay hub (foreground)
  remotecmd-cli relay daemon start --port 3032 -daemon  Start relay hub (background)
  remotecmd-cli relay daemon stop                    Stop relay hub
  remotecmd-cli relay daemon status                  Check relay hub status
  remotecmd-cli relay add-key <key>                  Add activation key (hot-reloaded)
  remotecmd-cli relay remove-key <key>               Remove activation key
  remotecmd-cli relay list-keys                      List activation keys (masked)

DAEMON (run on target machine):
  remotecmd-cli daemon start [--token <t>] [--name <n>]  Start target daemon (foreground)
  remotecmd-cli daemon start --token <t> -daemon          Start target daemon (background)
  remotecmd-cli daemon stop [--name <n>]                 Stop target daemon
  remotecmd-cli daemon status [--name <n>] [--json]      Check target daemon status (--json: exit 3 if stopped)
  remotecmd-cli daemon update [--check] [--force]        Update the running daemon's binary and restart it in place
  remotecmd-cli daemon %s install|remove             Install/remove persistent service

PERSISTENT CLIENT:
  remotecmd-cli client                                Interactive session (one JSON command per line)
  echo '{"target":"<n>","cmd":"<cmd>"}' | remotecmd-cli client    Batch mode via stdin

PAIRING:
  remotecmd-cli pair listen [--name <n>] [--timeout <s>] [--code <c>] [--require-activation-key]  Wait for peer; prints one-liner
  remotecmd-cli pair accept --code <c> [--activation-key <key>]                                     Accept a pair code
  remotecmd-cli pair disconnect --target <name>                                                      Disconnect a paired target (kill switch)

SIDECAR ACTIVATION:
  remotecmd-cli sidecar activate --url <u> --relay <r> --code <c> [--activation-key <k>] [--name <n>]  Activate a sidecar in a remote container

MCP SERVER (AI agent integration):
  remotecmd-cli mcp                                  Start MCP server (stdio mode for AI agents)

AGENTS:
  remotecmd-cli guide [--human]   Mental model, loop, gotchas (JSON; --human for markdown)
  remotecmd-cli help-json         Machine-readable command catalog
  Errors are JSON on stderr when stderr is not a terminal (RCMD_ERROR_FORMAT=json|text).

OTHER:
  remotecmd-cli version    Show version [--json]
  remotecmd-cli update     Self-update to latest release [--check] [--force]
  remotecmd-cli help       Show this help`, persistenceSubcommandName())
}

func printRelayHelp() {
	fmt.Fprintln(helpWriter(), `Usage: remotecmd-cli relay <command>

Commands:
  daemon       Manage relay daemon (start/stop/status)
  add-key <k>  Add an activation key (hot-reloaded, no restart needed)
  remove-key <k>  Remove an activation key
  list-keys    List configured activation keys (masked)
  add-exempt <name>     Let a node name register without the relay secret (hot-reloaded, no restart)
  remove-exempt <name>  Remove such a name (names from RELAY_SECRET_EXEMPT stay until restart)
  list-exempt           List the exempt names in the file
  list-nodes            List the nodes admitted with an activation key
  forget-node <name>    Revoke a node admitted with an activation key`)
}

func printRelayDaemonHelp() {
	fmt.Fprintln(helpWriter(), `Usage: remotecmd-cli relay daemon <command>

Commands:
  start [--port <n>] [--host <addr>] [-daemon] [--tls-cert <file>] [--tls-key <file>]  Start relay hub
  stop                                                                                  Stop relay hub
  status [--json]                                                                       Check relay hub status
  update [--check] [--force]                                                            Update the running relay's binary and restart it in place
  systemd install|remove                                                                Install/remove systemd service`)
}

func printDaemonHelp() {
	fmt.Fprintf(helpWriter(), `Usage: remotecmd-cli daemon <command>

Commands:
  start [--token <t>] [--name <n>] [-daemon]   Start target daemon (--name: extra instance)
  stop [--name <n>]                            Stop target daemon
  status [--name <n>] [--json]                 Check target daemon status
  update [--name <n>] [--pid <n>] [--check] [--force]  Update the running daemon's binary, restart in place
  %s install|remove             Install/remove persistent service
`, persistenceSubcommandName())
}

func printGroupHelp() {
	fmt.Fprintln(helpWriter(), `Usage: remotecmd-cli group <command>

Commands:
  create --name <n> --targets <t1,t2,...>   Create a target group
  delete --name <n>                          Delete a group
  add --name <n> --targets <t1,t2,...>       Add targets to a group
  remove --name <n> --targets <t1,t2,...>    Remove targets from a group
  list                                        List all groups`)
}
