# mygo-window-qa

[简体中文](README.zh-CN.md)

Inspect a native [MyGo](https://github.com/egoist/mygo) window from the command line. List windows, inspect the UI tree as JSON, or save a PNG of what MyGo rendered. The CLI talks to the app's local automation socket, not to the desktop.

**Target: Windows x64.** Version 0.1.0 targets native MyGo `content` windows. It is not a general Windows automation tool or a WebView inspector.

## Try the sortable list without Go

**The binaries are unsigned.** Only run them from a trusted source, on a trusted local machine. `-app` runs the specified program with your permissions.

1. **Download and verify.** Once [v0.1.0](https://github.com/zxbdzh/mygo-window-qa/releases/tag/v0.1.0) is published, download `mygo-window-qa_0.1.0_windows_amd64.zip` and `SHA256SUMS.txt`. In PowerShell, run this in the download folder:

   ```powershell
   (Get-FileHash .\mygo-window-qa_0.1.0_windows_amd64.zip -Algorithm SHA256).Hash
   Get-Content .\SHA256SUMS.txt
   ```

   Extract the ZIP only if the full hash matches its entry in the list (ignore letter case). The root contains `mygo-window-qa.exe` and `sortable.exe`. The archive also includes `skills/mygo-window-qa/SKILL.md`, documentation, and license files.

2. **Run the demo** in PowerShell from the extracted folder:

   ```powershell
   .\mygo-window-qa.exe demo -app .\sortable.exe -out (Join-Path $env:TEMP ("mygo-qa-"+[guid]::NewGuid()))
   ```

3. **Check the results.** Open the new `mygo-qa-…` folder under `%TEMP%`. On success, the exit code is `0` and both the terminal and `result.json` show `"ok":true`, `"step":"done"`, and `"source":"mygo-framework"`. Compare `before.png`, `after.png`, and `restored.png` for clipping or layout problems.

The demo tests Reverse, Reset, scrolling, and reordering in a hidden MyGo example window without sending desktop input. It moves Flower market from second to fourth place and back, checking the first four rows in the UI tree, not pixels. On failure, check stderr and `step` in `result.json` if present. Each retry needs a new output folder; the command above generates one.

To open the [example](examples/sortable) by hand, first clear any inherited `MYGO_AUTOMATION` in this PowerShell session so the upstream MyGo automation plugin doesn't start unintentionally:

```powershell
$env:MYGO_AUTOMATION = $null
.\sortable.exe -show
```

## Build from source and install the optional skill

With [Go](https://go.dev/dl/) 1.27.3 or later, build both executables from the source root in PowerShell. Run the demo above from `.\bin`.

```powershell
go build -o .\bin\mygo-window-qa.exe ./cmd/mygo-window-qa
go build -o .\bin\sortable.exe ./examples/sortable
```

To install just the CLI from the checkout, run `go install ./cmd/mygo-window-qa`. If your Go binary directory is on `PATH`, `mygo-window-qa version` should print `0.1.0`. The demo still needs `sortable.exe`.

For agents that support `SKILL.md`, copy the entire [skills/mygo-window-qa](skills/mygo-window-qa) directory into the agent's skills directory without overwriting an existing skill. The [skill](skills/mygo-window-qa/SKILL.md) contains instructions only. Give the agent the trusted CLI path if it is not on `PATH`.

## Inspect your own app

Use a test build with the MyGo automation plugin enabled, as in [the example](examples/sortable/main.go). Do not build it with `mygo_noinspector`. Only connect to an instance you own or have explicit permission to inspect.

Ask the test launcher for the absolute local socket path it set in `MYGO_AUTOMATION`. The window ID comes from `windows`, not from a process ID or Windows handle.

```powershell
$socket = Read-Host 'Absolute path to the test automation socket'
.\bin\mygo-window-qa.exe windows -socket $socket
$windowId = Read-Host 'ID of the authorized content window'
.\bin\mygo-window-qa.exe tree -socket $socket -window $windowId
```

`windows` omits titles. `tree` returns structural information such as roles, bounds, and supported actions, not labels, keys, or values. If you cannot identify the target unambiguously, stop. Do not guess an ID.

Only with permission to capture the window's contents:

```powershell
.\bin\mygo-window-qa.exe capture -socket $socket -window $windowId -out "$env:TEMP\mygo-capture-01"
```

## What the image proves

`framework.png` is a **MyGo framework render** (`source: mygo-framework`). It can show the app's layout even when the window is hidden. It does not establish what a user saw on screen, whether another window covered it, or how Windows composited it. A system screenshot is separate evidence and requires separate permission. This CLI does not take one.

The PNG is not redacted. Keep output private and review both images and JSON before sharing. See [Security](SECURITY.md) for safe handling and vulnerability reporting.

## License

[MIT](LICENSE) covers this project's original work. The example uses the upstream MyGo framework pinned in [go.mod](go.mod). Dependencies retain their own licenses; see [Third-party notices](THIRD_PARTY_NOTICES.md).
