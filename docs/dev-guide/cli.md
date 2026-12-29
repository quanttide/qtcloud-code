# cli 开发指南

`src/cli` 是编程云命令行（Rust，包名 `qtcloud-code-cli`，二进制 `qtcloud-code`）：**AI 编码交付的约束器**——约束 AI 交付的代码、测试、文档三者对齐且质量达标。

完整架构与各子命令细节在 `src/cli/docs/dev-guide/`（入口 [index.md](../../src/cli/docs/dev-guide/index.md)），本页给仓库级摘要。

## 定位与边界

```text
约束（契约定义）──→ AI 生成（代码 + 测试 + 文档）──→ audit + review 校验
     ↑                                                  │
     └────────── 问题清单反馈 → AI 直接修正 ─────────────┘
```

- 只读安全：`audit`、`review`、`reflect` 不修改代码文件；`refactor rename` 默认写入，支持 `--dry-run` 预览；
- 证据主线：证据（`AuditEvidence`）与发现（`AuditFinding`）分层；`reflect` 取证，`review` 规则命中/语义 finding，`assess` 只递事实骨架不判定；
- 不依赖 LLM 也能运行：`review --mode lint` 仅规则引擎；未配置 LLM 时自动回退 lint；
- 不做 git、不做构建发布：发布事实归 qtcloud-devops。

## 命令面

| 命令 | 作用 |
|:-----|:-----|
| `audit` | 代码 ↔ 测试 ↔ 文档三角对齐，退出码 0/1 可入 CI，`--json` 输出结构化问题清单 |
| `review` | 质量审查：规则引擎 + LLM（`--mode lint/llm/deep`），支持 `--format json`、`--rules`、`--status` |
| `reflect` | 定向取证：`slice`（反向追溯）、`trace`（变量数据流）、`graph`（函数调用图）、`suggest`（可疑行） |
| `assess` | 事实面两道：`assess reflect`（架构反思清单）与 `assess review`（功能审查骨架），支持 `--json`、`--record`、`--experiences` |
| `scaffold` | 骨架生成：`scaffold tests <docs>`（文档驱动）与 `scaffold code <tests>`（测试驱动） |
| `refactor` | 符号级代码变换：`refactor rename <file> --old-name --new-name [--dry-run]` |
| `contract` | 配置管理：`init`、`list`、`validate` |

## 配置

- 常规配置 `.quanttide/code/contract.yaml`：`code.rules`、`code.exclude`、`audit.{code,tests,docs,edges}`；
- `assess` 契约查找顺序：`--rules` → `QTCLOUD_CODE_CONTRACT` → 逐级向上 → `~/.config/qtcloud-code/code/` → 内嵌默认（`src/assess/default-contract.toml`）；
- LLM 审查由环境变量配置：`LLM_API_KEY`、`QTTCODE_LLM_BASE_URL`、`QTTCODE_LLM_MODEL`；
- 支持语言：Rust（全部规则）、Python / Go / Dart / TypeScript（解析器 + 通用规则）；`reflect` 的 AST 深度分析以 Rust 为完整实现，其他语言按行级回溯与函数定位。

## 模块

```text
src/cli/src/
├── main.rs / lib.rs   入口与公开模块
├── review.rs / audit.rs / contract.rs / scaffold.rs / refactor/
├── evidence.rs        证据信封与评证计数
├── llm.rs             LLM 二次审查与修复
├── output.rs          输出格式（json / terminal / STATUS.md）
├── parser/            五语言解析器（tree-sitter）
├── detector/          规则检测器
├── reflect/           切片、数据流、调用图、可疑行与多语言定位
├── assess/            assess 两道、默认契约、store
├── config.rs / walk.rs
└── tests/             集成测试（review / audit / reflect / assess / scaffold）
```

## 校验

```bash
cd src/cli
cargo test
cargo run -- review .
cargo run -- audit .
```

发版走 `cli/*` tag，CHANGELOG 定版后由 `qtcloud-devops release publish` 发布到 crates.io（`qtcloud-code-cli`）。
