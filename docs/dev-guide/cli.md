# cli 开发指南

`src/cli` 是编程云命令行（Rust，包名 `qtcloud-code-cli`，二进制 `qtcloud-code`）。MVP 目标下，它的主职责是**供 AI Agent 创建、修改、运行和发布应用**；原有 audit / review / reflect / assess 等质量工具保留为开发辅助，不占 MVP 主链路。

> **迁移状态**：`app` 命令组（create / list / pull / push / validate / run / publish）已在 `0.4.0-alpha.5` 落地（`src/cli/src/app/`：`client` / `manifest` / `commands`）；质量分析与取证命令保留。基址取 `--base-url` 或 `QTCLOUD_CODE_API_BASE`（默认 `https://api.quanttide.com/qtcloud-code`），令牌取 `--token` 或 `QTCLOUD_CODE_TOKEN`（回退 `QTCLOUD_SERVICE_TOKEN`）。

## 目标命令组：app

```bash
qtcloud-code app create <name> --title "班级管理" [--description "..."]
qtcloud-code app list
qtcloud-code app pull <app> <dir>
qtcloud-code app push <app> <dir>
qtcloud-code app validate <app> [<dir>]
qtcloud-code app run <app>
qtcloud-code app publish <app>
```

| 命令 | 对接接口 | 行为 |
|:-----|:---------|:-----|
| `app create` | `POST /applications` | 创建应用（缺省同时创建同名代码库），输出应用名与状态 |
| `app list` | `GET /applications` | 列出应用（名称、标题、状态、访问链接） |
| `app pull` | `GET /applications/{app}` + `GET /codebases/{codebase}/files*` | 先读应用绑定的 `codebase`，再下载 `app.yaml` 与草稿文件到本地目录 |
| `app push` | `PUT /codebases/{codebase}/files/{path...}` | 上传本地文件与 manifest 到绑定代码库的草稿 |
| `app validate` | 本地 manifest + `GET /applications/{app}` | 校验实体/字段/视图与文件清单 |
| `app run` | `POST /applications/{app}/run` | 触发运行并打印预览链接 |
| `app publish` | `POST /applications/{app}/publish` | 发布当前草稿并打印访问链接 |

约定：

- 基址默认 `https://api.quanttide.com/qtcloud-code`，可用 `--base-url` 或环境变量覆盖；
- 服务间凭据沿用身份云服务令牌（`Authorization: Bearer`，scope `code:provider`）；
- AI Agent 修改的是应用绑定代码库的草稿；`app` 命令组屏蔽两个概念的差异，需要时可再加 `codebase` 命令组；
- AI Agent 的典型闭环：`create → pull → 生成/修改 app.yaml 与代码 → validate → push → run`，用户确认后 `publish`；
- `push` 只写草稿，不发布；`publish` 单独动作，避免 AI 误发布；
- 错误面向 Agent 可读：保留服务端 `code` 与 `message`，退出码非零；`--json` 输出结构化结果。

## 保留的辅助命令

| 命令 | 作用 |
|:-----|:-----|
| `audit` | 代码 ↔ 测试 ↔ 文档三角对齐 |
| `review` | 规则引擎 + LLM 质量审查 |
| `reflect` | 切片、数据流、调用图、可疑行定向取证 |
| `assess` | 架构反思与功能审查事实骨架 |
| `scaffold` | 文档驱动/测试驱动骨架生成 |
| `refactor` | 符号级重命名（`--dry-run` 预览） |
| `contract` | 本地契约配置管理 |

详细说明见 `src/cli/docs/dev-guide/` 与 `src/cli/README.md`，命令参考见 [cli 命令参考](../api-references/cli.md)。

## 模块结构

```text
src/cli/src/
├── main.rs / lib.rs     入口与公开模块
├── app/                 新增：app 生命周期命令与 Provider 客户端
├── core/ / http/        新增：基址、鉴权头、错误与 JSON 输出
├── review.rs / audit.rs / contract.rs / scaffold.rs / refactor/
├── evidence.rs / llm.rs / output.rs
├── parser/ / detector/ / reflect/ / assess/
├── config.rs / walk.rs
└── tests/               集成测试
```

## 校验

```bash
cd src/cli
cargo test
cargo run -- review .
cargo run -- audit .
```

新增 `app` 命令后补 mock/fake HTTP 客户端测试，覆盖 create/pull/push/run/publish 与错误分支；命令行端到端验收可在本地起 Provider + Runner 后跑通班级管理应用。发版走 `cli/*` tag。
