# qtcloud-code

量潮编程云：**AI 写应用，用户提要求，应用能运行。**

MVP 只做三个核心功能：**创建应用、修改应用、运行应用**。两个基本概念：**代码库（Codebase）**保存源码与 `app.yaml` 结构声明，**应用（Application）**引用代码库并承接运行、发布与记录归属。编程云不依赖办公云。

## 端位

| 目录 | 说明 |
| :-- | :-- |
| `src/provider/` | 服务端（Go）：代码库、应用、发布快照、assistant 会话（接 qtcloud-pi） |
| `src/runner/` | 运行环境（Go，规划中）：运行草稿/发布快照 + manifest + 记录 CRUD + 表单/表格 |
| `src/lite/` | 用户入口（Vite + React）：应用列表 → 应用详情（对话 + 预览 + 发布） |
| `src/cli/` | 命令行（Rust）：供 AI Agent 创建、修改、运行、发布应用；保留质量分析辅助命令 |
| `src/studio/` | 内部预览/调试工作台（Flutter Web）：侧边导航「预览」「架构」 |
| `src/site/` | 介绍页（Vite + React）：定位与三个核心功能 |
| `docs/` | 文档站（四分区：intro / user-guide / dev-guide / api-references） |

## 规划与文档

- 业务与正式版规划：`ROADMAP.md`；技术实现与预发布节奏：`TODO.md`；各端同名文件分工一致。
- 文档入口：`docs/index.md`（线上文档站由 `docs/` 构建）。
- MVP 验收：用户提出「做一个班级管理应用」，AI 能生成一个可以管理班级、登记学员、查询记录的应用，并发布给真实用户使用。

> 当前处于从旧「代码库 → 交付物 → 契约」模型向 MVP 面升级的迁移期：旧接口冻结不扩展，验收后删除；具体状态见 `docs/dev-guide/index.md`。
