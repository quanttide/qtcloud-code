# cli 命令参考

`qtcloud-code` 是编程云命令行（Rust，安装 `cargo install qtcloud-code-cli`）。MVP 目标下主命令是 `app` 生命周期组，供 AI Agent 创建、修改、运行和发布应用；既有质量审查与取证命令保留为开发辅助。

> **状态**：`app` 命令组已在 `0.4.0-alpha.5` 实现（create / list / pull / push / validate / run / publish）；`audit / review / reflect / assess / scaffold / refactor / contract` 作为开发辅助保留。

## app — 应用生命周期

```bash
qtcloud-code app create <name> --title "班级管理" [--description "..."]
qtcloud-code app list
qtcloud-code app pull <app> <dir>
qtcloud-code app push <app> <dir>
qtcloud-code app validate <app> [<dir>]
qtcloud-code app run <app>
qtcloud-code app publish <app>
```

| 命令 | 请求接口 | 输出 |
|:-----|:---------|:-----|
| `app create` | `POST /applications` | 应用名、状态；缺省同时创建同名代码库 |
| `app list` | `GET /applications` | 名称、标题、状态、访问链接 |
| `app pull` | `GET /applications/{app}` + `GET /codebases/{codebase}/files*` | 读应用绑定的 `codebase`，把 `app.yaml` 与草稿文件写入本地目录 |
| `app push` | `PUT /codebases/{codebase}/files/{path...}` | 上传本地文件与 manifest 到代码库草稿，不改发布快照 |
| `app validate` | 本地 manifest + 文件清单 | 校验实体、字段、视图与入口 `index.html` |
| `app run` | `POST /applications/{app}/run` | 打印预览地址 |
| `app publish` | `POST /applications/{app}/publish` | 打印版本号与公开访问链接 |

通用参数：

| 参数 / 环境变量 | 说明 |
|:----------------|:-----|
| `--base-url <url>` / `QTCLOUD_CODE_API_BASE` | Provider 基址，默认 `https://api.quanttide.com/qtcloud-code` |
| `--token <jwt>` / `QTCLOUD_CODE_TOKEN`（回退 `QTCLOUD_SERVICE_TOKEN`） | `Authorization: Bearer` 凭据，scope `code:provider` |
| `--json` | 结构化输出，便于 Agent 解析 |

AI Agent 典型闭环：

```bash
qtcloud-code app create class-manager --title "班级管理"
qtcloud-code app pull class-manager ./class-manager
# AI 生成/修改 app.yaml、index.html、main.js ...
qtcloud-code app validate class-manager ./class-manager
qtcloud-code app push class-manager ./class-manager
qtcloud-code app run class-manager        # 取预览链接
qtcloud-code app publish class-manager    # 用户确认后发布
```

`app pull / push / validate` 操作的是应用绑定的代码库（`codebase`）；对使用者只暴露应用，代码库是代码层面的承载概念。`pull`/`push` 对多段文件路径以 `%2F` 编码请求 Provider（通过网关单段路径参数）；`push` 只写草稿，不发布；`--json` 输出结构化对象，错误保留服务端 `error.code` / `error.message` / `details` 并以非零码退出。

## 辅助命令：review — 质量审查

```sh
qtcloud-code review <path> [--format json] [--rules ...] [--mode lint|llm|deep] [--status]
```

- `--mode lint` 仅规则引擎；`llm`（默认）规则引擎 + LLM；`deep` 追加修复 patch；未配置 LLM 自动回退 lint；
- `--status` 写 `STATUS.md`，超标即失败退出；
- 规则：`long-function`、`long-parameter-list`、`rust-wide-unsafe`、`unused-variable`、`missing-tests`。

## 辅助命令：audit — 对齐审计

```sh
qtcloud-code audit . [--json]
```

校验代码 ↔ 文档、代码 ↔ 测试、测试 ↔ 文档三条边；退出码 `0` 对齐、`1` 有差异，可入 CI。

## 辅助命令：reflect — 定向取证

```sh
qtcloud-code reflect slice <file> <line> [--json]
qtcloud-code reflect trace <file> <var> [line] [--json]
qtcloud-code reflect graph <file> [--json]
qtcloud-code reflect suggest <file> [--json]
```

## 辅助命令：assess、scaffold、refactor、contract

```sh
qtcloud-code assess reflect --example
qtcloud-code assess review <目标> [--json] [--record --user <name>] [--experiences]
qtcloud-code scaffold tests docs/api.md [--lang py] [--output ...]
qtcloud-code scaffold code tests/test_calc.py [--output ...]
qtcloud-code refactor rename <file> --old-name foo --new-name bar [--dry-run]
qtcloud-code contract init|list|validate
```

完整质量工具说明见 [CLI 开发指南](../../src/cli/docs/dev-guide/index.md) 与 [CLI 用户指南](../../src/cli/docs/user-guide/reflect.md)。

## 支持语言与配置

- 常规配置 `.quanttide/code/contract.yaml`：`code.rules`、`code.exclude`、`audit.{code,tests,docs,edges}`；
- 评估契约查找顺序：`--rules` → `QTCLOUD_CODE_CONTRACT` → 逐级向上 → `~/.config/qtcloud-code/code/` → 内嵌默认；
- LLM 环境变量：`LLM_API_KEY`、`QTTCODE_LLM_BASE_URL`、`QTTCODE_LLM_MODEL`；
- 支持语言：Rust（全部规则）、Python / Go / Dart / TypeScript（解析器 + 通用规则）。
