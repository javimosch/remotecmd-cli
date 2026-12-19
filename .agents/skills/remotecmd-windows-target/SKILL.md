---
name: remotecmd-windows-target
description: Pair or onboard a Windows 10/11 machine as a remotecmd target using a secure operator handoff. Covers activation-key pairing, pinned and checksum-verified PowerShell bootstrap, SYSTEM scheduled-task persistence, private hart.intrane.fr handoff pages with Markdown fallback, verification, and credential cleanup. Use when asked to add, pair, join, or onboard a Windows node, or to produce a PowerShell command/handoff for one.
---

# Windows target pairing

Use this workflow when somebody can open PowerShell on a Windows machine, but you do not already have shell/SSH access to it. The output is a short-lived operator handoff containing one copy-pasteable PowerShell command.

## Inputs to establish first

- target alias to use in remotecmd (`<TARGET_NAME>`)
- relay URL(s), preferably both Tailscale/private and public forms
- relay host already reachable through remotecmd, SSH, or local access, so activation keys can be managed
- pairing window, usually 12–24h
- desired handoff channel: private hart artifact when possible, otherwise a local Markdown file
- hart owner/artifact name and read key when hart is requested; never invent or hardcode owner credentials

Do not put the relay shared secret in a handoff. Use a random activation key instead. If the relay has no secret, activation-key pairing is still recommended because it prevents reuse of a leaked pair code.

## Security requirements

- Generate a random pair code and activation key; store them only in a `0600` temporary file or in memory.
- Never print activation keys, owner keys, relay secrets, or target tokens in chat/logs.
- Pin the remotecmd release used in the PowerShell command and verify both Windows amd64/arm64 SHA256 checksums.
- Make hart artifacts private and verify anonymous access is refused before sharing the keyed link.
- Revoke the activation key after pairing succeeds or the listener expires.
- Do not commit handoffs, pair codes, activation keys, tokens, or generated credentials.

## 1. Resolve the Windows release assets

Pick the release to install, normally the latest stable release. Resolve its exact tag and checksums at runtime rather than copying versions or hashes from older handoffs:

```sh
gh release view --repo javimosch/remotecmd-cli --json tagName
curl -fsSL https://github.com/javimosch/remotecmd-cli/releases/download/<TAG>/checksums.txt
```

Record:

- `<TAG>` such as `v2.9.0`
- `<AMD64_SHA256>` for `remotecmd-cli-windows-amd64.exe`
- `<ARM64_SHA256>` for `remotecmd-cli-windows-arm64.exe`

## 2. Prepare the pairing

Confirm the local client is configured for the intended relay and can act as a client. A TCP/HTTP health check alone is insufficient: `pair_listen` is a client operation and requires the relay secret when the relay has one. If already configured, a lightweight `remotecmd-cli list-targets --no-health` plus one known-target command is enough; otherwise run `remotecmd-cli set-relay --url <RELAY_URL> --name <CLIENT_NAME>` with the appropriate client secret configuration first.

Generate strong random values, for example a 12-hex-character pair code and a 32-hex-character activation key with a recognizable prefix. Add the activation key to the relay. When the relay host is already a remotecmd target this is typically:

```sh
remotecmd-cli --target <RELAY_HOST_TARGET> --cmd \
  "remotecmd-cli relay add-key '<ACTIVATION_KEY>' >/dev/null 2>&1 && echo key-added" \
  --timeout 20
```

Do not echo the key yourself; the remote `relay add-key` command also prints it unless redirected as above. If using SSH/local shell instead, run the same `remotecmd-cli relay add-key` command as the relay daemon's user.

Start a persistent listener on the client machine that will own the target alias:

```sh
remotecmd-cli pair listen \
  --name <TARGET_NAME> \
  --code <PAIR_CODE> \
  --timeout <SECONDS> \
  --require-activation-key
```

Run it under `nohup`, `setsid`, tmux, or a small wrapper so it survives the current shell. Prefer a wrapper that, after `pair listen` exits for any reason, removes the activation key from the relay and deletes the temporary credential file. Keep the listener log for diagnosis, redacting secrets before quoting it.

## 3. Build the PowerShell command

Adapt this one-liner. It requires an elevated PowerShell, installs under `C:\ProgramData\remotecmd`, keeps config in the same place for the SYSTEM task, prefers the private relay URL and falls back to the public one, and does not start a second user-level daemon:

