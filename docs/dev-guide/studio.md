# studio 开发指南

`src/studio` 是编程云工作台（Flutter Web，包名 `qtcloud_code_studio`）。MVP 目标下它**不是用户主入口**，定位为内部预览/调试工具：保留侧边导航与「预览」「架构」两页；用户主流程在 Lite 与 CLI。

## 定位与边界

- 「预览」页使用身份云账号登录后连接 provider，只读预览应用/交付物 HTML；
- 「架构」页保留量潮四条业务线四层架构图，作为内部认知资料；
- 不提供编辑、写回、发布与令牌持久化；令牌只在当前会话内存；
- 不直连 OSS，只经 provider 读取；iframe 与主页面不同源，生成的页面读不到本页凭据；
- 不作为 MVP 验收路径：MVP 验收走 Lite/CLI + Runtime。

## 当前目录

```text
src/studio/
├── lib/main.dart                     应用入口，home 为 StudioShell
├── lib/pages/studio_shell.dart       侧边导航与 IndexedStack 切页
├── lib/pages/preview_page.dart       预览页：登录、连接、三级选择与 iframe
├── lib/pages/architecture_page.dart  架构页：分层图排版与渲染
├── lib/architecture/                 架构图契约、数据与排版
├── lib/auth/auth_api.dart            身份云账号密码登录（POST /oauth/token）
├── lib/api/code_api.dart             provider 接口客户端与模型
├── lib/iframe/                       HTML iframe 组件（Web 实现 + 非 Web 占位）
└── test/                             契约、排版、回源守卫与 widget 测试
```

## 当前实现要点

### 侧边导航外壳

`StudioShell` 用 `Row` 组织：左侧固定宽 200 的 `_Sidebar`（标题「编程云工作台」，两个目的地「预览」「架构」，选中项高亮），右侧 `Expanded` 内用 `IndexedStack` 保留两页状态。各页自带 `Scaffold` 与 `AppBar`。

### 预览页

- `AuthApi.login` 向 `POST <defaultAuthBase>/oauth/token` 提交 `grant_type=password`；`QTCLOUD_AUTH_BASE` 可覆盖，默认 `https://api.quanttide.com/qtcloud-auth`；`502/503/504` 提示认证服务唤醒，账号或密码错误与停用账号有明确文案；
- `HttpCodeClient(baseUrl, token)` 默认基址来自 `QTCLOUD_CODE_API_BASE`（默认 `https://api.quanttide.com/qtcloud-code`）；未登录提示先登录；
- 连接后依次拉取代码库、交付物与 `.html` / `.htm` 文件并默认选中第一项；Web 端用 `platformViewRegistry` 创建 `HTMLIFrameElement`（`srcdoc` + `sandbox="allow-scripts"`），非 Web 平台占位；
- 迁移到 MVP 后，这一页可改为预览某个 App 的 `preview_url`，无需在 Studio 内重复文件选择。

### 架构页

- 数据与契约在 `lib/architecture/architecture_data.dart`：`ArchitectureDiagram → ArchitectureColumn / ArchitectureGroup / ArchitectureNode`，节点含 `name` / `detail` / `meta` / `style`；
- 排版在 `architecture_layout.dart`：节点 210×92、间隔 26、分组框与组内节点恒排一行，输出绝对坐标；
- `ArchitecturePage` 用 `CustomPaint` 画标题、层名与虚线分组框，用 `Positioned` 摆节点卡片，技术标识放 `Tooltip`。

## 测试

```bash
cd src/studio
dart format --set-exit-if-changed lib test
flutter analyze
flutter test
```

- `test/widget_test.dart`：默认预览页、侧边导航切换、注入假客户端加载预览；
- `test/architecture_test.dart`：架构图契约与排版；
- `test/architecture_source_test.dart`：回源 qtclass / qtcloud / qtconsult / qtcloud-data 仓校验事实（源仓不在时跳过）。

## 构建与发布

- Web 构建：`flutter build web --release --dart-define=APP_VERSION=<版本>`；
- `.github/workflows/release-studio.yml`：改动 `src/studio/**` 跑格式、分析、测试门禁；推 `studio/*` tag 构建并上传 OSS 桶 `qtcloud-code-studio`，刷新 CDN；
- 域名 `studio.code.cloud.quanttide.com`，基础设施见 `manifests/terraform/studio.tf`。
