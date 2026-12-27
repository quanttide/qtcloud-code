# studio ROADMAP

qtcloud-code studio（`src/studio/`，Flutter Web）。当前版本 `0.1.0-alpha.3`：初始化工作台，提供侧边导航、代码生成 HTML 的只读预览与系统架构图。侧边导航包含「预览」与「架构」两页。

## v0.1.0：工作台（HTML 预览 + 系统架构）

### 做

| 项 | 验收 |
|:---|:-----|
| 侧边导航 | 左侧固定侧边导航栏，切换「预览」与「架构」两页；当前页高亮 |
| 连接与选择 | 身份云账号登录（`POST /oauth/token`，`Authorization: Bearer`）并填服务地址；列代码库、交付物与 HTML 文件并逐级选择 |
| iframe 预览 | Web 端用 `iframe`（`srcdoc` + `sandbox="allow-scripts"`）渲染交付物 HTML；非 Web 平台给出占位 |
| 系统架构 | 承接 Lite 迁入的四层架构图（四条业务线、四层依赖、客户端虚线分区），节点三行文案与悬停技术标识保持原口径 |
| 部署与门禁 | `flutter analyze`、`flutter test`、`dart format` 全过；`studio/*` tag 构建 Web 版上传 `qtcloud-code-studio` 桶并刷新 CDN |

### 不做

- 不做代码编辑、写回、提交装配与对话；
- 不做账号注册、令牌持久化（登录态只在当前会话内存）；
- 不做多文件相对资源解析（留给 provider v0.2.0 预览增强）。

### 约束

- 只经 provider 文件接口读取，不直连 OSS；
- 凭据只存在当前会话，不进入 URL，不写入本地存储；iframe 不与主页面同源。
