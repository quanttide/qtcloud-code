# qtcloud-code studio（编程云工作台）

量潮编程云的工作台（Flutter Web），左侧为侧边导航栏，右侧切页：

- 预览：用身份云账号登录（`POST /oauth/token` 账号密码换访问令牌，请求带 `Authorization: Bearer`）、填服务地址，选择代码库、交付物与交付物内的 HTML 文件，通过 iframe（`srcdoc` + `sandbox="allow-scripts"`）渲染；
- 架构：只靠分层表达的四层系统架构图（谁在用 → 从哪进 → 谁在干活 → 背后靠谁），内容为从 Lite 迁入的量潮四条业务线架构图。

- 构建：`flutter build web --release`
- 分析 / 测试：`flutter analyze && flutter test`（`dart format --set-exit-if-changed lib test`）
- 接口：读取 provider 的 `/codebases`、`/codebases/{codebase}/deliverables`、`.../files` 与 `.../files/{path}`；服务地址可经 `--dart-define=QTCLOUD_CODE_API_BASE=...` 注入
- 非 Web 平台用占位组件替代 iframe

## 目录

- `lib/main.dart`：应用入口
- `lib/pages/studio_shell.dart`：侧边导航与页面切换
- `lib/pages/preview_page.dart`：预览页（服务连接、三级选择与预览）
- `lib/pages/architecture_page.dart`：架构页（分层架构图渲染）
- `lib/architecture/`：架构图契约、数据与排版
- `lib/api/code_api.dart`：provider 接口客户端与模型
- `lib/iframe/`：HTML iframe 组件（Web 实现 + 非 Web 占位）

## 边界

- 只读展示代码生成的 HTML 与系统架构图，不提供编辑、写回、提交装配与登录；
- 访问令牌与连接配置只存在当前会话内存，不落本地存储；iframe 不与主页面同源，生成的页面读不到本页凭据。
