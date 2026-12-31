# MyGo Window QA · Headless UI debugging for AI agents

[![Release v0.1.0](https://img.shields.io/badge/release-v0.1.0-00776D?style=flat-square&labelColor=152F39)](https://github.com/zxbdzh/mygo-window-qa/releases/tag/v0.1.0)
[![MIT license](https://img.shields.io/badge/license-MIT-00776D?style=flat-square&labelColor=152F39)](LICENSE)
&nbsp; **[简体中文](README.zh-CN.md)**

Your AI coding agent can inspect a hidden native [MyGo](https://github.com/egoist/mygo) window without taking focus or sending mouse or keyboard input to your desktop.

**Did a new button cover a list title?** The agent can read the UI tree to compare control bounds. With capture permission, a vision-capable agent can also check the rendered image for clipped text and verify the fix at the same window size.

**[Download for Windows x64 (ZIP)](https://github.com/zxbdzh/mygo-window-qa/releases/download/v0.1.0/mygo-window-qa_0.1.0_windows_amd64.zip)** · [SHA256SUMS.txt](https://github.com/zxbdzh/mygo-window-qa/releases/download/v0.1.0/SHA256SUMS.txt) · [Quick start](#quick-start) · [Inspect your own app](#inspect-your-own-app)

For your own app, enable MyGo’s official `automation` plugin in an authorized test build. Have the launcher start the window hidden and provide its private local socket path. This workflow assumes a Windows desktop session.

**Give your agent this task** · [Optional SKILL.md](skills/mygo-window-qa/SKILL.md)

```text
Use mygo-window-qa with the test launcher's private socket.
Run windows to identify the authorized window. Ask me if it's unclear.
Use tree to check row and button bounds. Only with explicit permission,
use capture to locate any clipped or obscured titles in the render.
After the fix, repeat the check at the same window size.
```

**v0.1.0 is read-only for external apps.** Only `demo` interacts with the hidden example window it launches.

These MyGo renders show the bundled [Field Notes example](examples/sortable) before and after a drag. The demo moves **Flower market** down and back (**02 → 04 → 02**), checking the first four rows in the UI tree after each drag.

![Sortable list before and after a drag: Flower market moves from row 2 above Glasshouse to row 4 below Paper mill.](assets/sortable-demo.png)

## Quick start

No Go installation required. Download the ZIP and `SHA256SUMS.txt` above into the same folder. **Both executables are unsigned.** Use a trusted source and a trusted local machine.

**1. Verify the ZIP.** Run in PowerShell from the download folder:

```powershell
(Get-FileHash .\mygo-window-qa_0.1.0_windows_amd64.zip -Algorithm SHA256).Hash
Get-Content .\SHA256SUMS.txt
```

Extract only if the full hash matches the ZIP's entry, ignoring case. The archive includes `mygo-window-qa.exe`, `sortable.exe`, the optional agent skill, documentation and licenses.

**2. Run the hidden demo.** Open PowerShell in the extracted folder. Use only the bundled `sortable.exe` here: `-app` runs the specified program with your permissions.

```powershell
$out = Join-Path $env:TEMP ("mygo-qa-" + [guid]::NewGuid())
.\mygo-window-qa.exe demo -app .\sortable.exe -out $out
Write-Host "Exit code: $LASTEXITCODE | Results: $out"
```

**3. Check the results.** The demo exercises Reverse, Reset, scrolling and drag-and-drop in a hidden window, then closes it.

- **Automated:** A pass exits with code `0`. Both the terminal and `result.json` show `"ok":true`, `"step":"done"` and `"source":"mygo-framework"`. The demo checks that the before and after PNG files differ, not that the layout is correct.
- **Visual:** Compare `before.png`, `after.png` and `restored.png` in the printed folder. Look for clipped names, misaligned row numbers or missing drag handles.

If the check fails, read stderr and the `step` field in `result.json` if present. Rerun the whole block in step 2 to get a fresh output path.

<details>
<summary>Open the sortable list by hand</summary>

Clear any inherited `MYGO_AUTOMATION` in this PowerShell session so the automation plugin doesn't start unintentionally. Then open the visible example:

```powershell
$env:MYGO_AUTOMATION = $null
.\sortable.exe -show
```

</details>

## Commands

**Access to a running app is read-only.** The CLI uses the app's local automation socket. Only `demo` sends UI actions, and only to the hidden example it launches. No command sends desktop input or takes a system screenshot.

| Command | Access | Result |
| --- | --- | --- |
| `windows` | Read-only · app | Lists window IDs, kinds and visibility as JSON. Omits titles. |
| `tree` | Read-only · one window | Returns roles, bounds and supported actions as JSON. Omits labels, keys and values. |
| `capture` | Read-only · capture permission required | Saves an **unredacted** `framework.png` locally and prints JSON metadata. |
| `demo` | Interactive · hidden example only | Reorders sample data and writes `result.json` and three PNGs on success. |
| `version` / `help` | CLI only | Prints the version or command syntax. |

For `demo` and `capture`, pass a **new local directory** to `-out`. The CLI creates it and refuses to reuse an existing one.

## Inspect your own app

Use a test instance you own or have explicit permission to inspect. Enable the MyGo automation plugin as in the [example source](examples/sortable/main.go) and build without `mygo_noinspector`. The CLI cannot inspect WebView pages or arbitrary Windows applications.

From the folder containing `mygo-window-qa.exe`, enter the absolute local socket path your test launcher set in `MYGO_AUTOMATION`:

```powershell
$socket = Read-Host 'Absolute path to the test automation socket'
.\mygo-window-qa.exe windows -socket $socket
```

Choose the positive ID of the authorized `content` window from `windows`, not a process ID or Windows handle. **If the target is unclear, stop.**

```powershell
$windowId = Read-Host 'MyGo window ID'
.\mygo-window-qa.exe tree -socket $socket -window $windowId
```

Only with **explicit permission to capture that window**, run in the same session:

```powershell
$out = Join-Path $env:TEMP ("mygo-capture-" + [guid]::NewGuid())
.\mygo-window-qa.exe capture -socket $socket -window $windowId -out $out
Join-Path $out 'framework.png'
```

### What a capture shows

`source: mygo-framework` means the PNG shows what MyGo rendered. It cannot establish what the user saw, whether another window covered it or how Windows composited the desktop. A system screenshot requires a separate tool and separate permission.

Keep the socket private and the output outside synced folders. Review both PNGs and JSON before sharing. See [Security](SECURITY.md) for handling sensitive data and reporting vulnerabilities.

## Installation options

<details>
<summary>Build from source or install just the CLI</summary>

With [Go](https://go.dev/dl/) 1.27.3 or later, run these commands in PowerShell from the repository root:

```powershell
go build -o .\bin\mygo-window-qa.exe ./cmd/mygo-window-qa
go build -o .\bin\sortable.exe ./examples/sortable
```

Run step 2 of the [quick start](#quick-start) from `.\bin` using the two executables you built together.

To install only the CLI, run `go install ./cmd/mygo-window-qa` from the repository root. With Go's binary directory on `PATH`, `mygo-window-qa version` should print `0.1.0`. The demo still needs `sortable.exe`.

</details>

<details>
<summary>Install the optional agent skill</summary>

If your agent supports `SKILL.md`, copy the entire [skills/mygo-window-qa](skills/mygo-window-qa) folder into its skills directory without overwriting an existing skill. The [skill](skills/mygo-window-qa/SKILL.md) contains instructions only. If the CLI isn't on `PATH`, give the agent the absolute path to the trusted executable.

</details>

## License

[MIT](LICENSE) covers this project's original work. The example uses the upstream MyGo framework pinned in [go.mod](go.mod). Dependencies retain their own licenses; see [Third-party notices](THIRD_PARTY_NOTICES.md).
