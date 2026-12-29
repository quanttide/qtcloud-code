# cli 命令参考

`qtcloud-code` 是编程云命令行（Rust，安装 `cargo install qtcloud-code-cli`）。本页列命令与常用参数；完整使用与实现细节见 [CLI 用户指南](../../src/cli/docs/user-guide/reflect.md)、[CLI 开发指南](../../src/cli/docs/dev-guide/index.md) 与 `src/cli/README.md`。

## 全局

| 项 | 说明 |
|:---|:-----|
| 二进制 | `qtcloud-code` |
| 版本 | `qtcloud-code --version` |
| 配置文件 | `.quanttide/code/contract.yaml`（逐级向上查找） |
| 评估契约 | `--rules` → `QTCLOUD_CODE_CONTRACT` → 逐级向上 → `~/.config/qtcloud-code/code/` → 内嵌默认 |
| LLM 环境变量 | `LLM_API_KEY`、`QTTCODE_LLM_BASE_URL`、`QTTCODE_LLM_MODEL` |

## review — 质量审查

```sh
qtcloud-code review <path>
qtcloud-code review <path> --format json
qtcloud-code review <path> --rules long-function,long-parameter-list
qtcloud-code review <path> --mode lint|llm|deep
qtcloud-code review <path> --status
```

- `--mode lint` 仅规则引擎；`llm`（默认）规则引擎 + LLM 二次审查；`deep` 追加 LLM 修复 patch（默认 dry-run）；
- 未配置 LLM 时自动回退 lint；
- `--status` 将报告写入 `STATUS.md`，超标即失败退出。

| 规则 | 级别 | 说明 |
|:-----|:-----|:-----|
| `long-function` | MAY/SHOULD/MUST | 函数体超过 30/50/80 行 |
| `long-parameter-list` | MAY/SHOULD/MUST | 参数超过 4/6/9 个 |
| `rust-wide-unsafe` | MAY/SHOULD/MUST | unsafe 块超过 3/5/8 条 |
| `unused-variable` | SHOULD | 未使用变量（cargo check） |
| `missing-tests` | MUST | 源文件缺少对应测试 |

## audit — 对齐审计

```sh
qtcloud-code audit .
qtcloud-code audit . --json
```

校验三条边：代码 ↔ 文档（API 结构一致）、代码 ↔ 测试（测试引用存在且签名一致）、测试 ↔ 文档（文档声明有测试覆盖）。输出结构化问题清单 `{类型, API, 位置, 期望, 实际}`；退出码 `0` 对齐、`1` 存在差异，可入 CI。配置在 `.quanttide/code/contract.yaml` 的 `audit` 段（`code` / `tests` / `docs` / `edges`）。

## reflect — 定向取证

```sh
qtcloud-code reflect slice <file> <line> [--json]
qtcloud-code reflect trace <file> <var> [line] [--json]
qtcloud-code reflect graph <file> [--json]
qtcloud-code reflect suggest <file> [--json]
```

| 子命令 | 作用 |
|:-------|:-----|
| `slice` | 从目标行反向追溯依赖变量（Rust 走 AST 依赖追溯） |
| `trace` | 变量从声明到使用点的数据流（Rust 走 AST，含跨函数追踪） |
| `graph` | 函数级调用图；`--json` 输出 `{file, nodes[]}`，节点为 `kind:"graph"` 证据信封（含 `callees` / `callers`） |
| `suggest` | 推荐可疑行（return / panic / unsafe / cast / parse / unwrap），按风险分级排序 |

## assess — 事实面两道

```sh
qtcloud-code assess reflect --example
qtcloud-code assess review <目标> [--json]
qtcloud-code assess review <目标> --record --user <name>
qtcloud-code assess review <目标> --experiences
```

- 只递事实与骨架，不判定、不排序、不标严重度；
- 退出码：`0` 无命中 / `1` 有命中 / `2` 用法错 / `3` 目标缺席；
- 契约内嵌默认在 `src/assess/default-contract.toml`。

## scaffold — 骨架生成

```sh
qtcloud-code scaffold tests docs/api.md [--lang py] [--output tests/test_calc.py]
qtcloud-code scaffold code tests/test_calc.py [--output src/calc.py]
```

- `tests`：从文档声明生成测试骨架（语言从代码块检测或 `--lang` 指定）；
- `code`：从测试引用生成代码 stub（语言从扩展名推断）。

## refactor — 符号级代码变换

```sh
qtcloud-code refactor rename <file> --old-name foo --new-name bar
qtcloud-code refactor rename <file> --old-name foo --new-name bar --dry-run
```

基于 tree-sitter 符号表的安全重命名；`--dry-run` 只预览不写入。

## contract — 配置管理

```sh
qtcloud-code contract init
qtcloud-code contract list [--json]
qtcloud-code contract validate
```

## 支持语言

| 语言 | 解析器 | 扩展名 | 检测器覆盖 |
|:-----|:-------|:-------|:-----------|
| Rust | `tree-sitter-rust` | `.rs` | 全部规则 |
| Python | `tree-sitter-python` | `.py` | 通用规则 |
| Go | `tree-sitter-go` | `.go` | 通用规则 |
| Dart | `tree-sitter-dart` | `.dart` | 通用规则 |
| TypeScript | `tree-sitter-typescript` | `.ts`、`.tsx` | 通用规则 |

`reflect` 的 AST 深度分析以 Rust 为完整实现，其他语言按行级回溯与函数定位。
