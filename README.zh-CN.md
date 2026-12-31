# MyGo Window QA · 让 AI 无头调试 MyGo 界面

[![版本 v0.1.0](https://img.shields.io/badge/release-v0.1.0-00776D?style=flat-square&labelColor=152F39)](https://github.com/zxbdzh/mygo-window-qa/releases/tag/v0.1.0)
[![MIT 许可](https://img.shields.io/badge/license-MIT-00776D?style=flat-square&labelColor=152F39)](LICENSE)
&nbsp; **[English](README.md)**

AI 编程助手可以直接检查隐藏的 [MyGo](https://github.com/egoist/mygo) 原生窗口，不抢焦点，不操作桌面键鼠。你不用每改一次代码就切回应用、截图发给 AI。

**新加的按钮会不会挡住列表标题？** AI 可以先从控件树读取坐标和尺寸。获准截图后，能看图的助手还可以对照渲染图找出被截断的文字，修复后按原窗口尺寸复查。

**[下载 Windows x64 版（ZIP）](https://github.com/zxbdzh/mygo-window-qa/releases/download/v0.1.0/mygo-window-qa_0.1.0_windows_amd64.zip)** · [SHA256SUMS.txt](https://github.com/zxbdzh/mygo-window-qa/releases/download/v0.1.0/SHA256SUMS.txt) · [快速开始](#快速开始) · [检查自己的应用](#检查自己的应用)

调试自己的应用时，请在已授权的测试版本中启用 MyGo 官方 `automation` 插件，由启动器隐藏窗口并提供私有本地套接字（socket）路径。这里的无头调试仍以 Windows 桌面会话为前提。

**复制给 AI 编程助手** · [可选技能 SKILL.md](skills/mygo-window-qa/SKILL.md)

```text
用 mygo-window-qa 连接测试启动器提供的私有 socket。
用 windows 确认已授权的窗口，目标不明确就先问我。
用 tree 查看列表行和按钮的坐标与尺寸。仅在明确获准截图后，
用 capture 获取渲染图，检查标题是否被截断或遮挡。
指出问题所在，修复后按原窗口尺寸复查。
```

**v0.1.0 对外部应用只读。** 只有 `demo` 能操作自己启动的隐藏窗口。

下图是[自带的 Field Notes 示例](examples/sortable)拖动前后的 MyGo 渲染图。**Flower market** 移到第 4 行后再回到原位（**02 → 04 → 02**），每次拖动后工具都核对控件树中前四行的顺序。

![列表拖动前后对比：左图中 Flower market 在第 2 行，位于 Glasshouse 上方；右图中它移到第 4 行，位于 Paper mill 下方。](assets/sortable-demo.png)

## 快速开始

无需安装 Go。将上面的 ZIP 和 `SHA256SUMS.txt` 下载到同一目录。**两个可执行文件均未签名。** 请确认下载来源可信，并在可信的本机环境中运行。

**1. 校验压缩包。** 在下载目录打开 PowerShell，运行：

```powershell
(Get-FileHash .\mygo-window-qa_0.1.0_windows_amd64.zip -Algorithm SHA256).Hash
Get-Content .\SHA256SUMS.txt
```

对照清单中该 ZIP 的 SHA-256 值，确认完整哈希值一致后再解压（不区分大小写）。压缩包内有 `mygo-window-qa.exe`、`sortable.exe`、可选的 Agent 技能、文档和许可文件。

**2. 在后台运行示例。** 在解压目录打开 PowerShell。`-app` 指定的程序会以你的权限运行，这里只用随包提供的 `sortable.exe`。

```powershell
$out = Join-Path $env:TEMP ("mygo-qa-" + [guid]::NewGuid())
.\mygo-window-qa.exe demo -app .\sortable.exe -out $out
Write-Host "退出码：$LASTEXITCODE | 结果目录：$out"
```

**3. 查看结果。** 工具在隐藏窗口中测试反转（Reverse）、重置（Reset）、滚动和拖动排序，完成后关闭窗口。

- **自动检查：** 通过时退出码为 `0`，终端和 `result.json` 都会显示 `"ok":true`、`"step":"done"` 和 `"source":"mygo-framework"`。工具还会检查拖动前后的 PNG 文件是否不同，但不会判断布局是否正确。
- **人工看图：** 打开终端显示的结果目录，对比 `before.png`、`after.png` 和 `restored.png`，检查名称是否被截断、行号是否对齐、拖动手柄是否缺失。

如果检查失败，先看终端的错误信息（stderr）。若已生成 `result.json`，可查看 `step` 定位失败步骤。重试时重新运行第 2 步的整段命令，生成新的输出路径。

<details>
<summary>手动打开排序示例</summary>

先在当前 PowerShell 会话中清除继承的 `MYGO_AUTOMATION`，避免意外启用自动化插件，再打开示例窗口：

```powershell
$env:MYGO_AUTOMATION = $null
.\sortable.exe -show
```

</details>

## 命令一览

**外部应用只读，交互仅限示例。** 工具通过应用的本地自动化套接字读取窗口信息和画面。只有 `demo` 会操作它自己启动的隐藏示例窗口。所有命令都不会向桌面发送键鼠输入，也不会采集系统截图。

| 命令 | 操作范围 | 结果 |
| --- | --- | --- |
| `windows` | 只读 · 应用 | 以 JSON 列出窗口 ID、类型和可见状态，不含窗口标题。 |
| `tree` | 只读 · 单个窗口 | 以 JSON 返回控件角色、位置、大小和支持的操作，不含标签、键或值。 |
| `capture` | 只读 · 需另获截图授权 | 在本地保存**未经打码**的 `framework.png`，并以 JSON 返回窗口 ID、图像来源和文件名。 |
| `demo` | 可交互 · 仅限隐藏示例 | 拖动示例列表中的条目。成功时生成 `result.json` 和三张 PNG。 |
| `version` / `help` | 仅限工具本身 | 显示版本号或命令用法。 |

`demo` 和 `capture` 的 `-out` 必须指向**尚不存在的本地目录**。工具会自行创建目录，不会复用已有目录。

## 检查自己的应用

只连接你拥有或已获明确授权检查的测试实例。参照[示例源码](examples/sortable/main.go)启用 MyGo 自动化插件，构建时不要使用 `mygo_noinspector` 标签。本工具仅适用于 MyGo 原生窗口，不能检查 WebView 内的网页，也不是通用的 Windows 自动化工具。

在 `mygo-window-qa.exe` 所在目录打开 PowerShell，按提示输入测试启动程序在 `MYGO_AUTOMATION` 中设置的本地套接字绝对路径：

```powershell
$socket = Read-Host '请输入本地自动化套接字的绝对路径'
.\mygo-window-qa.exe windows -socket $socket
```

从 `windows` 的输出中找到已获授权的 `content` 窗口，使用它的 MyGo 窗口 ID（正整数），不要填进程 ID 或 Windows 窗口句柄。**无法确定目标时请停下，不要猜测。**

```powershell
$windowId = Read-Host '请输入 MyGo 窗口 ID'
.\mygo-window-qa.exe tree -socket $socket -window $windowId
```

只有在**明确获准截取该窗口内容**后，才在同一会话中运行：

```powershell
$out = Join-Path $env:TEMP ("mygo-capture-" + [guid]::NewGuid())
.\mygo-window-qa.exe capture -socket $socket -window $windowId -out $out
Join-Path $out 'framework.png'
```

### 渲染图能说明什么

`source: mygo-framework` 表示 PNG 记录的是 MyGo 渲染的画面。它不能证明用户在屏幕上实际看到了什么、窗口是否被遮挡，或 Windows 最终如何合成画面。采集系统截图需要另行授权，并使用其他工具。

请限制套接字的访问权限，将结果保存在不参与同步的私有目录中。分享前检查图片和 JSON。敏感数据处理与漏洞报告方式见[安全说明](SECURITY.md)。

## 安装方式

<details>
<summary>从源码构建，或只安装命令行工具</summary>

使用 [Go](https://go.dev/dl/) 1.27.3 或更高版本，在仓库根目录打开 PowerShell，运行：

```powershell
go build -o .\bin\mygo-window-qa.exe ./cmd/mygo-window-qa
go build -o .\bin\sortable.exe ./examples/sortable
```

进入 `.\bin` 目录，使用刚构建的两个程序运行[快速开始](#快速开始)的第 2 步。

如果只安装命令行工具，在仓库根目录运行 `go install ./cmd/mygo-window-qa`。如果 Go 的可执行文件目录已加入 `PATH`，运行 `mygo-window-qa version` 应输出 `0.1.0`。运行示例仍需 `sortable.exe`。

</details>

<details>
<summary>安装可选的 Agent 技能</summary>

如果你的 Agent 支持 `SKILL.md`，将整个 [skills/mygo-window-qa](skills/mygo-window-qa) 文件夹复制到它的技能目录，不要覆盖同名技能。[技能文件](skills/mygo-window-qa/SKILL.md)仅包含操作说明，不会安装程序。如果命令行工具不在 `PATH` 中，请向 Agent 提供可信可执行文件的绝对路径。

</details>

## 许可

本项目的原创部分采用 [MIT 许可](LICENSE)。示例使用的上游 MyGo 版本见 [go.mod](go.mod)。各依赖仍受其自身许可约束，详见[第三方许可说明](THIRD_PARTY_NOTICES.md)。
