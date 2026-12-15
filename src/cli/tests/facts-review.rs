//! `assess` 两道的集成测试：真的跑二进制，按退出码与输出判。
//!
//! 单元测试（`assess::tests`）验证契约与渲染，这里验证命令面：骨架出不出得来、
//! 体会记不记得进、多个人各记一条、缺 --user 时退不退出 2、事实面锚点带不带
//! file:line、目标缺席退不退 3。体会文件与 qtcloud-write 共用，本文件只测 code 侧
//! （domain = code）。

use std::io::Write as _;
use std::path::{Path, PathBuf};
use std::process::{Command, Stdio};

const BIN: &str = env!("CARGO_BIN_EXE_qtcloud-code");

/// 用仓里的契约，不用用户级那份（用户级可能被改过、没有 [[review]]）。
fn code_contract() -> String {
    format!(
        "{}/src/assess/default-contract.toml",
        env!("CARGO_MANIFEST_DIR")
    )
}

/// 一个用完就删的临时目录。
struct TempRoot {
    path: PathBuf,
}

impl TempRoot {
    fn new(name: &str) -> Self {
        // 并行跑时同名会互删，加一个进程内唯一序号。
        use std::sync::atomic::{AtomicU32, Ordering};
        static SEQ: AtomicU32 = AtomicU32::new(0);
        let seq = SEQ.fetch_add(1, Ordering::Relaxed);
        let path = std::env::temp_dir().join(format!(
            "qtcloud-code-assess-{}-{name}-{seq}",
            std::process::id()
        ));
        let _ = std::fs::remove_dir_all(&path);
        std::fs::create_dir_all(&path).expect("建临时目录");
        Self { path }
    }

    fn path(&self) -> &Path {
        &self.path
    }
}

impl Drop for TempRoot {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.path);
    }
}

struct Outcome {
    code: i32,
    stdout: String,
    stderr: String,
}

/// 跑一次，数据根固定到临时目录，避免污染真实的 XDG 数据。
fn run(data_root: &Path, cwd: &Path, args: &[&str]) -> Outcome {
    let output = Command::new(BIN)
        .args(args)
        .current_dir(cwd)
        .env("QTFOUNDER_DATA", data_root)
        .env("QTCLOUD_CODE_CONTRACT", code_contract())
        .output()
        .expect("二进制跑得起来");
    Outcome {
        code: output.status.code().expect("正常退出"),
        stdout: String::from_utf8_lossy(&output.stdout).to_string(),
        stderr: String::from_utf8_lossy(&output.stderr).to_string(),
    }
}

/// 记一条体会：正文走标准输入。
fn record(data_root: &Path, cwd: &Path, args: &[&str], body: &str) -> Outcome {
    let mut child = Command::new(BIN)
        .args(args)
        .current_dir(cwd)
        .env("QTFOUNDER_DATA", data_root)
        .env("QTCLOUD_CODE_CONTRACT", code_contract())
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .expect("二进制跑得起来");
    child
        .stdin
        .as_mut()
        .expect("有标准输入")
        .write_all(body.as_bytes())
        .expect("写标准输入");
    let output = child.wait_with_output().expect("跑完");
    Outcome {
        code: output.status.code().expect("正常退出"),
        stdout: String::from_utf8_lossy(&output.stdout).to_string(),
        stderr: String::from_utf8_lossy(&output.stderr).to_string(),
    }
}

fn write_doc(root: &Path, name: &str) {
    let text = "# 标题\n\n一段正文，用来当评审目标。\n";
    std::fs::write(root.join(name), text).expect("写文档");
}

#[test]
fn assess_review出骨架带体会节() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    write_doc(work.path(), "a.md");

    let out = run(data.path(), work.path(), &["assess", "review", "a.md"]);
    assert_eq!(out.code, 0, "零命中退 0：{}", out.stderr);
    assert!(out.stdout.contains("# 功能审查"), "{}", out.stdout);
    assert!(
        out.stdout.contains("## 使用体会"),
        "骨架该有体会节：{}",
        out.stdout
    );
    assert!(
        out.stdout.contains("--record"),
        "空态该提示怎么记：{}",
        out.stdout
    );
}

