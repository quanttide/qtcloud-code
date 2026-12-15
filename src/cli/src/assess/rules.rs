//! 阈值全在 `src/assess/default-contract.toml`（本工具的软件工程契约，与判定代码放一起）。改口径不碰代码。

use std::collections::HashMap;
use std::path::{Path, PathBuf};

use serde::Deserialize;

/// 契约文件名：一份显性的配置文件，仓里这份就是唯一源——内嵌默认是它的逐字拷贝，
/// 只为装成命令行工具后升级自带，改口径仍改这个文件，不改代码。
pub const CONTRACT_FILE: &str = "default-contract.toml";
/// 指定契约的环境变量。
pub const CONTRACT_ENV: &str = "QTCLOUD_CODE_CONTRACT";
/// 相对路径：crate 根与仓根各一条，在仓里跑时用它。
const CONTRACT_RELATIVE: [&str; 2] = [
    "src/assess/default-contract.toml",
    "src/cli/src/assess/default-contract.toml",
];
/// 内嵌默认：三层都空时的兜底，与仓里那份同源（`include_str!` 同一个文件）。
/// 落盘副本不随升级刷新的「契约双源漂移」就是被它收口的——二进制升级，契约跟着来。
pub(crate) const EMBEDDED: &str = include_str!("default-contract.toml");

#[derive(Debug, Clone, Deserialize)]
pub struct Rules {
    #[serde(default)]
    pub scope: ScopeRules,
    #[serde(default)]
    pub lexical: LexicalRules,
    #[serde(default)]
    pub syntax: SyntaxRules,
    #[serde(default)]
    pub module: ModuleRules,
    #[serde(default)]
    pub pragmatic: PragmaticRules,
    /// 完成一个任务后的架构反思清单；缺省为空，`code reflect` 会提示契约里没有。
    #[serde(default)]
    pub reflect: Vec<ReflectRule>,
    /// 意图审查的交付规则；缺省为空，`code review` 会提示契约里没有。
    #[serde(default)]
    pub review: Vec<ReviewRule>,
}

/// 一条意图审查规则：审查交付物的形状与纪律。
#[derive(Debug, Clone, Deserialize)]
pub struct ReviewRule {
    pub name: String,
    pub description: String,
    pub why: String,
    #[serde(default)]
    pub example: String,
}

/// 一条架构反思规则：看什么、为什么它算缺陷、长什么样。
#[derive(Debug, Clone, Deserialize)]
pub struct ReflectRule {
    pub name: String,
    pub description: String,
    pub why: String,
    #[serde(default)]
    pub example: String,
}

#[derive(Debug, Clone, Deserialize, Default)]
pub struct ScopeRules {
    #[serde(default)]
    pub exclude: Vec<String>,
}

#[derive(Debug, Clone, Deserialize)]
pub struct LexicalRules {
    #[serde(default = "default_vague_names")]
    pub vague_names: Vec<String>,
    #[serde(default = "default_min_len")]
    pub min_len: usize,
    #[serde(default = "default_whitelist")]
    pub whitelist: Vec<String>,
    #[serde(default)]
    pub abbreviations: HashMap<String, String>,
    #[serde(default)]
    pub synonym_groups: Vec<Vec<String>>,
}

#[derive(Debug, Clone, Deserialize)]
pub struct SyntaxRules {
    #[serde(default = "default_max_depth")]
    pub max_depth: usize,
    #[serde(default = "default_max_function_lines")]
    pub max_function_lines: usize,
    #[serde(default = "default_max_params")]
    pub max_params: usize,
    #[serde(default = "default_max_cognitive")]
    pub max_cognitive: usize,
    #[serde(default = "default_max_chain")]
    pub max_chain: usize,
}

#[derive(Debug, Clone, Deserialize)]
pub struct ModuleRules {
    #[serde(default = "default_max_top_defs")]
    pub max_top_defs: usize,
    #[serde(default = "default_max_methods")]
    pub max_methods: usize,
}

#[derive(Debug, Clone, Deserialize)]
pub struct PragmaticRules {
    #[serde(default = "default_error_min_chars")]
    pub error_msg_min_chars: usize,
    #[serde(default = "default_missing_why_lines")]
    pub missing_why_lines: usize,
    #[serde(default)]
    pub uninformative_names: Vec<String>,
    #[serde(default)]
    pub action_words: Vec<String>,
}