```powershell
$ErrorActionPreference='Stop'; if(-not ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)){throw 'Run this in an elevated PowerShell (Run as administrator).'}; [Net.ServicePointManager]::SecurityProtocol=[Net.SecurityProtocolType]::Tls12; $dir='C:\ProgramData\remotecmd'; $cfg=Join-Path $dir 'config'; $env:RCMD_CONFIG_DIR=$cfg; $exe=Join-Path $dir 'remotecmd-cli.exe'; New-Item -ItemType Directory -Force -Path $dir,$cfg | Out-Null; $arch='amd64'; if($env:PROCESSOR_ARCHITECTURE -eq 'ARM64'){$arch='arm64'}; Invoke-WebRequest -UseBasicParsing -Uri "https://github.com/javimosch/remotecmd-cli/releases/download/<TAG>/remotecmd-cli-windows-${arch}.exe" -OutFile $exe; $expected='<AMD64_SHA256>'; if($arch -eq 'arm64'){$expected='<ARM64_SHA256>'}; if((Get-FileHash $exe -Algorithm SHA256).Hash.ToLower() -ne $expected){Remove-Item $exe -Force; throw 'remotecmd-cli checksum mismatch - download refused.'}; $relay='<PRIVATE_RELAY_URL>'; try { Invoke-WebRequest -UseBasicParsing -Uri "${relay}/health" -TimeoutSec 5 | Out-Null } catch { $relay='<PUBLIC_RELAY_URL>' }; & $exe set-relay --url $relay --name '<TARGET_NAME>'; & $exe pair accept --code '<PAIR_CODE>' --activation-key '<ACTIVATION_KEY>'; & $exe daemon schtasks install; Write-Host 'Done. The node should appear as a remotecmd target within 15 seconds.'
```

Notes:

- `daemon schtasks install` creates and starts a boot-persistent task as SYSTEM. Do not also run `daemon start -daemon` in the happy path; that creates a competing duplicate daemon.
- If there is only one relay URL, use it for both placeholder values or omit the fallback logic.
- If the operator cannot elevate, a temporary non-persistent variant may end with `& $exe daemon start -daemon`, but label it clearly as non-persistent.
- Windows targets execute commands through `cmd /c`; verification commands should use Windows syntax.

## 4. Preferred handoff: private hart artifact

Try `https://hart.intrane.fr` first when it is reachable and suitable credentials are available. A simple availability probe is `curl -fsS --max-time 5 https://hart.intrane.fr/ >/dev/null`; still treat any publish failure as a fallback trigger. Treat the hart owner key as a secret loaded from the environment or secret store (`HART_OWNER_KEY`, or the local convention already in use). Never hardcode it. Unless the user explicitly requires hart, do not block the handoff when hart or its credentials are unavailable: use the Markdown fallback.

Publish a self-contained HTML artifact with:

- machine/target label and expiry time
- a visible warning that it contains a one-time pairing credential
- instruction to open PowerShell with “Run as administrator”
- the command in a copyable `<pre>` plus an inline-JavaScript copy button
- no external scripts, fonts, images, or network dependencies
- a short “what it does” section and troubleshooting notes

Current hart publish wire format:

```sh
POST /v1/publish?owner=<OWNER>&artifact=<ARTIFACT>&visibility=private&read_key=<READ_KEY>
Content-Type: text/html
X-Hart-Owner-Key: <HART_OWNER_KEY>

<html body>
```

URL-encode query parameters. After publishing, verify:

- unauthenticated fetch returns 401/403 or a login redirect
- wrong read key is refused
- correct read key returns 200
- the rendered HTML contains the complete command and expected checksums

Share the canonical artifact URL. If the user supplied the read key and expects a direct link, it may be shared as `?read_key=<READ_KEY>`; otherwise share the clean URL and key separately.

## 5. Fallback: Markdown handoff

If hart is unreachable, publishing fails, credentials are unavailable, or the user asks for a file, write the same instructions and command to a Markdown file created with restrictive permissions:

```sh
handoff=$(mktemp /tmp/remotecmd-windows-handoff-XXXXXX.md)
chmod 600 "$handoff"
```

The Markdown must state that it contains sensitive one-time pairing material, include the elevated-PowerShell instruction, expiry, exact command, verification steps, and troubleshooting. Give the user the path. Do not commit or upload this file unless the user explicitly asks and understands that it currently contains credentials.

## 6. Verify and clean up

After the operator says the command ran:

```sh
remotecmd-cli --target <TARGET_NAME> --cmd 'hostname & whoami & ver' --timeout 20
remotecmd-cli list-targets --refresh
```

A successful scheduled-task installation usually reports `NT AUTHORITY\SYSTEM` for `whoami`. Confirm the pair listener exited successfully and the target exists in the local config. Then:

1. remove the activation key from the relay if the wrapper did not already do so
2. verify the relay key count/masked list no longer includes it
3. delete temporary credential files and local Markdown fallback files when appropriate
4. optionally republish the hart artifact as a credential-free “consumed/expired” tombstone, especially if it might remain shared

## Common failures

| Symptom | Likely cause / fix |
|---|---|
| PowerShell throws “elevated” immediately | Operator did not use Run as administrator |
| Checksum mismatch | Do not bypass; re-resolve tag/checksums and rebuild the handoff |
| Node never registers | Test both relay `/health` URLs; confirm the Windows machine can reach the relay |
| `authentication required: relay secret not provided` in daemon log | Activation key missing/invalid, or command omitted `--activation-key` |
| Pair listener times out | Generate a fresh pair code, activation key, and handoff; do not reuse the old artifact |
| Duplicate/replacing connections | A user daemon and SYSTEM task are both running; stop one, normally keep the scheduled task |
| Command executes but shell syntax errors | Remember the target uses `cmd /c`; use `&`/`&&`, not Unix-only syntax |
