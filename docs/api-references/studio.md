# studio 页面参考

`src/studio`（`qtcloud_code_studio`，Flutter Web）是编程云工作台，线上地址 <https://studio.code.cloud.quanttide.com>。MVP 目标下它是**内部预览/调试工具**，不作为用户主入口；保留左侧侧边导航的「预览」与「架构」两页。工程实现见 [studio 开发指南](../dev-guide/studio.md)。

## 外壳与导航

```text
+----------------------+-------------------------------------------+
| 编程云工作台          |                                           |
|                      |                                           |
| [ 预览 ]             |             当前页面内容                   |
| [ 架构 ]             |                                           |
|                      |                                           |
+----------------------+-------------------------------------------+
```

- 导航栏固定宽 200，标题「编程云工作台」，两个目的地「预览」「架构」，选中项高亮；
- 右侧用 `IndexedStack` 保留两页状态；两页各自带 `AppBar`（「量潮编程云工作台 · HTML 预览」/「架构」）；
- 迁移到 MVP 面后，「预览」页可改为输入应用名并展示 Runtime 的 `preview_url`，不再依赖代码库/交付物三级选择。

## 预览页（当前实现）

```text
+-----------------------------------------------------------------+
| 量潮编程云工作台 · HTML 预览                                     |
+-----------------------------------------------------------------+
| 服务地址 [ https://api.quanttide.com/qtcloud-code        ]      |
| 身份云账号 [           ] 身份云密码 [ ******** ] [ 登录 ]        |
| [ 连接并加载 ]                                                   |
| 已登录身份云：alice                         [ 退出登录 ]          |
+-----------------------------------------------------------------+
| 代码库 [ ... ▼ ]  交付物 [ ... ▼ ]  HTML 文件 [ ... ▼ ]          |
+-----------------------------------------------------------------+
| 错误提示（如有）                                                 |
+-----------------------------------------------------------------+
| iframe 预览（或「选择交付物中的 HTML 文件后在此渲染。」）         |
+-----------------------------------------------------------------+
```

- 登录调用身份云 `POST /oauth/token`（`grant_type=password`），令牌只保留在当前会话内存；
- 「连接并加载」依次拉代码库、交付物与 `.html` / `.htm` 文件并默认选中第一项；
- 预览在 iframe 中渲染：`srcdoc` 为文件正文，`sandbox="allow-scripts"`；非 Web 平台显示占位文本；
- 当前仍消费 provider 的旧 `/codebases*` 接口；迁移后改为应用预览。

## 架构页

- 展示「量潮四条业务线：四层依赖」：谁在用 → 从哪进 → 谁在干活 → 背后靠谁；
- 客户端层分四个虚线框：量潮课堂（qtclass）、量潮数据（qtdata）、量潮云（qtcloud）、量潮咨询（qtconsult）；组内与未分组层节点均恒排一行；
- 每个节点三行文案：中文名、括号真名、一句通俗解释；域名与接口路径在悬停提示（Tooltip）中；
- 画布可横向滚动并保持字号；数据内置在 `lib/architecture/architecture_data.dart`，不请求接口。

## 消费的接口

| 动作 | 接口 |
|:-----|:-----|
| 身份云登录 | `POST https://api.quanttide.com/qtcloud-auth/oauth/token`（可经 `QTCLOUD_AUTH_BASE` 覆盖） |
| 列代码库（当前旧面） | `GET /codebases` |
| 列交付物（当前旧面） | `GET /codebases/{codebase}/deliverables` |
| 列文件（当前旧面） | `GET /codebases/{codebase}/deliverables/{deliverable}/files` |
| 读文件（当前旧面） | `GET /codebases/{codebase}/deliverables/{deliverable}/files/{path}` |

provider 基址默认 `https://api.quanttide.com/qtcloud-code`，可经 `QTCLOUD_CODE_API_BASE` 覆盖。接口语义见 [provider 接口参考](provider.md)。