#[test]
fn assess_review体会缺user退2() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    write_doc(work.path(), "a.md");

    let out = record(
        data.path(),
        work.path(),
        &["assess", "review", "a.md", "--record"],
        "没有指明是谁的体会",
    );
    assert_eq!(out.code, 2, "缺 --user 是用法错：{}", out.stderr);
    assert!(out.stderr.contains("--user"), "{}", out.stderr);
}

#[test]
fn assess_review体会空正文退2() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    write_doc(work.path(), "a.md");

    let out = record(
        data.path(),
        work.path(),
        &["assess", "review", "a.md", "--record", "--user", "alice"],
        "   \n",
    );
    assert_eq!(out.code, 2, "空正文是用法错：{}", out.stderr);
}

#[test]
fn assess_review多人各记一条并列出() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    write_doc(work.path(), "a.md");

    let first = record(
        data.path(),
        work.path(),
        &["assess", "review", "a.md", "--record", "--user", "alice"],
        "alice 的判断",
    );
    assert_eq!(first.code, 0, "{}", first.stderr);
    let second = record(
        data.path(),
        work.path(),
        &["assess", "review", "a.md", "--record", "--user", "bob"],
        "bob 的判断",
    );
    assert_eq!(second.code, 0, "{}", second.stderr);

    let out = run(
        data.path(),
        work.path(),
        &["assess", "review", "a.md", "--experiences"],
    );
    assert_eq!(out.code, 0, "{}", out.stderr);
    assert!(out.stdout.contains("alice"), "{}", out.stdout);
    assert!(out.stdout.contains("bob"), "{}", out.stdout);
    assert!(
        out.stdout.contains("2 条"),
        "两个人该是两条：{}",
        out.stdout
    );
}

#[test]
fn assess_review体会出现在报告里() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    write_doc(work.path(), "a.md");

    record(
        data.path(),
        work.path(),
        &["assess", "review", "a.md", "--record", "--user", "alice"],
        "记在报告里的一条",
    );
    let out = run(data.path(), work.path(), &["assess", "review", "a.md"]);
    assert!(out.stdout.contains("记在报告里的一条"), "{}", out.stdout);
    assert!(out.stdout.contains("[alice]"), "{}", out.stdout);
}

#[test]
fn assess_review事实面锚点带file_line且有命中退1() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    // 短错误信息是事实面最硬的锚点之一：thin_error 自带 file:line
    std::fs::write(
        work.path().join("bad.rs"),
        "fn f(x: bool) {\n    if x {\n        panic!(\"bad\");\n    }\n}\n",
    )
    .expect("写样本");

    let out = run(data.path(), work.path(), &["assess", "review", "."]);
    assert_eq!(out.code, 1, "有锚点退 1：{}", out.stderr);
    assert!(
        out.stdout.contains("[thin_error]"),
        "短错误信息要出锚点：{}",
        out.stdout
    );
    assert!(
        out.stdout.contains("bad.rs:3"),
        "锚点要带 file:line：{}",
        out.stdout
    );
    assert!(
        out.stdout.contains("锚点不排序、不标严重度"),
        "严重度归判断：{}",
        out.stdout
    );
}

#[test]
fn assess_review目标缺席退3() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");

    let out = run(
        data.path(),
        work.path(),
        &["assess", "review", "/nonexistent-quanttide-target"],
    );
    assert_eq!(out.code, 3, "输入写法没错、对象不在 = 3：{}", out.stderr);
    assert!(out.stderr.contains("目标不在"), "{}", out.stderr);
}

#[test]
fn assess_review_json机器可读() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    write_doc(work.path(), "a.md");

    let out = run(
        data.path(),
        work.path(),
        &["assess", "review", "a.md", "--json"],
    );
    assert_eq!(out.code, 0, "{}", out.stderr);
    let parsed: serde_json::Value = serde_json::from_str(&out.stdout).expect("是合法 JSON");
    assert!(
        parsed["functional_questions"]
            .as_array()
            .is_some_and(|q| q.len() == 4),
        "四问要进 JSON：{}",
        out.stdout
    );
    assert!(
        parsed["rules"].as_array().is_some_and(|r| r.len() == 6),
        "六条纪律"
    );
}

