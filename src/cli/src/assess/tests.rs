//! `assess` 两道的测试：反思清单、功能审查，以及判断层唯一认的事实面。
//!
//! 代码的语言学四层（词汇、句法、语篇、语用）在 qtfounder 的 `language`，那份测试
//! 在 qtfounder `src/language/code/tests.rs`。这里测 `assess` 自己的：两道的契约与
//! 渲染，加上 `extract → Facts` 的提取器——判断层只认这层事实，提取错了全错。

use std::path::Path;

use super::extract::{self, python, rust_lang, specs, tree_sitter_extractor};
use super::ir::Facts;
use super::reflect;
use super::review::FUNCTIONAL_QUESTIONS;
use super::rules::{self, ReflectRule, Rules};

// ---------- 反思清单 ----------

#[test]
fn 反思清单四条齐备且名字不重复() {
    let rules = Rules::load(None).expect("仓里应能找到默认契约");
    assert_eq!(
        rules.reflect.len(),
        4,
        "契约里应有四条反思规则，改数量要同步 skill 正文"
    );
    let mut seen = std::collections::HashSet::new();
    for rule in &rules.reflect {
        assert!(!rule.name.is_empty(), "name 不能为空");
        assert!(!rule.description.is_empty(), "{} 缺 description", rule.name);
        assert!(!rule.why.is_empty(), "{} 缺 why", rule.name);
        assert!(
            !rule.example.is_empty(),
            "{} 缺 example，--example 会打空行",
            rule.name
        );
        assert!(seen.insert(rule.name.as_str()), "name 重复：{}", rule.name);
    }
    assert_eq!(
        rules.reflect[0].name, "unmarked-additions",
        "头一条是无主的行：顺序即优先级"
    );
}

#[test]
fn 反思输出例子按需才给() {
    let rules = Rules::load(None).expect("仓里应能找到默认契约");
    let picked: Vec<&ReflectRule> = rules.reflect.iter().collect();
    let total = picked.len();

    let plain = reflect::render(&picked, total, false, false).expect("渲染正文");
    assert!(
        plain.contains("为什么算缺陷"),
        "缺省必给 description 与 why"
    );
    assert!(!plain.contains("长什么样"), "缺省不打例子，例子按需");

    let with_example = reflect::render(&picked, total, true, false).expect("渲染正文");
    for rule in &rules.reflect {
        assert!(
            with_example.contains(&rule.example),
            "--example 必须连 {} 的例子一起打",
            rule.name
        );
    }
}

#[test]
fn 反思输出_json_带全四层() {
    let rules = Rules::load(None).expect("仓里应能找到默认契约");
    let picked: Vec<&ReflectRule> = rules.reflect.iter().collect();
    let body = reflect::render(&picked, picked.len(), true, true).expect("渲染 JSON");
    let parsed: serde_json::Value = serde_json::from_str(&body).expect("是合法 JSON");
    let list = parsed.as_array().expect("是数组");
    assert_eq!(list.len(), 4);
    for item in list {
        for key in ["name", "description", "why", "example"] {
            assert!(
                item.get(key)
                    .and_then(|v| v.as_str())
                    .is_some_and(|s| !s.is_empty()),
                "JSON 里 {key} 不能空"
            );
        }
    }
}

#[test]
fn 反思收到路径时说它不扫代码() {
    // 沿用 `code .` 习惯的人最该先知道这件事，而不是以为规则名写错了。
    for arg in [".", "..", "src/meta", "src\\meta"] {
        assert!(reflect::looks_like_path(arg), "「{arg}」该被判成路径");
    }
    for arg in ["unmarked-additions", "no-fallback", "boundary-creep"] {
        assert!(!reflect::looks_like_path(arg), "「{arg}」是规则名不是路径");
    }
}

// ---------- 功能审查 ----------

#[test]
fn 审查纪律六条齐备且名字不重复() {
    let rules = Rules::load(None).expect("仓里应能找到默认契约");
    assert_eq!(
        rules.review.len(),
        6,
        "契约里应有六条审查纪律，改数量要同步 skill 正文"
    );
    let mut seen = std::collections::HashSet::new();
    for rule in &rules.review {
        assert!(!rule.name.is_empty(), "name 不能为空");
        assert!(!rule.description.is_empty(), "{} 缺 description", rule.name);
        assert!(!rule.why.is_empty(), "{} 缺 why", rule.name);
        assert!(seen.insert(rule.name.as_str()), "name 重复：{}", rule.name);
    }
    assert_eq!(rules.review[0].name, "conclusion-first", "头一条是结论先行");
}

