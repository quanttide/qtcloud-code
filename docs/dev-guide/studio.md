# studio 开发指南

`src/studio` 是编程云工作台（Flutter Web，包名 `qtcloud_code_studio`）：左侧侧边导航栏，右侧切页，当前包含「预览」与「架构」两页。页面参考见 [studio 页面参考](../api-references/studio.md)。

## 定位与边界

- 「预览」页登录身份云账号并连接 provider，选择代码库、交付物与交付物内 HTML 文件，在 iframe 中只读渲染；
- 「架构」页展示从 Lite 迁入的量潮四条业务线四层架构图；
- 不提供编辑、写回、提交装配与令牌持久化；身份云令牌只保留在当前会话内存；
- 不直连 OSS，只经 provider 文件接口读取；iframe 与主页面不同源，生成的页面读不到本页凭据。

## 目录

```text
src/studio/
├── lib/main.dart                     应用入口，home 为 StudioShell
├── lib/pages/studio_shell.dart       侧边导航与 IndexedStack 切页
├── lib/pages/preview_page.dart       预览页：登录、连接、三级选择与 iframe
├── lib/pages/architecture_page.dart  架构页：分层图排版与渲染
├── lib/architecture/                 架构图契约、数据与排版
│   ├── architecture_data.dart        节点/列/分组/图模型与 providerArchitecture
│   └── architecture_layout.dart      纯 Dart 排版计算（与 Lite 原版同口径）
├── lib/auth/auth_api.dart            身份云账号密码登录（POST /oauth/token）
├── lib/api/code_api.dart             provider 接口客户端与模型
├── lib/iframe/                       HTML iframe 组件（Web 实现 + 非 Web 占位）
└── test/                             契约、排版、回源守卫与 widget 测试
```

## 侧边导航外壳

`StudioShell` 用 `Row` 组织：左侧固定宽 200 的 `_Sidebar`（标题「编程云工作台」，两个目的地「预览」「架构」，选中项高亮并带 `Semantics(selected: true)`），右侧 `Expanded` 内用 `IndexedStack` 保留两页状态。侧边栏不提供顶栏，各页自带 `Scaffold` 与 `AppBar`。

## 预览页

- **登录**：`AuthApi.login(username, password)` 向 `POST <defaultAuthBase>/oauth/token` 提交 `grant_type=password`、`username`、`password`；`QTCLOUD_AUTH_BASE` 可经 `--dart-define` 覆盖，默认 `https://api.quanttide.com/qtcloud-auth`。`502/503/504` 提示「认证服务正在唤醒」，`invalid_grant` / `invalid_request` 提示账号或密码错误，`account_disabled` 提示账号停用。
- **连接**：`HttpCodeClient(baseUrl, token)` 默认基址来自 `QTCLOUD_CODE_API_BASE`（默认 `https://api.quanttide.com/qtcloud-code`）；未登录且未注入假客户端时提示先登录。密码框输入后清空，令牌只在 `AuthSession` 内存中。
- **三级选择**：连接后拉 `/codebases` 并默认选中第一项，再依次拉交付物与 HTML 文件；切换代码库或交付物会重置下级选择。文件接口只保留 `.html` / `.htm`。
- **渲染**：Web 端 `HtmlFrame` 用 `ui_web.platformViewRegistry.registerViewFactory` 创建 `HTMLIFrameElement`，设置 `srcdoc` 与 `sandbox="allow-scripts"`；非 Web 平台显示占位文本。
- **错误**：`ApiException` 的 `message` 或通用「加载失败」直接显示在页面上。

## 架构页

- 数据与契约在 `lib/architecture/architecture_data.dart`：`Architecture → ArchitectureDiagram → ArchitectureColumn / ArchitectureGroup / ArchitectureNode`；节点字段 `id`、`column`、`name`、`detail`、`meta`、`style`（`solid` / `accent` / `dashed`）。当前内容为「量潮四条业务线：四层依赖」，四层 `谁在用 → 从哪进 → 谁在干活 → 背后靠谁`，四个客户端分组 `qtclass` / `qtdata` / `qtcloud` / `qtconsult`。
- 排版在 `lib/architecture/architecture_layout.dart`：常量与 Lite 原版一致（节点 210×92、间隔 26、组内边距 14、分组框行高 24、层名行高 24、层间距 42），分组框与组内节点恒排一行，未分组层节点也恒排一行；输出节点、分组框与层名的绝对坐标。
- `ArchitecturePage` 在 `CustomPaint` 上画标题、层名与虚线分组框，用 `Positioned` 摆节点卡片；每个节点三行文案（中文名、括号真名、一句通俗解释），技术标识 `meta` 放在 `Tooltip` 中。
- 画布支持横向滚动保持字号，不随窗口缩小文字。

## 测试

```bash
cd src/studio
dart format --set-exit-if-changed lib test
flutter analyze
flutter test
```

- `test/widget_test.dart`：默认预览页、侧边导航切到架构页显示节点、注入假客户端后加载预览；
- `test/architecture_test.dart`：架构图契约与排版（四层、四组、详情非空、分组同行、组内同行、服务端同行）；
- `test/architecture_source_test.dart`：把图上的域名、接口与桶名回源到 qtclass / qtcloud / qtconsult 仓的 workflow 与 README，源仓不在时跳过；qtdata 侧回源 `qtcloud-data` provider README。

## 构建与发布

- Web 构建：`flutter build web --release --dart-define=APP_VERSION=<版本>`；
- 质量门禁：`.github/workflows/release-studio.yml` 在改动 `src/studio/**` 的分支与 PR 上跑 `dart format`、`flutter analyze`、`flutter test`；
- 发布：推 `studio/*` tag 后门禁通过再构建 Web 版，上传 OSS 桶 `qtcloud-code-studio`（长缓存资源 + no-cache 入口）并刷新 CDN；域名 `studio.code.cloud.quanttide.com`，基础设施见 `manifests/terraform/studio.tf`。