#[test]
fn assess_reflect清单按需带例子() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");

    let plain = run(data.path(), work.path(), &["assess", "reflect"]);
    assert_eq!(plain.code, 0, "{}", plain.stderr);
    assert!(plain.stdout.contains("架构反思清单"), "{}", plain.stdout);
    assert!(
        !plain.stdout.contains("长什么样"),
        "缺省不打例子：{}",
        plain.stdout
    );

    let with_example = run(
        data.path(),
        work.path(),
        &["assess", "reflect", "--example"],
    );
    assert_eq!(with_example.code, 0, "{}", with_example.stderr);
    assert!(
        with_example.stdout.contains("长什么样"),
        "--example 连例子一起打：{}",
        with_example.stdout
    );
}

#[test]
fn assess_reflect收到路径说它不扫代码() {
    // 沿用 `review .` 习惯输入路径的人，最该先知道 reflect 不扫代码。
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");

    let out = run(data.path(), work.path(), &["assess", "reflect", "."]);
    assert_eq!(out.code, 2, "用法错退 2：{}", out.stderr);
    assert!(out.stderr.contains("不扫代码"), "{}", out.stderr);
}

#[test]
fn assess_reflect_json与按名取条() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");

    let json = run(data.path(), work.path(), &["assess", "reflect", "--json"]);
    assert_eq!(json.code, 0, "{}", json.stderr);
    let parsed: serde_json::Value = serde_json::from_str(&json.stdout).expect("是合法 JSON");
    assert_eq!(
        parsed.as_array().expect("是数组").len(),
        4,
        "四条反思规则全打"
    );

    let one = run(
        data.path(),
        work.path(),
        &["assess", "reflect", "unmarked-additions"],
    );
    assert_eq!(one.code, 0, "{}", one.stderr);
    assert!(
        one.stdout.contains("取 1/4"),
        "按名只取一条：{}",
        one.stdout
    );

    let miss = run(
        data.path(),
        work.path(),
        &["assess", "reflect", "no-such-rule"],
    );
    assert_eq!(miss.code, 2, "没有这条规则是用法错：{}", miss.stderr);
    assert!(
        miss.stderr.contains("契约里没有这条反思规则"),
        "{}",
        miss.stderr
    );
}

#[test]
fn 契约缺段时明说不静默() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");

    // 只写反思段：审查段缺席要喊，不能拿默认顶
    let only_reflect = work.path().join("only-reflect.toml");
    std::fs::write(
        &only_reflect,
        "[[reflect]]\nname = \"x\"\ndescription = \"d\"\nwhy = \"w\"\n",
    )
    .expect("写契约");
    let out = run(
        data.path(),
        work.path(),
        &[
            "assess",
            "review",
            ".",
            "--rules",
            only_reflect.to_str().expect("utf-8 路径"),
        ],
    );
    assert_eq!(out.code, 2, "{}", out.stderr);
    assert!(
        out.stderr.contains("契约里没有 [[review]]"),
        "{}",
        out.stderr
    );

    // 只写审查段：反思段缺席同样要喊
    let only_review = work.path().join("only-review.toml");
    std::fs::write(
        &only_review,
        "[[review]]\nname = \"x\"\ndescription = \"d\"\nwhy = \"w\"\n",
    )
    .expect("写契约");
    let out = run(
        data.path(),
        work.path(),
        &[
            "assess",
            "reflect",
            "--rules",
            only_review.to_str().expect("utf-8 路径"),
        ],
    );
    assert_eq!(out.code, 2, "{}", out.stderr);
    assert!(
        out.stderr.contains("契约里没有 [[reflect]]"),
        "{}",
        out.stderr
    );
}

#[test]
fn assess_review四类锚点都出() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    // 恒假分支 + 四层嵌套 + 六个参数：dead_branch / complex / interface 各自的阈都踩上
    // 两条四层嵌套链：认知负荷 1+2+3+4 两遍 = 20 > 阶 15
    std::fs::write(
        work.path().join("mix.rs"),
        "fn deep(a: bool, b: bool, c: bool, d: bool, e: bool, g: bool) -> u32 {\n    if false {\n        println!(\"never\");\n    }\n    if a {\n        if b {\n            if c {\n                if d {\n                    return 1;\n                }\n            }\n        }\n    }\n    if a {\n        if b {\n            if c {\n                if d {\n                    return 2;\n                }\n            }\n        }\n    }\n    0\n}\n",
    )
    .expect("写样本");

    let out = run(data.path(), work.path(), &["assess", "review", "."]);
    assert_eq!(out.code, 1, "有锚点退 1：{}", out.stderr);
    for kind in ["[function]", "[dead_branch]", "[complex]", "[interface]"] {
        assert!(out.stdout.contains(kind), "{kind} 该出锚点：{}", out.stdout);
    }
}

