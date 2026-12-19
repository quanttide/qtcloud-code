# qtcloud-code studio（编程云工作台）

量潮编程云的工作台（Flutter Web），首个 alpha 提供代码生成 HTML 的预览能力：配置服务地址与 `X-Qtcloud-Code-Token`，选择代码库、交付物与交付物内的 HTML 文件，通过 iframe（`srcdoc` + `sandbox="allow-scripts"`）渲染。

- 构建：`flutter build web --release`
- 分析 / 测试：`flutter analyze && flutter test`（`dart format --set-exit-if-changed lib test`）
- 接口：读取 provider 的 `/codebases`、`/codebases/{codebase}/deliverables`、`.../files` 与 `.../files/{path}`；服务地址可经 `--dart-define=QTCLOUD_CODE_API_BASE=...` 注入
- 非 Web 平台用占位组件替代 iframe

## 目录

- `lib/main.dart`：应用入口
- `lib/api/code_api.dart`：provider 接口客户端与模型
- `lib/iframe/`：HTML iframe 组件（Web 实现 + 非 Web 占位）
- `lib/pages/preview_page.dart`：预览页（服务连接、三级选择与预览）

## 边界

- 只读展示代码生成的 HTML，不提供编辑、写回、提交装配与登录；
- 令牌与连接配置只存在当前会话，不落本地存储；iframe 不与主页面同源，生成的页面读不到本页凭据。
