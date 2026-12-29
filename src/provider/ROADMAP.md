# provider ROADMAP（业务定位与正式版规划）

> **文件分工（2026-12-29）**
> - 本 ROADMAP：provider 为谁创造什么业务价值、支撑哪些**正式版业务结果**、已发布事实与正式版规划。
> - [TODO.md](TODO.md)：资源/字段/端点/鉴权契约、模型与存储、alpha/beta 预发布任务、测试与迁移。
> - 全局业务版见根 [ROADMAP.md](../../ROADMAP.md)；全局版本批次见根 [TODO.md](../../TODO.md)。

`qtcloud-code` 服务端（`src/provider/`，Go，根路径 REST）。它维护**代码库（Codebase）**与**应用（Application）**两个基本概念，是 AI 对话修改代码、应用运行与发布的承载方；自身不提供界面。

## 1. 业务定位

- **代码库**保存源码与 `app.yaml`，是 AI 与开发者写代码的地方；
- **应用**引用一个代码库，保存运行状态、预览/访问地址与发布指针，是发布与记录归属的单元；
- 承接 assistant 会话，让 AI 基于代码库文件与结构声明生成/修改，并写回草稿；
- 执行 `run` / `publish` 动作：返回 Runner 预览地址，冻结发布快照并返回访问链接。

**边界**：不做界面（Lite/Studio/CLI）；不执行应用代码（Runner）；不做构建/测试流水线与 git；不保存对话消息历史；不依赖办公云。

## 2. 为谁创造价值

| 调用方 | provider 提供的价值 |
| :-- | :-- |
| **普通用户（经 Lite）** | 应用列表、创建与详情数据；对话修改后的代码写回草稿；预览与发布链接 |
| **AI Agent / 开发者（经 CLI）** | 稳定的代码库文件接口与应用生命周期接口，支持 `app` 命令组闭环 |
| **Runner** | 只读的草稿与发布快照内容、应用 manifest 与元数据 |
| **业务验收（内部）** | 发布快照不可变、草稿与线上隔离、记录按应用隔离 |

## 3. 已发布事实基线

- 最新预发布 `provider/v0.1.0-alpha.9`（已部署）：代码库文件直挂、`applications`、`run` / `publish`、内部只读内容接口、assistant `codebase` 上下文、身份云服务 JWT、file/OSS 存储、`QTCLOUD_CODE_RUNNER_BASE_URL`。
- 尚无正式版。
- 已知阻断：鉴权只认服务 JWT，Lite/Studio 用户登录令牌尚未接入（`v0.1.0-alpha.10` 待办）；assistant 线上链路未回读。
- 旧面 `deliverable` / `contract` / `verification` / `submit` 冻结，不再扩展，MVP 验收后删除。

## 4. 正式版规划（业务结果；版本号为建议，由用户拍板）

| 正式版（建议） | 支撑的业务结果（根 `v0.1.0`） | provider 承担的业务职责 | 业务验收 |
| :-- | :-- | :-- | :-- |
| **`v0.1.0`** | **MVP 成立**：AI 创建/修改应用并可运行、发布 | 代码库文件直挂；应用模型与 `run` / `publish`；assistant 改为 `codebase` 上下文；发布前校验 manifest、入口与相对依赖；发布快照不可变 | 集成测试覆盖新面全路由与鉴权矩阵；`class-manager` 经 provider 完成创建→对话写回→预览→发布；草稿修改不影响已发布快照 |
| **`v0.2.0`**（需发令） | **应用可持续演进**（候选：Gitea 作为代码库正本方案 B、发布版本回退） | 代码库绑定 Gitea repo/ref、发布记不可变 ref；破坏性契约收口 | MVP 验收后另行定义，不提前承诺 |

正式版准入遵循根 [ROADMAP.md](../../ROADMAP.md) §5：客观测试验收、契约冻结、安全隔离、版本事实一致、用户发令。

## 5. 业务与安全纪律（provider 侧不可让步项）

1. **两个概念不合并**：代码库存源码与 `app.yaml`，应用引用代码库并承接发布与数据归属；不把交付物、契约、校验结果重新暴露到新主链路。
2. **草稿与发布隔离**：写入只改代码库草稿；发布冻结为不可变快照；再次发布生成新版本并切换访问快照。
3. **记录归应用**：`applications/<应用>/records/`；草稿预览与发布快照读写同一份记录，按应用隔离。
4. **自包含与内容交付**：MVP 发布快照由 provider 自己保存；对外读路径遵循学习云内容端点协议（流式、Range/304、Content-Type、路径隔离、元文件过滤）；Gitea 不设为硬依赖。
5. **鉴权**：身份云服务 JWT（`iss` 默认 `https://api.quanttide.com/qtcloud-auth`、`aud: qtcloud-code`、scope `code:provider`）；未配置鉴权不挂业务路由；凭据不下发客户端。
6. **存储边界**：只读写自己的桶；不直连其他 provider 存储；pi 与 Gitea（后续）凭据只留服务端。

## 6. 破坏性边界（统一留 `v0.2.0`，启动需用户确认）

删除旧 `deliverable` / `contract` / `verification` / `submit` 面（如未在 MVP 验收后清理）；引入 Gitea 作为代码库正本并改变发布坐标语义；不兼容的存储布局或字段变更。

## 7. 规划正本关系

本文件是 provider 业务/正式版规划；实现级契约与预发布节奏在 [TODO.md](TODO.md)；全局业务与技术见根 [ROADMAP.md](../../ROADMAP.md)、[TODO.md](../../TODO.md)。分歧以用户最新拍板与已发布 tag 为准。
