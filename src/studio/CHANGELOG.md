# Changelog

本 scope 为 `studio`（编程云工作台），版本号与 tag 由用户定；发布走 `studio/*` tag。

## [0.1.0-alpha.1] — 2026-12-19

### Added

- 初始化 Flutter Web 工作台：连接 provider（服务地址 + `X-Qtcloud-Code-Token`），选择代码库、交付物与交付物内的 HTML 文件，在 iframe 中渲染代码生成的 HTML
- `lib/api/code_api.dart`：代码库/交付物/文件读取客户端；`lib/iframe/`：Web 端 `platformViewRegistry` + `iframe`（`sandbox="allow-scripts"`），非 Web 平台占位
- 测试：首页渲染与连接后加载预览（注入假客户端）
