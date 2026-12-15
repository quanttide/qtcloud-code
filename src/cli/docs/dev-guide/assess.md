# assess——事实面两道（反思与功能审查）

## 定位

给写代码的 AI 配的两道判断材料，自 `qtfounder code` 整体迁入（qtfounder 侧已下线），判断层未改：

- **`assess reflect`**：任务后的架构反思清单——这轮干完，架构里多了什么以前没有的毛病；
- **`assess review`**：功能审查——从事实面（函数清单、复杂度、恒假条件、错误信息）反推它在做什么、边界覆盖没，出报告骨架与交付纪律。

**与同名命令的分界**：本 CLI 的 `review` 是规则引擎自动扫描、`reflect` 是 slice/trace/graph 取证，都是机器跑的；`assess` 两道不判定、不排序、不标严重度——事实到锚点为止，判断归人与 AI。

代码的语言学特点（命名、句法、语篇、语用）归 qtfounder 的 `language`，不在这儿。

## 模块结构

```text
src/assess/
├── mod.rs                 # CLI 入口：AssessArgs / AssessCommand / run_assess（四码退出）
├── reflect.rs             # 反思清单：打 [[reflect]]，不扫代码
├── review.rs              # 功能审查：骨架 + 功能锚点 + 体会记取
├── rules.rs               # 契约（Rules）与查找：--rules → 环境变量 → 逐级往上 → 用户级 → 内嵌默认
├── default-contract.toml  # 契约正本：[[reflect]]×4、[[review]]×6、[lexical]/[syntax]/…
├── extract/               # 多语言事实面提取：rs 走 syn，py/go/ts/dart 走 tree-sitter（一份 LangSpec 配置管多语言）
├── ir.rs                  # Facts 中间表示：判断层只认这层
├── exit.rs                # 四码 0/1/2/3，与 qtfounder 冻结的 CLI 契约逐字对齐
├── store.rs               # 体会存储：与 qtcloud-write 共用 <数据根>/review/experiences.json
└── tests.rs               # 单测：契约齐备、渲染、提取器、内嵌默认
```

## 契约与查找顺序

阈值与纪律全在 `src/assess/default-contract.toml`，改口径不碰代码。查找顺序：

1. `--rules <路径>`（给了就读它，读不了报错，不兜底）
2. `QTCLOUD_CODE_CONTRACT` 环境变量（指向不存在的文件是硬错）
3. 从当前目录逐级往上找（`src/assess/default-contract.toml`、`src/cli/src/assess/default-contract.toml`）
4. 用户级 `~/.config/qtcloud-code/code/default-contract.toml`（想改阈值才落盘，缺省不装）
5. **内嵌默认**（`include_str!` 与仓里同一文件）——三层都空也能跑，升级自带

第 5 层是对「刻意不内置兜底」的有意偏离：落盘副本不随升级刷新的「契约双源漂移」（缺 `[[reflect]]` 卡死反思命令、靠手工 cp 对齐）就是被它收口的。

## 退出码

| 码 | 含义 |
|:--|:--|
| 0 | 跑通，无命中 |
| 1 | 跑通，有命中（`assess review` 取到了锚点） |
| 2 | 用法或环境错（契约读不了、缺 `--user`、把路径传给了 `assess reflect`） |
| 3 | 目标缺席（输入写法没错，但路径不存在） |

## 体会存储

`--record --user <名字>` 记一条、`--experiences` 列出，落 `<数据根>/review/experiences.json`——与 qtcloud-write 的 `material write review` 读者体会**同一个文件**，靠 `domain`（`code`／`write`）区分。数据根解析逐字沿用 qtfounder 的约定（`QTFOUNDER_DATA` → `$XDG_DATA_HOME/qtfounder` → `~/.local/share/qtfounder`），已记的体会不因迁移丢失。体会是人的话，机器不代笔、不改写。

## 测试

- 单测 `src/assess/tests.rs`：契约四条反思/六条纪律齐备、渲染（含 `--example` 按需）、提取器五语言样本、内嵌默认可解析；
- 集成测试 `tests/facts-review.rs`：真跑二进制，按四码判定——骨架、体会记取、锚点带 file:line、目标缺席退 3、路径传给 reflect 退 2。

对应 Skill：`code-reflect`、`code-review`（`src/cli/skills/`），正文是工作流，命令只出清单与锚点。
