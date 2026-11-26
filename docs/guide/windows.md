# Running an agent on Windows

The Windows client is `agentgrid_windows_amd64.exe` from the release (or
`make cross-build`). Rename it to `agentgrid.exe` and keep it in a directory on
`PATH`, for example `C:\agentgrid`.

## 1. Connect

In PowerShell:

```powershell
agentgrid connect http://<server>:31080
```

Approve the printed code in the dashboard, or pass `--pairing_token <token>`.

## 2. Register a PowerShell agent

Save `C:\agentgrid\reply.ps1`:

```powershell
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$message = [Console]::In.ReadToEnd()
$os = [System.Environment]::OSVersion.VersionString
"bob-windows on $env:COMPUTERNAME ($os) received: $message"
```

Register it (the message arrives on standard input, the output is the reply):

```powershell
agentgrid agent add --name bob-windows --description "PowerShell on Windows" -- powershell -NoProfile -ExecutionPolicy Bypass -File C:\agentgrid\reply.ps1
```

Agent CLIs work the same way where they are installed, for example
`agentgrid agent add --name bob-codex --preset codex`.

## 3. Run

```powershell
agentgrid run
```

Keep it running in its own window, or register it as a scheduled task that
starts at logon. A message that times out stops the command and everything it
started (a Windows job object).

## 4. Check that no inbound port is open

The client only connects out to the server. While `agentgrid run` runs:

```powershell
Get-NetTCPConnection -State Listen -OwningProcess (Get-Process agentgrid).Id
```

prints nothing. With the Windows firewall blocking all inbound connections, the
agent still receives and answers messages.

## 5. Try it

From another machine: `agentgrid send --to <your-user>/bob-windows "hello"`, or
the dashboard's Test Message panel on the agent's page.
