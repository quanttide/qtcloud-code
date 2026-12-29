# 编程云

编程云（qtcloud-code）的 MVP 只做三件事：**创建应用、修改应用、运行应用**。用户描述需求，AI 生成和维护应用，应用在运行时里真正跑起来，并可以发布成访问链接。

```text
用户 / AI Agent
   │
Lite / CLI / Studio（调试）
   │
Provider：代码库（源码与 app.yaml）、应用（运行、发布与记录归属）、发布快照、assistant 会话
   │
Runtime：运行应用 + 最小表单/表格 + 记录存储
```

办公云把表单、表格这类结构显性化的做法被借鉴到编程云内部；编程云**不依赖办公云服务**，而是在 Runtime 里自己实现最小的一层。

## MVP 三件事

| 能力 | 用户做什么 | 系统做什么 |
|:-----|:-----------|:-----------|
| 创建应用 | 描述需求，例如「做一个班级管理应用」 | AI 生成结构声明与代码，Runtime 可预览 |
| 修改应用 | 对页面、功能或业务逻辑提反馈 | AI 修改草稿，写回后预览更新 |
| 运行应用 | 打开预览，确认后发布 | Runtime 运行草稿或发布快照，发布返回访问链接 |

暂时不做：独立低代码编辑器、组件市场、工作流引擎、复杂权限系统。

## 端位与底层

| 端位 | 目录 | 角色 |
|:-----|:-----|:-----|
| provider | `src/provider` | 保存代码库（代码与结构声明）与应用（引用、发布快照），承接 assistant 会话与发布动作 |
| runtime | `src/runtime`（新增） | 运行草稿与发布快照，提供最小表单/表格与记录 CRUD |
| lite | `src/lite` | 用户入口：应用列表 → 应用详情（对话 + 预览 + 发布） |
| cli | `src/cli` | AI Agent 入口：创建、拉取、修改、校验、运行、发布应用 |
| studio | `src/studio` | 内部预览/调试工作台，保留「预览」「架构」页，不作为 MVP 主入口 |
| site | `src/site` | 介绍页：说明三个核心功能 |

## 文档导航

- [介绍](intro/index.md)：为什么压缩到三个核心功能，以及代码库与应用两个基本概念。
- [用户指南](user-guide/index.md)：创建、修改、运行、发布一个班级管理应用。
- [开发指南](dev-guide/index.md)：升级边界、端位工程与迁移说明。
  - [provider](dev-guide/provider.md)、[runtime](dev-guide/runtime.md)、[lite](dev-guide/lite.md)、[cli](dev-guide/cli.md)、[studio](dev-guide/studio.md)、[site](dev-guide/site.md)
- [接口参考](api-references/provider.md)：应用 API、assistant 会话、运行与发布。
  - [runtime](api-references/runtime.md)：manifest、表单/表格、记录接口与运行地址
  - [lite](api-references/lite.md)、[studio](api-references/studio.md)、[cli](api-references/cli.md)

> 当前仓库仍处于从旧「代码库 → 交付物 → 契约」模型向本文 MVP 面升级的迁移期；已实现与待实现项见[开发指南](dev-guide/index.md)。
