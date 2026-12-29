# 用户指南

编程云有三个面向使用者的入口：轻量的 Lite、桌面的 Studio 和命令行 CLI。三者共享同一份 provider 数据：代码库、交付物、文件、契约与自查结果。

## 入口

| 入口 | 地址 | 用途 |
|:-----|:-----|:-----|
| Lite 助手 | <https://lite.code.cloud.quanttide.com/#assistant> | 带代码库/交付物上下文与助手对话，查看并写回变更 |
| Lite 代码 | <https://lite.code.cloud.quanttide.com/#code> | 按代码库 → 交付物 → 文件浏览，HTML 预览与其他文件查看 |
| Studio 预览 | <https://studio.code.cloud.quanttide.com> | 桌面工作台，选择交付物 HTML 文件并预览 |
| Studio 架构 | Studio 左侧导航「架构」 | 量潮四条业务线的四层系统架构图 |
| 命令行 | `cargo install qtcloud-code-cli` | 本地代码审计、质量审查、定向取证与骨架生成 |
| 介绍页 | <https://code.cloud.quanttide.com> | 编程云定位与能力说明 |

## 登录与连接

Lite 与 Studio 都使用身份云账号登录（账号 + 密码），登录后请求携带 `Authorization: Bearer <访问令牌>`。

- **Lite**：顶部「服务地址」默认 `https://api.quanttide.com/qtcloud-code`，点「连接」保存到本地（键 `qtcloud-code-lite.connection`）；身份云令牌由身份云客户端管理。未登录时在顶部输入身份云账号与密码，点「登录」；登录后显示「已登录身份云」与「退出登录」。
- **Studio**：在「预览」页填写服务地址、身份云账号与密码，点「登录」，再点「连接并加载」。令牌只保留在当前会话内存，退出即清空。
- 服务地址通常不需要修改；如果页面提示凭据无效或无权限，先检查登录状态与账号权限。

## 在 Lite 里工作

Lite 只有「助手」与「代码」两个一级页面，顶部导航切换。

### 助手

1. 默认进入「助手」。
2. 选择本次对话的代码库与交付物；两项都可以留空（「不指定」），带上下文时消息会把交付物文件同步到 Agent 沙箱。
3. 在输入框描述要生成或修改的内容，点「发送」。回复逐段流式显示。
4. 回复结束后，若带上了代码库与交付物，会自动检查待写回变更；也可以手动点「检查变更」。
5. 出现「待写回变更」时，按新增 / 修改 / 删除列出文件；确认后点「应用到交付物」写回，成功后提示已写回变更数。
6. 点「新会话」会释放旧会话并开始新对话；历史上的消息不会由服务端保存。

### 代码

1. 打开「代码」页，页面按代码库 → 交付物 → 文件逐级加载并默认选中第一项；可随时用下拉框切换，或点「刷新」重新加载。
2. 选中 HTML 文件时，正文在隔离 iframe 中渲染（`sandbox="allow-scripts"`，不与主页面同源，生成的页面读不到主页面凭据）。
3. 其他文件按纯文本展示。
4. 当前按单文件 HTML 预览，跨文件相对资源尚未解析。

## 在 Studio 里工作

Studio 左侧是固定的侧边导航栏，包含「预览」与「架构」两页。

### 预览

1. 在顶部填写服务地址、身份云账号与密码，点「登录」。
2. 点「连接并加载」，列出代码库、交付物与交付物内的 HTML 文件，并默认选中第一项。
3. 用三个下拉框切换代码库、交付物与 HTML 文件，页面在 iframe 中渲染选中的 HTML；非 Web 平台显示占位。
4. 只读展示，不提供编辑、写回与提交装配；已装配的交付物不可改文件。

### 架构

「架构」页展示量潮四条业务线的四层依赖图：谁在用 → 从哪进 → 谁在干活 → 背后靠谁。同一层内属于不同产品线的客户端用虚线框分区；每个节点三行——中文名、括号真名、一句通俗解释。域名与接口路径等技术标识放在悬停提示里。

## 在命令行里工作

```sh
# 质量审查（规则引擎 + LLM，默认 llm 模式）
qtcloud-code review src/

# 代码 ↔ 测试 ↔ 文档对齐审计
qtcloud-code audit .

# 定向取证：反向切片、变量数据流、函数调用图、可疑行
qtcloud-code reflect slice src/lib.rs 42
qtcloud-code reflect trace src/lib.rs value
qtcloud-code reflect graph src/lib.rs
qtcloud-code reflect suggest src/lib.rs

# 任务后的架构反思清单
qtcloud-code assess reflect --example
```

`review` 支持 `--mode lint / llm / deep`、`--format json` 与 `--status`；`audit` 支持 `--json` 并可作为 CI 门禁。CLI 完整说明见 [CLI 用户指南](../../src/cli/docs/user-guide/reflect.md) 与 [CLI 开发指南](../../src/cli/docs/dev-guide/index.md)，命令清单见 [CLI 参考](../api-references/cli.md)。

## 常见问题

**页面都加载不出来 / 提示凭据无效怎么办？**
先确认服务地址指向 `https://api.quanttide.com/qtcloud-code`，再确认身份云账号已登录且有权限。provider 未配置鉴权时不会挂载业务路由。

**提交交付物返回 `422 contract_violation` 怎么办？**
系统契约的 `quality` 段要求覆盖率、指定测试命令与通过状态。先补齐自查结果（`verification.json`：`tests` 与 `coverage_percent`），再重新提交；提交闸门只读取云上契约与自查结果，不执行命令。

**为什么改文件或改自查结果后交付物回到 `draft`？**
已 `submitted` 的交付物一旦改文件、改或删自查结果（包括 assistant 写回），就会退回 `draft`、清掉 `check` 并删除自查结果，需要重新提交。

**预览里只显示了一个 HTML，样式/脚本没加载？**
当前预览按单文件 HTML 渲染，跨文件相对资源暂不解析。

**架构图上的域名和接口在哪里看？**
在 Studio「架构」页把鼠标悬停在节点上，技术标识显示在提示里，不占图面正行。
