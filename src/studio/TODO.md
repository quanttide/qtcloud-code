# studio TODO（技术实现与预发布任务）

> **分工（2026-12-29）**：本文件承载 Studio **技术实现与预发布任务**；业务结果与正式版准入见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)，全局版本批次见根 [TODO.md](../../TODO.md)。

## 当前基线

- 版本：`pubspec.yaml` = `0.1.0-alpha.4`；最新 tag `studio/v0.1.0-alpha.4`（已部署并线上回读）。
- 已有：`StudioShell` 侧边导航（「预览」「架构」）、身份云登录 `AuthApi`、`HttpCodeClient`（`GET /applications`、`GET /applications/{app}`）、应用级预览页（Runner `preview_url` iframe + 状态/访问链接 + 新窗口入口）、架构页与测试。

## 目标契约与页面

- 数据来源：`GET /applications`、`GET /applications/{app}` 的 `preview_url`；
- 预览页：登录 → 列出应用 → 选择应用 → 打开 `preview_url`（iframe / 新窗口），显示发布状态与访问链接（只读）；
- 保留：侧边导航「预览」「架构」与身份云登录（`POST /oauth/token`，令牌仅当前会话内存）。

## 预发布任务

### `v0.1.0-alpha.4`：应用级预览

- [x] `code_api.dart` 增加应用列表/详情调用（`/applications*`），模型容错；请求头改 `Authorization: Bearer`
- [x] 预览页改为选择应用读取 `preview_url` 渲染；移除代码库/交付物/文件选择主流程
- [x] 未登录 / 无预览地址 / 加载失败等状态与到 Runner 的新窗口入口
- [x] 测试：应用级预览、接口客户端与导航切换（注入假客户端）；保留架构测试
- [x] 闸门：`cd src/studio && dart format --set-exit-if-changed lib test && flutter analyze && flutter test`

### `v0.1.0-alpha.5`：真实登录与预览验证

- [ ] 适配 Provider `v0.1.0-alpha.10` 的用户令牌接入（或 BFF 定案）；真实账号登录后 `/applications` 返回 200
- [ ] 登录 → 选应用 → 预览 iframe / 新窗口 / 访问链接全链路验证
- [ ] 401/403/错误提示复核；测试补用户令牌路径
- [ ] 闸门：`cd src/studio && dart format --set-exit-if-changed lib test && flutter analyze && flutter test`；tag 触发 `release-studio.yml` 并线上回读

### 发布与收口

- [ ] 文档 `docs/dev-guide/studio.md`、`docs/api-references/studio.md` 与实现对齐
- [x] CHANGELOG 定版；tag 触发 `release-studio.yml` 并线上回读（`studio/v0.1.0-alpha.4`）

## 阻塞缺陷（Studio 侧）

- 编辑、写回、发布能力误入 Studio；令牌落盘或进入 iframe。
- 「架构」页或侧边导航被移除/破坏；`flutter analyze` 或测试失败仍发布。