#[test]
fn 审查纪律含锚点与判定归人两条() {
    // 这两条是审查与反思、重构的分界：机械层只给锚点，判断归人。
    let rules = Rules::load(None).expect("仓里应能找到默认契约");
    let names: Vec<&str> = rules.review.iter().map(|rule| rule.name.as_str()).collect();
    assert!(names.contains(&"anchor-required"), "写不出锚点就不写");
    assert!(
        names.contains(&"candidates-not-verdicts"),
        "模型只给候选，判定归人"
    );
}

#[test]
fn 功能审查的四问是功能视角() {
    // 判的是「它该做什么」，不是「它怎么写」——四问里没有一条问读感或命名。
    assert_eq!(FUNCTIONAL_QUESTIONS.len(), 4);
    assert!(FUNCTIONAL_QUESTIONS[0].contains("要解决的问题"));
    assert!(FUNCTIONAL_QUESTIONS[1].contains("对外承诺的行为"));
    assert!(FUNCTIONAL_QUESTIONS[2].contains("边界与错误路径"));
    assert!(FUNCTIONAL_QUESTIONS[3].contains("还没验证"));
}

// ---------- 事实面提取：判断层只认这层 ----------

fn facts_rs(source: &str) -> Facts {
    rust_lang::extract(source).expect("Rust 样本必须是合法源码")
}

fn facts_py(source: &str) -> Facts {
    python::extract(source).expect("Python 样本必须是合法源码")
}

#[test]
fn rust_提取函数清单与文档() {
    let source = "/// 把时分合成分钟，供计费使用。\npub fn total_minutes(hours: u32, minutes: u32) -> u32 {\n    hours * 60 + minutes\n}\n";
    let facts = facts_rs(source);
    assert_eq!(facts.functions.len(), 1, "一个函数一行");
    let function = &facts.functions[0];
    assert_eq!(function.name, "total_minutes");
    assert_eq!(function.params, 2);
    assert_eq!(function.line, 2, "文档注释占第一行");
    assert!(function.doc.contains("把时分合成分钟"), "文档注释要带上");
    assert_eq!(facts.top_defs, 1);
}

#[test]
fn rust_恒假条件与过短错误信息() {
    let source = "fn f(x: bool) {\n    if false {\n        println!(\"never\");\n    }\n    if x {\n        panic!(\"bad\");\n    }\n}\n";
    let facts = facts_rs(source);
    assert!(
        facts.false_conditions.contains(&2),
        "if false 那行是恒假条件：{:?}",
        facts.false_conditions
    );
    let errors: Vec<&str> = facts.functions[0]
        .error_messages
        .iter()
        .map(|(_, text)| text.as_str())
        .collect();
    assert!(
        errors.contains(&"bad"),
        "panic! 的文案是错误信息：{errors:?}"
    );
}

#[test]
fn rust_嵌套深度与认知负荷() {
    let source = "fn f(a: bool, b: bool, c: bool, d: bool) -> u32 {\n    if a {\n        if b {\n            if c {\n                if d {\n                    return 1;\n                }\n            }\n        }\n    }\n    0\n}\n";
    let facts = facts_rs(source);
    let function = &facts.functions[0];
    assert!(function.max_depth >= 4, "四层嵌套：{}", function.max_depth);
    assert!(function.cognitive > 0, "嵌套要折算成认知负荷");
}

#[test]
fn rust_调用链与绑定() {
    let source = "fn f(text: &str, items: Vec<u32>) -> String {\n    let user_map = vec![1, 2];\n    let _ = user_map;\n    text.trim().to_lowercase().replace('a', \"b\").to_string()\n}\n";
    let facts = facts_rs(source);
    assert!(
        facts.functions[0].chains.iter().any(|(_, len)| *len >= 3),
        "方法调用链要记链长：{:?}",
        facts.functions[0].chains
    );
    let user_maps: Vec<&str> = facts
        .bindings
        .iter()
        .filter(|item| item.name == "user_map")
        .map(|item| item.init_shape.as_deref().unwrap_or("无"))
        .collect();
    assert!(!user_maps.is_empty(), "绑定要列出来");
    assert!(
        user_maps.contains(&"vec"),
        "vec![..] 的构造器名要记下：{user_maps:?}"
    );
}

#[test]
fn python_提取函数与事实() {
    let source = "def total_minutes(hours, minutes):\n    \"\"\"把时分合成分钟。\"\"\"\n    if False:\n        print('never')\n    raise ValueError('bad')\n    return hours * 60 + minutes\n";
    let facts = facts_py(source);
    assert_eq!(facts.functions.len(), 1);
    let function = &facts.functions[0];
    assert_eq!(function.name, "total_minutes");
    assert_eq!(function.params, 2);
    assert!(function.doc.contains("把时分合成分钟"), "文档字符串要带上");
    assert!(
        facts.false_conditions.contains(&3),
        "if False 那行是恒假条件：{:?}",
        facts.false_conditions
    );
    let errors: Vec<&str> = function
        .error_messages
        .iter()
        .map(|(_, text)| text.as_str())
        .collect();
    assert!(
        errors.iter().any(|text| text.contains("bad")),
        "raise 的文案是错误信息：{errors:?}"
    );
}

