# 编程云

编程云（qtcloud-code）是量潮的代码生产域：把 AI 生成的代码收进约束里——约束定义、AI 生成、机器校验，交付物提交前过闸，再由 qtcloud-devops 装配。

## 端位

| 端位 | 目录 | 形态 | 入口 |
|:-----|:-----|:-----|:-----|
| provider | `src/provider` | Go 服务端：代码库、交付物、文件、契约与 assistant 会话 | <https://api.quanttide.com/qtcloud-code> |
| lite | `src/lite` | Vite + React 轻量客户端：「助手」与「代码」两页 | <https://lite.code.cloud.quanttide.com> |
| studio | `src/studio` | Flutter Web 工作台：侧边导航切换「预览」与「架构」 | <https://studio.code.cloud.quanttide.com> |
| cli | `src/cli` | Rust 命令行：audit / review / reflect / assess 等 | `cargo install qtcloud-code-cli` |
| site | `src/site` | Vite + React 介绍页 | <https://code.cloud.quanttide.com> |

## 核心对象

- **代码库（codebase）**：生产单元，名称是 slug。
- **交付物（deliverable）**：一次待装配输出，包含文件树、契约与自查结果，状态 `draft → submitted → assembled / rejected`。
- **契约（contract）**：全服务共用的 YAML 正本 `contract.yaml`，`quality` 段定义提交闸门。
- **自查结果（verification）**：测试命令状态与覆盖率，提交前写入云上对象。
- **assistant 会话**：把交付物文件同步到 Agent 沙箱、流式对话、对比并写回变更；服务端不保存消息历史。

## 文档导航

- [介绍](intro/index.md)：编程云是什么、约束驱动生成与五个端位的分工。
- [用户指南](user-guide/index.md)：在 Lite、Studio 与命令行上完成代码生成、预览与校验。
- [开发指南](dev-guide/index.md)：仓库结构、分层边界、端位工程与维护约定。
  - [provider](dev-guide/provider.md)、[lite](dev-guide/lite.md)、[studio](dev-guide/studio.md)、[cli](dev-guide/cli.md)、[site](dev-guide/site.md)
- [接口参考](api-references/provider.md)：provider HTTP 接口、鉴权、提交闸门与错误码。
  - [lite 页面参考](api-references/lite.md)、[studio 页面参考](api-references/studio.md)、[cli 命令参考](api-references/cli.md)