#[test]
fn assess_review解析失败的文件报出来但不中断() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    // 残缺 Rust → syn 报错；目录伪装成 .rs → 读文件失败；两种都要报，且不砸掉其余文件
    std::fs::write(work.path().join("broken.rs"), "fn broken( {").expect("写残缺源码");
    std::fs::create_dir(work.path().join("dir.rs")).expect("建同名目录");
    std::fs::write(
        work.path().join("good.rs"),
        "fn good(x: bool) {\n    if x {\n        panic!(\"bad\");\n    }\n}\n",
    )
    .expect("写正常样本");

    let out = run(data.path(), work.path(), &["assess", "review", "."]);
    assert_eq!(out.code, 1, "好文件照常出锚点：{}", out.stderr);
    let broken_lines = out
        .stderr
        .lines()
        .filter(|line| line.contains("解析失败"))
        .count();
    assert_eq!(broken_lines, 2, "两个坏文件都要报：{}", out.stderr);
}

#[test]
fn assess_review体会json与空态() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    write_doc(work.path(), "a.md");

    let empty = run(
        data.path(),
        work.path(),
        &["assess", "review", "a.md", "--experiences", "--json"],
    );
    assert_eq!(empty.code, 0, "{}", empty.stderr);
    let parsed: serde_json::Value = serde_json::from_str(&empty.stdout).expect("是合法 JSON");
    assert!(
        parsed["experiences"]
            .as_array()
            .is_some_and(|list| list.is_empty()),
        "空态是空数组：{}",
        empty.stdout
    );

    record(
        data.path(),
        work.path(),
        &["assess", "review", "a.md", "--record", "--user", "alice"],
        "alice 的判断",
    );
    let out = run(
        data.path(),
        work.path(),
        &["assess", "review", "a.md", "--experiences", "--json"],
    );
    assert_eq!(out.code, 0, "{}", out.stderr);
    let parsed: serde_json::Value = serde_json::from_str(&out.stdout).expect("是合法 JSON");
    let list = parsed["experiences"].as_array().expect("是数组");
    assert_eq!(list.len(), 1);
    assert_eq!(list[0]["user"], "alice");
    assert_eq!(list[0]["body"], "alice 的判断");
}

#[test]
fn assess_review_json带锚点与体会() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    std::fs::write(
        work.path().join("bad.rs"),
        "fn f(x: bool) {\n    if x {\n        panic!(\"bad\");\n    }\n}\n",
    )
    .expect("写样本");
    record(
        data.path(),
        work.path(),
        &["assess", "review", ".", "--record", "--user", "alice"],
        "json 里的一条",
    );

    let out = run(
        data.path(),
        work.path(),
        &["assess", "review", ".", "--json"],
    );
    assert_eq!(out.code, 1, "有锚点退 1：{}", out.stderr);
    let parsed: serde_json::Value = serde_json::from_str(&out.stdout).expect("是合法 JSON");
    let anchors = parsed["anchors"].as_array().expect("锚点是数组");
    assert!(!anchors.is_empty(), "{}", out.stdout);
    assert!(
        anchors
            .iter()
            .any(|a| a["kind"] == "thin_error" && a["line"] == 3),
        "锚点带 kind 与行号：{}",
        out.stdout
    );
    assert_eq!(parsed["rules"].as_array().expect("纪律是数组").len(), 6);
    let experiences = parsed["experiences"].as_array().expect("体会是数组");
    assert_eq!(experiences.len(), 1);
    assert_eq!(experiences[0]["user"], "alice");
}

#[test]
fn assess_review体会文件坏了不砸报告() {
    let data = TempRoot::new("data");
    let work = TempRoot::new("work");
    write_doc(work.path(), "a.md");
    std::fs::create_dir_all(data.path().join("review")).expect("建数据目录");
    std::fs::write(data.path().join("review/experiences.json"), "不是 JSON").expect("写坏存储");

    let out = run(data.path(), work.path(), &["assess", "review", "a.md"]);
    assert_eq!(out.code, 0, "体会坏了只丢体会，不砸报告：{}", out.stderr);
    assert!(out.stdout.contains("## 使用体会"), "{}", out.stdout);
}