#[test]
fn go_ts_dart_经同一份配置提取() {
    // 「加语言只写配置」：三个 tree-sitter 语言走同一份提取器，各交出参数与嵌套。
    let go = "package main\n\nfunc handle(data int, b int, c int, d int, e int, g int) int {\n\tif data > 0 {\n\t\tif b > 0 {\n\t\t\tif c > 0 {\n\t\t\t\tif d > 0 {\n\t\t\t\t\treturn 1\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\treturn 0\n}\n";
    let ts = "function handle(data: number, b: number, c: number, d: number, e: number, g: number): number {\n  if (data > 0) {\n    if (b > 0) {\n      if (c > 0) {\n        if (d > 0) {\n          return 1;\n        }\n      }\n    }\n  }\n  return 0;\n}\n";
    let dart = "int handle(int data, int b, int c, int d, int e, int g) {\n  if (data > 0) {\n    if (b > 0) {\n      if (c > 0) {\n        if (d > 0) {\n          return 1;\n        }\n      }\n    }\n  }\n  return 0;\n}\n";
    for (name, source, spec) in [
        ("go", go, specs::go()),
        ("ts", ts, specs::typescript()),
        ("dart", dart, specs::dart()),
    ] {
        let facts = tree_sitter_extractor::extract(source, &spec)
            .unwrap_or_else(|error| panic!("{name} 样本必须合法：{error}"));
        assert_eq!(facts.functions.len(), 1, "{name} 一个函数");
        assert_eq!(facts.functions[0].name, "handle", "{name} 函数名");
        assert_eq!(facts.functions[0].params, 6, "{name} 参数数");
        assert!(
            facts.functions[0].max_depth >= 4,
            "{name} 四层嵌套：{}",
            facts.functions[0].max_depth
        );
    }
}

#[test]
fn 按扩展名选提取器() {
    // 判断层不认扩展名之外的入口：认得的走提取，不认得的跳过。
    let rs = extract::extract("fn f() {}\n", Path::new("a.rs"));
    assert!(matches!(rs, Some(Ok(_))), "rs 走 syn 提取");
    let py = extract::extract("def f():\n    pass\n", Path::new("a.py"));
    assert!(matches!(py, Some(Ok(_))), "py 走 tree-sitter");
    assert!(
        extract::extract("x", Path::new("a.md")).is_none(),
        "md 不认"
    );
    for path in ["a.rs", "a.py", "a.go", "a.ts", "a.mts", "a.cts", "a.dart"] {
        assert!(extract::supports(Path::new(path)), "{path} 该认");
    }
    assert!(!extract::supports(Path::new("a.md")), "md 不该认");
}

#[test]
fn rust_非法源码报错不静默() {
    // 提不出来要报错，不能静默交一份空事实——那会让审查以为「没命中」。
    let error = rust_lang::extract("fn broken( {").expect_err("残缺源码必须报错");
    assert!(!error.is_empty(), "报错要带内容");
}

#[test]
fn 内嵌默认契约能解析且两段齐备() {
    // 内嵌默认是仓里那份的逐字拷贝（include_str! 同一个文件）；这条钉住它带得动
    // [[reflect]] 与 [[review]]——「缺 [[reflect]] 卡死反思命令」就是双源漂移的实样。
    let rules: Rules = toml::from_str(rules::EMBEDDED).expect("内嵌默认契约应能解析");
    assert_eq!(rules.reflect.len(), 4, "内嵌要有四条反思规则");
    assert_eq!(rules.review.len(), 6, "内嵌要有六条审查纪律");
    assert_eq!(rules.syntax.max_depth, 3, "阈值要与仓里那份一致");
}

// ---------- 契约查找：三入参分支逐个钉住 ----------

