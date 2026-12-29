# 开发指南

面向维护 qtcloud-code 的开发者：先看仓库结构与分层边界，再按端位进入各自的工程说明。

## 仓库结构

```text
qtcloud-code/
├── src/provider/     Go 服务端（代码库、交付物、契约、文件、assistant）
├── src/lite/         Vite + React 轻量客户端（助手 / 代码）
├── src/studio/       Flutter Web 工作台（预览 / 架构）
├── src/cli/          Rust 命令行（audit / review / reflect / assess / scaffold / refactor）
├── src/site/         Vite + React 介绍页
├── manifests/terraform/  阿里云资源（OSS、CDN、FC）
├── docs/             本文档站
└── .github/workflows/    各端发布与质量门禁
```

各端位独立构建、独立发版，发布 tag 与部署工作流对应：`provider/*`、`lite/*`、`studio/*`、`site/*`、`cli/*`。

## 分层与边界

```text
应用层（量潮应用 / 门户）
领域层  qtcloud-code（代码生产）   qtcloud-work（办公）   qtcloud-devops（发布） ...
基础设施层 qtcloud-pi（Agent 沙箱与执行）   qtcloud-auth（身份云）
```

- 编程云是领域层服务：只负责生产待装配的代码，git 提交、分支、历史与构建发布由 qtcloud-devops 管理。
- provider 只读写自己的桶（开发用本地目录，生产用私有桶 `qtcloud-code-provider`），跨服务只走 API 与令牌。
- Assistant 的 Agent 沙箱地址与调用凭据只留在 provider，不扩散到客户端；provider 只保存会话对应的 Agent 标识与同步摘要，不保存消息历史。
- 客户端只经 provider 文件接口读取内容，不直连 OSS；iframe 与主页面不同源，生成的页面读不到主页面凭据。

## 核心流程

1. **代码库与交付物**：建代码库 → 建交付物（初始 `draft`）→ 写文件（支持 `If-Match` 乐观锁）→ 写自查结果 `verification.json`。
2. **契约与提交闸门**：系统级契约 `contract.yaml` 的 `quality` 段声明覆盖率下限、测试命令与是否拦截；`POST .../submit` 读取契约与自查结果判定，不合格回 `422 contract_violation`（带 `findings`），合格写 `check` 进入 `submitted`。
3. **变更即失效**：已 `submitted` 的交付物被改文件、改或删自查结果（含 assistant 写回）时退回 `draft`、清 `check` 并删自查结果。
4. **装配交接**：`submitted` 的交付物由 qtcloud-devops 装配；`PATCH` 只允许 `submitted → assembled / rejected`，其余状态转换回 `409`。交接协议尚未实现。
5. **约束驱动生成（CLI）**：契约作为规格输入，AI 生成代码/测试/文档，`audit` + `review` 校验，问题清单回流给 AI 修正。

## 身份与配置

- provider 校验身份云服务 JWT（本地验签）：`iss` 默认 `https://api.quanttide.com/qtcloud-auth`、`aud` 默认 `qtcloud-code`、scope 要求 `code:provider`；凭据缺失或无效回 `401`，scope 不足回 `403`。
- 公钥来自 `QTCLOUD_CODE_AUTH_JWKS_URL`，或静态 `QTCLOUD_CODE_AUTH_PUBLIC_KEY` / `_FILE`；未配置鉴权时不挂载业务路由（失败关闭）。
- `QTCLOUD_PI_BASE_URL` 未配置时，只挂载代码库与契约接口，assistant 接口不启用。
- Lite 与 Studio 通过身份云账号密码登录，请求带 `Authorization: Bearer`；Lite 的访问令牌由 `react-quanttide-auth` 保存，Studio 只存在当前会话内存。

## 各端位

| 文档 | 内容 |
|:-----|:-----|
| [provider](provider.md) | Go 服务端：模块结构、存储布局、鉴权、提交闸门、assistant 会话 |
| [lite](lite.md) | React 轻量客户端：两页结构、接口客户端、SSE、构建与部署 |
| [studio](studio.md) | Flutter Web 工作台：侧边导航、预览与架构页、登录、构建与发布 |
| [cli](cli.md) | Rust 命令行：命令、模块、配置与测试；细节见 `src/cli/docs/` |
| [site](site.md) | 介绍页：内容、构建与部署 |

## 本地校验

| 端位 | 校验命令 |
|:-----|:---------|
| provider | `cd src/provider && gofmt -l . && go vet ./... && go test ./...` |
| lite | `cd src/lite && npm ci && npm test && npm run lint && npm run build` |
| studio | `cd src/studio && dart format --set-exit-if-changed lib test && flutter analyze && flutter test` |
| cli | `cd src/cli && cargo test`；自举验证 `cargo run -- review .` 与 `cargo run -- audit .` |
| site | `cd src/site && npm ci && npm run lint && npm run build` |

## 文档写作

- 正式页面优先用叙述，并列项才用表格与列表；同一事实只写一次。
- 术语首次出现给样子或例子；网址写全为 `<https://...>`，不写裸域名。
- 中文引号使用「」；代码块标注语言。
- 本目录按四分区组织：`intro/` 介绍、`user-guide/` 用户指南、`dev-guide/` 开发指南、`api-references/` 接口与页面参考。
- CLI 的详细开发与使用文档保留在 `src/cli/docs/`，根文档只给入口与摘要。
