# mygo-window-qa

[English](README.md)

用命令行检查 [MyGo](https://github.com/egoist/mygo) 原生窗口：列出窗口、读取 JSON 格式的控件树，或将 MyGo 渲染的画面保存为 PNG。工具通过应用的本地自动化套接字通信，不操作系统桌面。

**目标平台：Windows x64。** 0.1.0 面向 MyGo 的原生 `content` 窗口，不是通用 Windows 自动化工具，也不能检查 WebView 内部的网页。

## 试跑可排序列表（无需安装 Go）

**两个 EXE 均未签名。** 只运行来自可信来源的程序，且仅在可信本机试用示例。`-app` 指定的程序会以当前用户的权限运行。

1. **下载并校验。** [v0.1.0](https://github.com/zxbdzh/mygo-window-qa/releases/tag/v0.1.0) 发布后，下载 `mygo-window-qa_0.1.0_windows_amd64.zip` 和 `SHA256SUMS.txt`。在下载目录打开 PowerShell，运行：

   ```powershell
   (Get-FileHash .\mygo-window-qa_0.1.0_windows_amd64.zip -Algorithm SHA256).Hash
   Get-Content .\SHA256SUMS.txt
   ```

   对照清单中该 ZIP 的 SHA-256，确认完整哈希值一致后再解压（忽略大小写）。解压后根目录有 `mygo-window-qa.exe` 和 `sortable.exe`，包内还包含 `skills/mygo-window-qa/SKILL.md`、说明和许可文件。

2. **运行示例。** 在解压目录打开 PowerShell，运行：

   ```powershell
   .\mygo-window-qa.exe demo -app .\sortable.exe -out (Join-Path $env:TEMP ("mygo-qa-"+[guid]::NewGuid()))
   ```

3. **查看结果。** 打开 `%TEMP%` 下新建的 `mygo-qa-…` 文件夹。成功时退出码为 `0`，终端和 `result.json` 都显示 `"ok":true`、`"step":"done"` 和 `"source":"mygo-framework"`。对照 `before.png`、`after.png`、`restored.png` 检查文字截断或布局问题。

自验在隐藏的 MyGo 示例窗口中测试反转、重置、滚动和拖动排序，不向桌面发送键鼠输入。它把 Flower market 从第 2 位拖到第 4 位再拖回，只核对控件树前四行的顺序，不逐像素验证。失败时查看终端错误信息和 `result.json`（如有）中的 `step`。每次重试都需要新目录，上述命令会自动生成。

手动打开[示例窗口](examples/sortable)前，先在当前 PowerShell 会话中清除继承的 `MYGO_AUTOMATION`，避免意外启用上游 MyGo 自动化插件：

```powershell
$env:MYGO_AUTOMATION = $null
.\sortable.exe -show
```

## 从源码构建和安装可选 Skill

使用 [Go](https://go.dev/dl/) 1.27.3 或更高版本，在源码根目录打开 PowerShell，构建两个程序。构建后进入 `.\bin` 运行上面的示例命令。

```powershell
go build -o .\bin\mygo-window-qa.exe ./cmd/mygo-window-qa
go build -o .\bin\sortable.exe ./examples/sortable
```

只安装命令行工具时，在源码根目录运行 `go install ./cmd/mygo-window-qa`。如果 Go 的可执行文件目录在 `PATH` 中，运行 `mygo-window-qa version` 应输出 `0.1.0`。自验仍需单独构建 `sortable.exe`。

如果 Agent 支持 `SKILL.md`，将整个 [skills/mygo-window-qa](skills/mygo-window-qa) 文件夹复制到它的技能目录，不要覆盖同名技能。[Skill](skills/mygo-window-qa/SKILL.md) 只包含操作说明，不安装程序。如果工具不在 `PATH` 中，请向 Agent 提供可信程序的完整路径。

## 检查自己的应用

使用已启用 MyGo 自动化插件的测试版本，接入方式见[示例源码](examples/sortable/main.go)。构建时不要使用 `mygo_noinspector` 标签。只连接自己拥有或已获明确检查授权的实例。

从测试启动程序获取它在 `MYGO_AUTOMATION` 中设置的本地套接字绝对路径。窗口 ID 取自 `windows` 的输出，不是进程 ID 或 Windows 窗口句柄。

```powershell
$socket = Read-Host '输入测试实例的自动化套接字绝对路径'
.\bin\mygo-window-qa.exe windows -socket $socket
$windowId = Read-Host '输入已获授权的 content 窗口 ID'
.\bin\mygo-window-qa.exe tree -socket $socket -window $windowId
```

`windows` 不输出窗口标题。`tree` 返回控件角色、位置、大小和支持的操作等结构信息，不输出标签、键或值。无法确定目标时请停下，不要猜窗口 ID。

仅在获得窗口内容截图授权后执行：

```powershell
.\bin\mygo-window-qa.exe capture -socket $socket -window $windowId -out "$env:TEMP\mygo-capture-01"
```

## 截图能证明什么

`framework.png` 是 **MyGo 框架渲染图**（`source: mygo-framework`）。即使窗口隐藏，也可能看到应用布局。它不能证明用户在屏幕上实际看到了什么、窗口是否被遮挡，或 Windows 最终如何合成画面。系统截图需要另行授权和采集，本工具不提供系统截图。

PNG 不会自动打码。输出请保存在私有目录中，分享前检查图片和 JSON。数据处理与漏洞报告方式见[安全说明](SECURITY.md)。

## 许可

本项目的原创部分采用 [MIT 许可](LICENSE)。示例使用的上游 MyGo 版本见 [go.mod](go.mod)。各依赖仍受其自身许可约束，详见[第三方许可说明](THIRD_PARTY_NOTICES.md)。