fn default_vague_names() -> Vec<String> {
    [
        "data", "temp", "tmp", "flag", "val", "value", "res", "obj", "info", "thing", "stuff",
        "foo", "bar",
    ]
    .iter()
    .map(|s| s.to_string())
    .collect()
}
fn default_min_len() -> usize {
    3
}
fn default_whitelist() -> Vec<String> {
    [
        "id", "db", "os", "io", "re", "ai", "ui", "tz", "ts", "ok", "ms", "el", "it", "fp", "fs",
        "fn", "kv", "ex", "ev", "ci", "cd", "to", "of", "is", "in", "on", "by", "or", "up", "i",
        "j", "k", "x", "y", "z", "a", "b",
    ]
    .iter()
    .map(|s| s.to_string())
    .collect()
}
fn default_max_depth() -> usize {
    3
}
fn default_max_function_lines() -> usize {
    60
}
fn default_max_params() -> usize {
    5
}
fn default_max_cognitive() -> usize {
    15
}
fn default_max_chain() -> usize {
    4
}
fn default_max_top_defs() -> usize {
    15
}
fn default_max_methods() -> usize {
    15
}
fn default_error_min_chars() -> usize {
    12
}
fn default_missing_why_lines() -> usize {
    25
}

impl Default for LexicalRules {
    fn default() -> Self {
        Self {
            vague_names: default_vague_names(),
            min_len: default_min_len(),
            whitelist: default_whitelist(),
            abbreviations: HashMap::new(),
            synonym_groups: Vec::new(),
        }
    }
}

impl Default for SyntaxRules {
    fn default() -> Self {
        Self {
            max_depth: default_max_depth(),
            max_function_lines: default_max_function_lines(),
            max_params: default_max_params(),
            max_cognitive: default_max_cognitive(),
            max_chain: default_max_chain(),
        }
    }
}

impl Default for ModuleRules {
    fn default() -> Self {
        Self {
            max_top_defs: default_max_top_defs(),
            max_methods: default_max_methods(),
        }
    }
}

impl Default for PragmaticRules {
    fn default() -> Self {
        Self {
            error_msg_min_chars: default_error_min_chars(),
            missing_why_lines: default_missing_why_lines(),
            uninformative_names: Vec::new(),
            action_words: Vec::new(),
        }
    }
}

/// 找默认契约：环境变量 → 当前目录往上找 → 用户级目录；三层都空返回 `None`，
/// 由 [`Rules::load`] 退回内嵌默认。
///
/// 环境变量指向不存在的文件是硬错，不吞——显式配了就要生效，配错了要喊。
/// 用户级 `~/.config/qtcloud-code/code/` 是给想改阈值的人留的，缺省不落盘：
/// 落盘副本不随升级刷新，就是双源漂移的来源。
pub fn find_contract() -> Result<Option<PathBuf>, String> {
    let start = std::env::current_dir().map_err(|error| format!("读不到当前目录：{error}"))?;
    find_contract_from(
        std::env::var(CONTRACT_ENV).ok(),
        start,
        std::env::var("HOME").ok(),
    )
}

/// 纯函数形式的查找：入参显式传入，不碰进程级环境——把每个分支都钉住，
/// 测试也不用抢 `env::set_var`（并行跑会互相踩）。
pub(super) fn find_contract_from(
    from_env: Option<String>,
    start: PathBuf,
    home: Option<String>,
) -> Result<Option<PathBuf>, String> {
    if let Some(value) = from_env.filter(|value| !value.is_empty()) {
        let path = PathBuf::from(&value);
        if path.is_file() {
            return Ok(Some(path));
        }
        return Err(format!("{CONTRACT_ENV} 指向的契约不存在：{value}"));
    }

    let mut current = Some(start.as_path());
    while let Some(dir) = current {
        for relative in CONTRACT_RELATIVE {
            let candidate = dir.join(relative);
            if candidate.is_file() {
                return Ok(Some(candidate));
            }
        }
        current = dir.parent();
    }

    if let Some(home) = home.filter(|value| !value.is_empty()) {
        let user_level = Path::new(&home)
            .join(".config/qtcloud-code")
            .join("code")
            .join(CONTRACT_FILE);
        if user_level.is_file() {
            return Ok(Some(user_level));
        }
    }
    Ok(None)
}

impl Rules {
    /// 读契约：给了路径就用它（读不了就报错，不兜底）；否则按 [`find_contract`] 查找，
    /// 三层都空退回内嵌默认——升级自带，不再靠手工同步落盘副本。
    pub fn load(path: Option<&Path>) -> Result<Self, String> {
        let (text, source) = match path {
            Some(given) => (
                std::fs::read_to_string(given)
                    .map_err(|error| format!("契约读不了 {}：{error}", given.display()))?,
                given.display().to_string(),
            ),
            None => match find_contract()? {
                Some(target) => (
                    std::fs::read_to_string(&target)
                        .map_err(|error| format!("契约读不了 {}：{error}", target.display()))?,
                    target.display().to_string(),
                ),
                None => (EMBEDDED.to_string(), "内嵌默认".to_string()),
            },
        };
        toml::from_str(&text).map_err(|error| format!("契约 {source} 格式不对：{error}"))
    }

    pub fn is_whitelisted(&self, name: &str) -> bool {
        self.lexical.whitelist.iter().any(|item| item == name)
    }
}
