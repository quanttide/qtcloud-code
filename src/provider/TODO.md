# provider TODO（技术实现与预发布任务）

> **分工（2026-12-29）**：本文件承载 provider **技术实现与预发布任务**（模型/端点/存储/测试/迁移/alpha-beta）；业务结果与正式版准入见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)，全局版本批次见根 [TODO.md](../../TODO.md)。

## 当前基线

- 版本：`0.1.0-alpha.9`（`provider/v0.1.0-alpha.9`）；无常驻版本文件，以 CHANGELOG 定版。
- 已有：`codebase` 与代码库文件直挂、`applications`、`run` / `publish`、内部只读内容接口、assistant `codebase` 上下文、身份云服务 JWT、file/OSS 存储，以及冻结的旧面 `codebase → deliverable → files`、`/contract`、`verification`、`submit`。
- 旧面冻结，不再扩展；MVP 验收后删除。

## 目标契约（v0.1.0 兼容增量）

- **代码库文件直挂**：`GET /codebases/{codebase}/files`、`GET/PUT/DELETE /codebases/{codebase}/files/{path...}`（`ETag`/`If-Match`、单文件 16 MiB、路径拒绝空段/`.`/`..`/反斜杠；写 `app.yaml` 校验 manifest）。
- **应用**：`GET/POST /applications`、`GET/DELETE /applications/{app}`；字段 `name/title/description/codebase/manifest/status/preview_url/access_url/published/created_at/updated_at`；`codebase` 缺省等于 `name`，不存在则一并创建；删除应用不删除代码库。
- **运行/发布**：`POST /applications/{app}/run` 返回 Runner 预览地址；`POST /applications/{app}/publish` 冻结绑定代码库当前草稿到 `applications/<app>/published/<version>/`，更新发布指针，返回 `{app, version, url, published_at}`。
- **发布前检查**：`app.yaml` 合法且 `name` 与应用一致；入口 `index.html` 存在；入口引用的相对路径资源存在（文本匹配，不执行脚本；Runner 运行时注入的 `__sdk.js` 与 `__views/` 除外）。
- **assistant**：请求体 `{message, codebase}`；`GET .../codebase/changes?codebase=`；`POST .../codebase/apply`（`{codebase}`）；同步 `codebases/<codebase>/files/`。
- **Runner 内容来源**：Provider 提供内部只读内容接口（服务令牌鉴权），供 Runner 按应用读取绑定代码库草稿、发布快照与 `manifest`；凭据只留 Provider。
- **配置**：新增 `QTCLOUD_CODE_RUNNER_BASE_URL`；未配置 `QTCLOUD_PI_BASE_URL` 时 assistant 不启用。

## 预发布任务

### `v0.1.0-alpha.6`：应用闭环

- [x] `/codebases/{codebase}/files` 直挂文件路由与 handler（列表/读/写/删，`If-Match`、16 MiB、元文件不特殊处理；写 `app.yaml` 校验 manifest，`internal/manifest`）
- [x] `applications` 集合与 CRUD、缺省同名 codebase 绑定、`manifest` 解析与 `422 invalid_manifest`
- [x] `run` / `publish` 动作实现与 `QTCLOUD_CODE_RUNNER_BASE_URL` 配置；publish 快照冻结、版本递增、发布指针更新
- [x] 内部只读内容接口（供 Runner 读取绑定代码库草稿、发布快照与 `manifest`，服务令牌鉴权）
- [x] 发布前静态依赖检查（入口存在、入口引用的相对路径资源存在）
- [x] assistant 会话与写回改 `codebase` 上下文（`codebase/changes`、`codebase/apply`，同步路径 `codebases/<codebase>/files/`）
- [x] 测试：新增/修改 handler 单测与端到端（代码库文件、applications、assistant 写回、run/publish、鉴权矩阵、路径安全、发布后草稿隔离）；旧面测试保留至验收后
- [x] 闸门：`cd src/provider && gofmt -l . && go vet ./... && go test ./...`

### `v0.1.0-alpha.7`：验收加固与收尾

- [x] 发布依赖检查与异常错误码补测（`422 invalid_manifest`、`400 invalid_request`、`409 etag_mismatch`、`413`、`502`）
- [x] `APIDOC`：`docs/api-references/provider.md` 与实现对齐（目标面从「待实现」改为已实现）
- [x] CHANGELOG 定版；tag 触发 `deploy-provider.yml` 并线上回读
- [x] 网关登记新增路由（`/applications*`、`/codebases/{codebase}/files*`、`/internal/*`、assistant `codebase/*`）并线上回读为鉴权 401（2026-12-29 已建 15 条并 DeployApi RELEASE，回读均为 401；网关路径参数 `{path}` 仅单段，多段路径以 `%2F` 编码）

### `v0.1.0-alpha.8` / `alpha.9`：Runner 接入修正

- [x] 部署注入 `QTCLOUD_CODE_RUNNER_BASE_URL=https://run.code.cloud.quanttide.com`（`provider.tf` + `runner_base_url` 变量）
- [x] 发布前入口依赖检查忽略 Runner 注入路径（`__sdk.js`、`__views/`）并补测试
- [x] 预发布线上验证：`run`/`publish` 产出 `run.code.cloud.quanttide.com` 链接，`class-manager` 发布成功

### `v0.1.0-alpha.10`：用户令牌与验收准备

- [ ] 鉴权接入身份云用户登录令牌（Lite/Studio）：在 `internal/auth` 增加用户令牌验签分支（JWKS + `iss` + `sub`），与现有服务令牌（`aud: qtcloud-code`、scope `code:provider`）并存；不向浏览器下发服务凭据，不降级为共享密钥；若改为 BFF 方案需先定案并同步 Lite/Studio/文档
- [ ] 测试：用户令牌 / 服务令牌 / 过期 / 伪造 / 缺失矩阵，scope 不足语义与 Lite/Studio 错误码对齐
- [ ] assistant 线上闭环回读：确认 provider → pi（`QTCLOUD_PI_BASE_URL` 内网可达）、会话创建、SSE、`codebase/changes`、`codebase/apply` 写回均成立并记录证据
- [ ] 与 Lite/Studio 联调：登录后创建应用/读取应用/对话写回/预览/发布全链路返回预期状态
- [ ] 闸门：`cd src/provider && gofmt -l . && go vet ./... && go test ./...`；tag 触发 `deploy-provider.yml` 并线上回读

### 验收后清理（另立批次，MVP 验收后执行）

- [ ] 删除 `deliverable` / `contract` / `verification` / `submit` 面与对应测试、README/metadata 旧字段
- [ ] 删除 `internal/contract` 等旧模块；确认无客户端再调用旧路径

### 后续（`v0.2.0` 候选，需用户发令）

- [ ] Gitea 作为代码库正本（方案 B）：`repo` / 分支绑定、发布记不可变 ref、网关与写入机器人就绪后实施
- [ ] 发布版本回退接口

## 阻塞缺陷（provider 侧）

- 发布快照可被草稿修改影响；跨应用读写文件；发布缺少/未校验 manifest、入口或相对依赖仍成功。
- 未配置鉴权时业务路由可达；服务令牌或 pi/Gitea 凭据下发给客户端或生成的应用。
- 写回失败却返回成功或丢失文件；`app.yaml` 不合法仍写回。
