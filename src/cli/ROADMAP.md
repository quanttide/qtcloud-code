# cli ROADMAP（业务定位与正式版规划）

> **文件分工（2026-12-29）**
> - 本 ROADMAP：CLI 为谁创造什么业务价值、支撑哪些**正式版业务结果**与正式版规划。
> - [TODO.md](TODO.md)：`app` 命令组/客户端/测试、alpha/beta 预发布任务与发布闸门。
> - 全局业务版见根 [ROADMAP.md](../../ROADMAP.md)；全局版本批次见根 [TODO.md](../../TODO.md)。

`src/cli` 是编程云命令行（Rust，包名 `qtcloud-code-cli`，二进制 `qtcloud-code`）。MVP 下它的主职责是**供 AI Agent 创建、修改、运行和发布应用**；既有质量分析与取证命令保留为开发辅助。

## 1. 业务定位

- 对 **AI Agent / 开发者**：用命令行完成应用生命周期——`create → pull → 生成/修改 app.yaml 与代码 → validate → push → run`，用户确认后 `publish`；
- 对 **已有开发辅助用户**：保留 `audit / review / reflect / assess / scaffold / refactor / contract`，不占 MVP 主链路；
- 输出面向 Agent 可读：保留服务端错误 `code`/`message`、非零退出码与 `--json`。

## 2. 不可越过的业务边界

1. **不绕过 Provider**：CLI 只与 Provider 接口交互，不直连 pi、Runner 存储或其他 provider 的桶。
2. **不自动发布**：`push` 只写草稿；`publish` 是单独动作，避免 AI 误发布。
3. **不在 CLI 里实现代码编辑/业务逻辑**：代码由 AI 在本地工作目录生成，CLI 只负责拉取、校验与推送。
4. **既有质量工具不被 MVP 改写**：新增 `app` 命令组是兼容增量。

## 3. 已发布事实基线

- 最新已发布 tag `cli/v0.4.0-alpha.2`；版本字段 `Cargo.toml` = `0.4.0-alpha.5`（`app` 命令组已实现，未发 tag/未发布 crates）。
- 已有：audit / review / reflect / assess / scaffold / refactor / contract，以及 `app create/list/pull/push/validate/run/publish` 与 Provider 客户端；`v0.4.0-alpha.5` 待真实联调与打 tag 发布（需用户发令）。

## 4. 正式版规划（业务结果；版本号为建议，由用户拍板）

| 正式版（建议） | 支撑的业务结果（根 `v0.1.0`） | CLI 承担的业务职责 | 业务验收 |
| :-- | :-- | :-- | :-- |
| **`cli/v0.4.0`** | **MVP 成立**：AI Agent 可经 CLI 创建、修改、运行、发布应用 | `app` 命令组 `create / list / pull / push / validate / run / publish`；Provider 客户端、鉴权与可读错误 | mock/集成测试覆盖命令与错误分支；对本地或预发布 Provider 跑通 `class-manager` 全流程；`cargo test` 全绿 |
| **`cli/v0.5.0`**（需发令） | 应用生命周期增强（如发布版本查看等，随 Provider/Runner 能力） | 视后续契约新增只读命令 | MVP 后另行定义，不提前承诺 |

正式版准入遵循根 [ROADMAP.md](../../ROADMAP.md) §5：客观测试验收、契约冻结、安全隔离、版本事实一致、用户发令。

## 5. 业务纪律

- 基址默认 `https://api.quanttide.com/qtcloud-code`，可用 `--base-url` 或环境变量覆盖；服务间凭据用身份云服务令牌（`Authorization: Bearer`，scope `code:provider`）。
- `app pull/push/validate` 操作应用绑定的代码库（`codebase`）；对使用者只暴露应用，代码库是代码层的承载概念。
- 版本号与 `cli/*` tag 由用户拍板；规划轮不改版本字段、不发版。

## 6. 破坏性边界（留 `cli/v0.5.0` 或后续主版本，需发令）

移除既有辅助命令或改变其参数/退出码/JSON 契约；改变 `app` 命令名或输出结构不保留兼容。新增命令与可选输出为兼容增量。

## 7. 规划正本关系

本文件是 CLI 业务/正式版规划；命令/客户端/测试与预发布节奏在 [TODO.md](TODO.md)；全局业务与技术见根 [ROADMAP.md](../../ROADMAP.md)、[TODO.md](../../TODO.md)。分歧以用户最新拍板与已发布 tag 为准。
