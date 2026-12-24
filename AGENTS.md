# LutraDesign

- 在本项目中，所有 Figma 操作和真机验收只通过 LutraDesign 本机服务与自研插件完成。禁止调用官方 Figma MCP，也不要在本机插件未连接时回退到它。
- 日常使用 LutraDesign Local。LutraDesign Lab (测试) 仅用于隔离的开发环境。通过 lutradesign_status 与 lutradesign_selection 确认当前会话和目标。
- 验收报告区分模拟宿主与真实 Figma 桌面插件，区分直接调用本地服务与通过 Codex 注册的服务。不要把生成的配对材料提交到仓库。
