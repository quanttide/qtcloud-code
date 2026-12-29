# Changelog

本 scope 为 `studio`（编程云工作台），版本号与 tag 由用户定；发布走 `studio/*` tag。

## [0.1.0-alpha.4] — 2026-12-29

### Changed

- **预览页改为应用级预览**：登录后 `GET /applications` 列出应用，选择应用后 `GET /applications/{app}` 读取 `preview_url`，在 iframe 中打开 Runner 多文件预览；显示草稿/已发布状态与访问链接，提供预览与访问链接的新窗口入口；未运行预览时给出提示
- **接口客户端**：`CodeClient` 改为 `listApplications` / `getApplication`，模型 `Application` 容错解析；移除代码库/交付物/文件选择接口；请求头改为 `Authorization: Bearer <令牌>`，响应按 UTF-8 解码，错误本地化
- iframe 由 `srcdoc` 改为 `src`（`sandbox="allow-scripts allow-same-origin allow-forms"`）；新增新窗口打开入口；保留侧边导航「预览」「架构」、身份云登录（令牌仅内存）与测试

## [0.1.0-alpha.3] — 2026-12-27

### Changed

- **破坏性**：预览页的「访问令牌」输入改为身份云登录（账号密码 `POST /oauth/token` 换访问令牌，请求带 `Authorization: Bearer`）；令牌只在当前会话内存
- 新增 `lib/auth/auth_api.dart`（`AuthApi` 登录与错误本地化：凭据不通过、账号停用、服务唤醒提示）与测试

## [0.1.0-alpha.2] — 2026-12-19

### Added

- 左侧侧边导航栏，切换「预览」与「架构」两页
- 「架构」页：承接 Lite 迁入的四层系统架构图（`lib/architecture/` 契约、数据与排版，`lib/pages/architecture_page.dart` 渲染），保留四条业务线分组、组内一行并列与悬停技术标识
- 测试：架构图契约与排版（分组同行、组内同行、服务端同行）、回源事实守卫（自 Lite 迁入）、侧边导航切换

### Changed

- 应用入口改为 `StudioShell`，原有 HTML 预览页纳入侧边导航

## [0.1.0-alpha.1] — 2026-12-19

### Added

- 初始化 Flutter Web 工作台：连接 provider（服务地址 + `X-Qtcloud-Code-Token`），选择代码库、交付物与交付物内的 HTML 文件，在 iframe 中渲染代码生成的 HTML
- `lib/api/code_api.dart`：代码库/交付物/文件读取客户端；`lib/iframe/`：Web 端 `platformViewRegistry` + `iframe`（`sandbox="allow-scripts"`），非 Web 平台占位
- 测试：首页渲染与连接后加载预览（注入假客户端）
