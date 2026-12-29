# 编程云是什么

编程云是量潮的代码生产域：AI 负责写代码，编程云负责让交付出来的代码、测试与文档对齐，且质量可被机器判定。

## 为什么需要约束而不是劝告

AI 写代码很快，但交付对不对全靠人回头看：函数越写越长、参数越加越多、改完没有测试、文档与代码各说一套。同一份代码两次 review，两个人可能给两种结论。

编程云把标准写成机器能判定的约束：契约是生成任务的规格输入，机器校验产出问题清单，AI 按清单修正，再校验一次。相同代码，相同结果。

## 生产模型

```text
代码库（codebase）
  └── 交付物（deliverable）
        ├── files/           交付物文件正文
        ├── contract.yaml    系统级契约（全服务共用一份）
        └── verification.json 云上自查结果（测试命令状态、覆盖率）
              ↓ submit 过闸
        submitted → assembled（qtcloud-devops 装配）/ rejected
```

- **代码库**是生产单元，名称是 slug，例如 `web`。
- **交付物**是一次待装配输出，文件树、契约引用与目标都挂在它下面；状态取 `draft`、`submitted`、`assembled`、`rejected`。
- **契约**是全服务共用的一份 YAML 正本，`quality` 段声明 `coverage_min`、`tests` 与 `blocked_on_fail`。
- **自查结果**记录测试命令的 `passed` / `failed` 与覆盖率，提交前写入云上对象，不进交付物文件树。
- **assistant 会话**把交付物文件同步到 Agent 沙箱，流式对话后对比并写回变更；服务端只保存会话对应的 Agent 与同步摘要，不保存消息历史。

git 的提交、分支、历史与发布不在编程云范围内，由 qtcloud-devops 管理；`base` 与 `target` 对编程云只是不透明字符串。

## 五个端位

| 端位 | 替谁回答问题 | 形态 |
|:-----|:-------------|:-----|
| provider | 代码库、交付物、契约、文件与对话事实存在哪里、谁来受理动作 | Go 服务端，数据落文件或 OSS |
| lite | 我怎样快速和助手对话、浏览交付物文件并确认写回 | Vite + React，两页：「助手」「代码」 |
| studio | 我怎样按尺寸预览交付物 HTML，并看清系统架构 | Flutter Web，侧边导航：「预览」「架构」 |
| cli | 这份交付的代码、测试、文档对齐吗、质量达标吗 | Rust 命令行：audit / review / reflect / assess 等 |
| site | 编程云是什么、能做什么 | Vite + React 介绍页 |

Lite 与 Studio 都通过身份云账号登录，请求携带 `Authorization: Bearer`；provider 本地验签身份云服务 JWT（`iss`、`aud: qtcloud-code`、scope `code:provider`），未配置鉴权时不挂载业务路由。两个前端不直连 OSS，只经 provider 读取代码库、交付物与文件。

## 约束闭环

```text
约束（契约定义）──→ AI 生成（代码 + 测试 + 文档）──→ audit + review 校验
     ↑                                                  │
     └────────── 问题清单反馈 → AI 直接修正 ─────────────┘
```

- `qtcloud-code audit` 校验代码、测试、文档三角对齐；
- `qtcloud-code review` 用规则引擎加 LLM 二次审查质量；
- `qtcloud-code reflect` 做定向取证（切片、数据流、调用图、可疑行）；
- `qtcloud-code assess` 提供架构反思与功能审查的事实骨架；
- provider 的提交闸门在 `submit` 时读系统契约与自查结果，不合格回 `422 contract_violation` 并附 `findings`。

## 边界

编程云不接管 git 仓库、提交与合并，不在服务端执行构建、测试与发布，不保存对话消息历史，也不做多文件 HTML 的跨文件相对资源解析（预览按单文件 HTML 渲染）。这些边界分别由 qtcloud-devops、qtcloud-pi、应用层与后续版本承接。

继续阅读：[用户指南](../user-guide/index.md)、[开发指南](../dev-guide/index.md)、[provider 接口参考](../api-references/provider.md)。