/// 一个用完就删的临时目录。
fn temp_root(name: &str) -> std::path::PathBuf {
    use std::sync::atomic::{AtomicU32, Ordering};
    static SEQ: AtomicU32 = AtomicU32::new(0);
    let seq = SEQ.fetch_add(1, Ordering::Relaxed);
    let path = std::env::temp_dir().join(format!(
        "qtcloud-code-assess-rules-{name}-{}-{seq}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&path);
    std::fs::create_dir_all(&path).expect("建临时目录");
    path
}

#[test]
fn 契约查找环境变量优先且指错要喊() {
    let dir = temp_root("env");
    let good = dir.join("mine.toml");
    std::fs::write(&good, "").expect("写契约");

    let found = rules::find_contract_from(Some(good.display().to_string()), dir.clone(), None)
        .expect("env 指向的文件存在");
    assert_eq!(found, Some(good), "环境变量最优先");

    let missing = dir.join("nope.toml");
    let error = rules::find_contract_from(Some(missing.display().to_string()), dir.clone(), None)
        .expect_err("指向不存在的文件是硬错，不静默落到下一层");
    assert!(error.contains("QTCLOUD_CODE_CONTRACT"), "{error}");
    assert!(error.contains("不存在"), "{error}");

    // 空串当没配，落到下一层——临时目录与 HOME 都空，三层皆无。
    let found =
        rules::find_contract_from(Some(String::new()), dir.clone(), None).expect("空串不是错");
    assert!(found.is_none(), "空串要落到下一层：{found:?}");
}

#[test]
fn 契约查找逐级往上两条相对路径与用户级() {
    let dir = temp_root("walk");
    let target = dir.join("src/cli/src/assess/default-contract.toml");
    std::fs::create_dir_all(target.parent().expect("父目录")).expect("建目录");
    std::fs::write(&target, "").expect("写契约");

    // 仓根起：命中第二条相对路径
    let found = rules::find_contract_from(None, dir.clone(), None)
        .expect("仓根该找到")
        .expect("有文件");
    assert_eq!(found, target, "src/cli/src/assess 那条");

    // crate 根起：命中第一条相对路径
    let found = rules::find_contract_from(None, dir.join("src/cli"), None)
        .expect("crate 根该找到")
        .expect("有文件");
    assert_eq!(found, target, "src/assess 那条");

    // 源码树没有 → 用户级
    let home = temp_root("home");
    let user_level = home.join(".config/qtcloud-code/code/default-contract.toml");
    std::fs::create_dir_all(user_level.parent().expect("父目录")).expect("建目录");
    std::fs::write(&user_level, "").expect("写契约");
    let found =
        rules::find_contract_from(None, home.join("nowhere"), Some(home.display().to_string()))
            .expect("用户级该找到")
            .expect("有文件");
    assert_eq!(found, user_level);

    // 三层全空 → None，由 load 退回内嵌默认
    let empty = temp_root("empty");
    let found = rules::find_contract_from(None, empty.clone(), Some(empty.display().to_string()))
        .expect("没有不是错");
    assert!(found.is_none(), "三层都空才轮到内嵌默认：{found:?}");
}

#[test]
fn 缺段契约按默认阈值补全() {
    // 各段都带 serde 默认：契约只写要改的那段，没写的段按默认，不越界。
    let rules: Rules = toml::from_str("").expect("空契约应按默认补全");
    assert_eq!(rules.syntax.max_depth, 3);
    assert_eq!(rules.syntax.max_function_lines, 60);
    assert_eq!(rules.syntax.max_params, 5);
    assert_eq!(rules.syntax.max_cognitive, 15);
    assert_eq!(rules.syntax.max_chain, 4);
    assert_eq!(rules.lexical.min_len, 3);
    assert!(
        rules.lexical.vague_names.iter().any(|item| item == "data"),
        "默认模糊词表"
    );
    assert!(rules.lexical.abbreviations.is_empty());
    assert!(rules.is_whitelisted("id"), "默认白名单");
    assert!(!rules.is_whitelisted("nope"));
    assert_eq!(rules.module.max_top_defs, 15);
    assert_eq!(rules.module.max_methods, 15);
    assert_eq!(rules.pragmatic.error_msg_min_chars, 12);
    assert_eq!(rules.pragmatic.missing_why_lines, 25);
    assert!(rules.pragmatic.uninformative_names.is_empty());
    assert!(rules.pragmatic.action_words.is_empty());
    assert!(rules.scope.exclude.is_empty());
    assert!(rules.reflect.is_empty());
    assert!(rules.review.is_empty());
}

#[test]
fn 显式路径读不了就报错不兜底() {
    let error = Rules::load(Some(std::path::Path::new("/nonexistent/contract.toml")))
        .expect_err("显式路径不兜底");
    assert!(error.contains("契约读不了"), "{error}");
}

#[test]
fn 事实面辅助方法() {
    let mut facts = Facts::default();
    facts.functions.push(super::ir::FunctionFacts {
        name: "total".to_string(),
        line: 2,
        end_line: 6,
        ..Default::default()
    });
    assert_eq!(facts.function_names(), vec!["total".to_string()]);
    assert_eq!(facts.functions[0].lines(), 5, "行数含首尾");
}
