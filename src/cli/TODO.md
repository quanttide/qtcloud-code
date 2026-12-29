# cli TODO（技术实现与预发布任务）

> **分工（2026-12-29）**：本文件承载 CLI **技术实现与预发布任务**；业务结果与正式版准入见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)，全局版本批次见根 [TODO.md](../../TODO.md)。

## 当前基线

- 版本：`Cargo.toml` = `0.4.0-alpha.5`；最新 tag 仍为 `cli/v0.4.0-alpha.2`（新 tag/发布按发布动作处理）。
- 已有：audit / review / reflect / assess / scaffold / refactor / contract，以及 `app` 命令组（create / list / pull / push / validate / run / publish）与 Provider 客户端。

## 目标命令组与契约

- `app create <name> --title "班级管理" [--description "..."]` → `POST /applications`
- `app list` → `GET /applications`
- `app pull <app> <dir>` → `GET /applications/{app}` 取 `codebase`，再 `GET /codebases/{codebase}/files*`
- `app push <app> <dir>` → `PUT /codebases/{codebase}/files/{path...}`（只写草稿）
- `app validate <app> [<dir>]` → 本地 manifest 与文件清单校验
- `app run <app>` → `POST /applications/{app}/run`，打印预览地址
- `app publish <app>` → `POST /applications/{app}/publish`，打印版本号与访问链接
- 通用：`--base-url` / `QTCLOUD_CODE_API_BASE`（默认 `https://api.quanttide.com/qtcloud-code`）、`--token` / 环境变量服务令牌、`--json`；错误保留服务端 `code`/`message` 并以非零码退出。

## 预发布任务

### `v0.4.0-alpha.3`：客户端与创建/列表

- [x] `app` 命令组骨架与 Provider 客户端（基址解析、`Authorization: Bearer`、错误映射、`--json`）
- [x] `app create` 对接 `POST /applications`；`app list` 对接 `GET /applications`
- [x] mock / fake HTTP 测试覆盖成功与错误分支

### `v0.4.0-alpha.4`：拉取、推送与校验

- [x] `app pull`：读应用绑定 `codebase`，下载 `app.yaml` 与草稿文件到本地目录（路径安全）
- [x] `app push`：上传本地文件到代码库草稿（不改发布快照）
- [x] `app validate`：校验 manifest（实体/字段/视图）与入口 `index.html`、相对依赖
- [x] 测试：pull/push/validate 与本地 manifest 校验矩阵

### `v0.4.0-alpha.5`：运行、发布与文档

- [x] `app run` 输出预览地址；`app publish` 输出版本号与访问链接
- [x] 完整 mock 测试（create/pull/push/validate/run/publish 与错误分支）
- [x] 文档同步：`docs/dev-guide/cli.md`、`docs/api-references/cli.md`、README
- [ ] 闸门：`cd src/cli && cargo fmt --check && cargo test` 已绿；`cargo clippy --all-targets -- -D warnings` 仍受既有模块（audit/config/contract/detector/refactor/scaffold 等）历史警告影响，新增 `src/app` 无 clippy 警告（基线债务待另行清理）

### `v0.4.0-alpha.5`：发版与真实联调

- [ ] 闸门：`cd src/cli && cargo fmt --check && cargo test`（历史模块 clippy 债务另行清理）
- [ ] 真实服务令牌联调预发布：`app create → list → pull → validate → push → run → publish`（class-manager）
- [ ] 明确服务令牌获取方式：文档写清 `client_credentials` 换取步骤，或评估在 CLI 增加客户端凭据换取/自动续期（若加代码则另起 `v0.4.0-alpha.6`）
- [ ] 打 tag `cli/v0.4.0-alpha.5` 并触发 crates.io 发布（发布动作，需用户发令）

### 发布与收口

- [ ] CHANGELOG 定版；tag 触发 CLI 发布流水线（按现有约定）

## 阻塞缺陷（CLI 侧）

- `push` 自动触发发布，或 `publish` 在未确认时被调用。
- 错误信息丢弃服务端 `code`/`message` 或退出码为 0。
- 令牌被打印到 stdout/日志或写入仓库；`--json` 输出混入非 JSON 文本。
- `pull/push` 路径穿越或把文件写到目标目录之外。
