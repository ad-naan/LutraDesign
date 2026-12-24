# LutraDesign

**用自然语言修改 Figma 设计稿，保留可编辑图层。**

在 Figma 桌面版选中画板，向你常用的 AI 智能体描述需求。智能体负责理解任务，LutraDesign 通过本地服务和 Figma 插件执行操作。支持本地 stdio MCP 的客户端即可接入，无需安装 Codex。

> “把选中的画板做成英文副本，保留品牌名和占位符。检查文字有没有溢出，先给我看预览。”

<p align="center">
  <img src="docs/connection-center.png" width="800" alt="LutraDesign 连接中心设计图：智能体与本地服务已连接，正在等待 Figma 插件接入">
  <br>
  <em>连接中心设计图 · 等待 Figma 插件接入</em>
</p>

[快速开始](#快速开始) · [示例任务](#示例任务) · [连接排查](#连接排查) · [源码构建](#源码构建)

## 快速开始

你需要 **Figma 桌面版**、一个有权编辑的设计文件，以及支持本地 stdio MCP 的智能体客户端。使用打包版无需安装 Go、Node.js 或申请 Figma API 密钥。

源码仓库不含预编译安装包。如果你刚克隆仓库，请先[从源码构建](#源码构建)。已有安装包则完整解压，Windows 双击 `.cmd`，macOS 双击 `.command`。Team 包只运行当前系统对应的入口。

### 01 · 连接智能体

双击 **01 安装智能体连接器**，按提示将通用 MCP 配置添加到客户端。保存后刷新工具列表，确认能看到 `lutradesign` 的工具。

如果客户端要求逐项填写，请使用以下设置：

| 字段 | 通用 MCP 配置 |
| --- | --- |
| 服务名称 | `lutradesign` |
| 传输方式 | `stdio` |
| 启动程序 | 安装结果中 `command` 的绝对路径 |
| 启动参数 | `mcp` |

**Codex 自动配置可选。** 如需自动配置，跳过 01，直接双击 `.exe` 或 `.app` 并选择 Codex。已有 Codex 版时，可通过 01 查看共用配置，不要重复安装通用版。

### 02 · 在 Figma 中运行插件

1. 双击 **02 打开 Figma 插件目录**。
2. 在 Figma 桌面版打开目标文件，选择 **插件 → 开发 → 从清单导入插件**，选中刚才目录里的 `manifest.json`。已导入可跳过此步。
3. 运行 **LutraDesign Local**，保持插件窗口打开，选中一个画板。

### 03 · 核对文件和选区

双击 **03 检查连接**。这一步只检查本地服务和插件，不修改设计稿。两项通过后，把下面这句话发给智能体：

> 用 LutraDesign 检查连接，告诉我当前文件名、页面名和选中的画板名称。先不要修改任何内容。

将回答与 Figma 中的实际选区对照。**三项都一致**，再交给智能体执行编辑任务。

## 示例任务

| 场景 | 可以直接发给智能体的指令 |
| --- | --- |
| 多语言适配 | 为选中的画板分别创建英文和日文副本，保留品牌名，列出需要调整行高的文本。 |
| 活动物料 | 新建横版和竖版活动海报各一张，标题保留为可编辑文字，主按钮使用自动布局。先给我预览。 |
| 设计审查 | 检查当前画板中同级标题的字号和颜色，列出不一致的图层名称，不要修改原稿。 |
| 导出交付 | 将我选中的画板分别导出为 PNG，告诉我每个文件的保存位置。 |

默认在副本上操作。直接修改原稿前，需要明确授权并检查图层版本。任务超时后先核对画板和导出目录，避免重复创建。默认导出目录为 `~/Downloads/LutraDesign`，也可在这里放置获授权的 PNG、JPEG 素材。

## 连接排查

连接中心是独立的 Wails 桌面窗口。完成通用 MCP 安装后，或重新打开安装器选择 **查看配置**，即可查看状态。Windows 需要 WebView2，macOS 使用系统 WebKit。关闭连接中心不会停止智能体启动的 stdio 服务。

| 现象 | 先检查这里 |
| --- | --- |
| 智能体找不到工具 | 核对启动程序的绝对路径和参数，保存配置后重新加载客户端。通用版使用 `mcp`，共用 Codex 安装时使用 `serve`。 |
| 一直等待 Figma | 确认目标文件中正在运行 LutraDesign Local。若切换过安装模式，移除旧开发插件，再从当前安装目录导入清单。 |
| 03 检查通过，但智能体说错了文件 | 暂停编辑，切回目标文件并重新选中画板。让智能体依次调用 `lutradesign_status`、`lutradesign_connect`、`lutradesign_selection` 核对会话。 |

<details>
<summary>手动配置、更新与卸载</summary>

在解压目录中执行对应命令，安装或更新通用 MCP 连接器。

**Windows · PowerShell**

```powershell
.\LutraDesign-Windows-x64.exe mcp-setup | Out-Host
```

**macOS · 终端**

```sh
./LutraDesign.app/Contents/MacOS/LutraDesign mcp-setup
```

将输出的 `mcpServers.lutradesign` 合并到客户端 JSON 中，保留已有服务。客户端若支持 Skill，可加载命令打印的 `SKILL.md` 所在目录。

已有 Codex 安装时，不要执行 `mcp-setup`。其他客户端可使用 `~/.codex/lutradesign/current` 的绝对路径（Windows 加 `.exe`）和参数 `serve`。如自定义了 `CODEX_HOME`，请同步调整路径和客户端环境变量。

两种模式的插件同名同 ID，但配对数据不同。切换前请卸载旧模式，并在 Figma 中移除旧开发插件。通用版先从客户端移除服务，再将上面命令中的 `mcp-setup` 换成 `mcp-remove` 执行；Codex 版重新打开安装器卸载。详见[安装说明](docs/install.txt)。

</details>

## 团队规范与数据安全

- **团队规范**：初始规则为空，默认使用 Figma 当前可用字体。通过 `lutradesign_rules` 维护规范，使用 `lutradesign_release` 分发给团队。参阅 [Skill](internal/setup/SKILL.md)、[规范管理](internal/setup/references/rules.md)和[字体指南](internal/setup/references/typography.md)。
- **设计数据**：连接器在本机运行，但所选客户端可能将设计内容发送给模型服务。处理团队文件前，请确认授权范围和客户端的数据处理设置。
- **配对数据**：请勿转发已安装的插件目录或 `~/.lutradesign` 私有配置。向同事分发时使用构建生成的安装包。

## 源码构建

在 Windows 或 macOS 上准备 Go 1.26+、Python 3 和 Node.js。仓库已包含插件依赖的构建结果；如果修改了 `crypto.mjs`，先运行 `npm ci` 和 `npm run bundle`。

在项目根目录执行：

```sh
go test ./...
python scripts/package.py
node --test --test-concurrency=1 tests/*.test.mjs
```

构建产物位于 `dist/`。程序未做发布者签名或 Apple 公证，请核实来源并遵守设备管理要求。

| 适用场景 | 0.16.1 安装包 |
| --- | --- |
| Windows x64 | `LutraDesign-0.16.1-Windows-x64.zip` |
| macOS 通用版 | `LutraDesign-0.16.1-macOS-Universal.zip` |
| 双平台团队分发 | `LutraDesign-0.16.1-Team.zip` |

`tests/standalone.test.mjs` 在临时用户目录中运行真实 stdio 进程；`tests/acceptance.test.mjs` 使用模拟 Figma 宿主。发布前仍需在目标客户端和真实 Figma 桌面版中复核连接、预览和导出。
