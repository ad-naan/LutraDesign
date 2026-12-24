# LutraDesign 0.16.1

让支持本地 stdio MCP 的智能体通过桌面插件操作 Figma Design。设计师用自然语言提出要求，智能体负责理解任务、选择工具，LutraDesign 负责在有权编辑的文件里执行操作。它不是独立模型，也不依赖某个客户端的图像生成服务。

## 选一个安装包

源码仓库不含预编译安装包，按下方开发步骤构建后，在 `dist/` 中选择 `LutraDesign-0.16.1-Windows-x64.zip` 或 `LutraDesign-0.16.1-macOS-Universal.zip`。需要向他人转发带有自定义规范的双平台版本时，改用 `LutraDesign-0.16.1-Team.zip`。完整解压后先读包内说明。程序未做发布者签名或 Apple 公证。

## 快速开始

完整解压后，Windows 双击 `.cmd`，macOS 双击 `.command`。Team 包只运行对应系统的入口。

**先选一种安装方式，不要两种都装。**

- **通用 MCP（推荐，无需 Codex）**：双击 **01 安装智能体连接器**，或首次打开 `.exe` / `.app` 选择通用 MCP。在支持本地 stdio 的客户端按提示填表或合并 JSON，保存后刷新工具列表。已有 Codex 版时，用 01 查看共用配置，不会另装一套。
- **Codex 自动配置（可选）**：跳过 01，双击包内 `.exe` 或 `.app`，选择自动配置 Codex。如果插件已经启动，直接运行 03。

**02 打开 Figma 插件目录**：在 Figma 桌面版打开设计文件，通过“插件 → 开发 → 从清单导入插件”选择 `manifest.json`。已导入可直接运行 LutraDesign Local。保持窗口打开，不要分享含配对数据的插件目录。

**03 检查连接**：只检查本地服务与插件，不修改设计稿。两项通过后，把窗口中的核对指令发给智能体。它能正确说出当前文件、页面和选区，才说明客户端也已接通。

## 手动连接智能体

- **通用模式**：不需要 Codex。在解压目录执行下方对应命令，将输出的 `mcpServers.lutradesign` 合并到客户端配置。表单式客户端使用 stdio、输出的 `command` 绝对路径及参数 `mcp`。如支持 Skill，加载命令打印的技能目录。配置和配对文件保存在 `~/.lutradesign`，不需要复制到客户端。
- **Codex 模式**：双击安装器，由它配置 Codex。其他本地客户端可共用这套安装，使用 `~/.codex/lutradesign/current` 的绝对路径（Windows 加 `.exe`）和参数 `serve`，自定义 `CODEX_HOME` 时须同步路径及环境变量。

```powershell
.\LutraDesign-Windows-x64.exe mcp-setup | Out-Host
```

```sh
./LutraDesign.app/Contents/MacOS/LutraDesign mcp-setup
```

同一用户只选一种安装模式，两种模式的 Figma 插件同名同 ID、配对数据不同。切换模式前先卸载旧模式，并在 Figma 移除旧开发插件条目。通用模式先从客户端移除服务，再执行 `mcp-remove`；Codex 模式重新打开安装器卸载。详见[安装说明](docs/install.txt)。

## 第一个任务

在 Figma 桌面版打开文件，告诉智能体：“用 LutraDesign 检查连接，告诉我当前文件、页面和选区，先不修改。” 正常流程为 `lutradesign_status` → `lutradesign_connect` → `lutradesign_selection`。自动连接失败时，在 Figma 的插件开发菜单从打印的 `manifest.json` 导入并运行 LutraDesign Local，保持窗口打开。

确认目标后可以尝试：

- “按当前画板做一份英文副本，保留品牌名和占位符，检查文字溢出，给我预览。”
- “新建一套横版和竖版活动海报，标题可编辑，主按钮使用自动布局，导出 PNG。”
- “检查当前画板的字号和色彩一致性，不修改原稿。”

默认操作副本，直接修改原稿前需明确授权并检查图层版本。超时后先核对结果，不要重复提交。导出目录为 `~/Downloads/LutraDesign`，授权的 PNG/JPEG 素材也可放在此处。设计内容可能由所选客户端或其模型服务处理，不要分享个人配对目录。

## 自定义与开发

初始规则为空，不分发私有字体。使用 Figma 当前可用字体。可通过 `lutradesign_rules` 和 `lutradesign_release` 维护及分享规范。参阅 [Skill](internal/setup/SKILL.md)、[规范管理](internal/setup/references/rules.md) 和 [字体指南](internal/setup/references/typography.md)。

连接中心使用 Wails v3 独立窗口（Windows 需 WebView2，macOS 使用系统 WebKit），不打开浏览器。双击安装器，完成通用 MCP 安装或在已安装时选择「查看配置」即可打开。关闭窗口不会停止智能体启动的 stdio 服务。命令行安装和检查仍输出文本。

在本目录下使用 Go 1.26+、Python 3 和 Node.js 进行开发。已包含插件依赖的构建结果；修改 `crypto.mjs` 后先运行 `npm ci` 和 `npm run bundle`。在 Windows 或 macOS 上构建及测试：

```sh
go test ./...
python scripts/package.py
node --test --test-concurrency=1 tests/*.test.mjs
```

`tests/standalone.test.mjs` 使用临时用户目录及真实 stdio 进程；`tests/acceptance.test.mjs` 使用模拟 Figma 宿主。发布前请在目标客户端和真实 Figma 桌面版中复核连接、预览和导出。