use std::path::{Path, PathBuf};

use clap::{Args, Subcommand};
use serde::Serialize;

use super::client::{Application, Client, DEFAULT_BASE_URL};
use super::manifest::{ValidationIssue, validate_directory};

/// app 命令组的通用参数。
#[derive(Debug, Clone, Args)]
pub struct CommonArgs {
    /// Provider 基址（默认取 QTCLOUD_CODE_API_BASE 或线上地址）
    #[arg(long)]
    pub base_url: Option<String>,
    /// 身份云服务令牌（默认取 QTCLOUD_CODE_TOKEN）
    #[arg(long)]
    pub token: Option<String>,
    /// 输出结构化 JSON
    #[arg(long)]
    pub json: bool,
}

/// app 生命周期子命令。
#[derive(Debug, Clone, Subcommand)]
pub enum AppAction {
    /// 创建应用（缺省同时创建同名代码库）
    Create {
        /// 应用名（slug）
        name: String,
        /// 应用标题
        #[arg(long)]
        title: String,
        /// 应用说明
        #[arg(long)]
        description: Option<String>,
        #[command(flatten)]
        common: CommonArgs,
    },
    /// 列出应用
    List {
        #[command(flatten)]
        common: CommonArgs,
    },
    /// 拉取应用草稿到本地目录
    Pull {
        /// 应用名
        app: String,
        /// 本地目录
        dir: String,
        #[command(flatten)]
        common: CommonArgs,
    },
    /// 推送本地目录到应用草稿（不发布）
    Push {
        /// 应用名
        app: String,
        /// 本地目录
        dir: String,
        #[command(flatten)]
        common: CommonArgs,
    },
    /// 校验本地 manifest、入口与相对依赖
    Validate {
        /// 应用名
        app: String,
        /// 本地目录（默认当前目录）
        dir: Option<String>,
        #[command(flatten)]
        common: CommonArgs,
    },
    /// 运行应用并返回预览地址
    Run {
        /// 应用名
        app: String,
        #[command(flatten)]
        common: CommonArgs,
    },
    /// 发布当前草稿并返回访问地址
    Publish {
        /// 应用名
        app: String,
        #[command(flatten)]
        common: CommonArgs,
    },
}

/// 执行 app 命令。
pub fn run_app(action: AppAction) -> Result<(), String> {
    match action {
        AppAction::Create {
            name,
            title,
            description,
            common,
        } => create(&name, &title, description.as_deref(), &common),
        AppAction::List { common } => list(&common),
        AppAction::Pull { app, dir, common } => pull(&app, &dir, &common),
        AppAction::Push { app, dir, common } => push(&app, &dir, &common),
        AppAction::Validate { app, dir, common } => {
            validate(&app, dir.as_deref().unwrap_or("."), &common)
        }
        AppAction::Run { app, common } => run(&app, &common),
        AppAction::Publish { app, common } => publish(&app, &common),
    }
}

fn build_client(common: &CommonArgs) -> Result<Client, String> {
    let base_url = common
        .base_url
        .clone()
        .or_else(|| std::env::var("QTCLOUD_CODE_API_BASE").ok())
        .filter(|value| !value.trim().is_empty())
        .unwrap_or_else(|| DEFAULT_BASE_URL.to_string());
    let token = common
        .token
        .clone()
        .or_else(|| std::env::var("QTCLOUD_CODE_TOKEN").ok())
        .or_else(|| std::env::var("QTCLOUD_SERVICE_TOKEN").ok())
        .unwrap_or_default();
    if token.trim().is_empty() {
        return Err("缺少服务令牌：请传 --token 或设置 QTCLOUD_CODE_TOKEN".to_string());
    }
    Ok(Client::new(&base_url, token.trim()))
}

fn print_json<T: Serialize>(value: &T) -> Result<(), String> {
    let text = serde_json::to_string_pretty(value).map_err(|e| format!("序列化输出失败: {e}"))?;
    println!("{text}");
    Ok(())
}

fn create(
    name: &str,
    title: &str,
    description: Option<&str>,
    common: &CommonArgs,
) -> Result<(), String> {
    let client = build_client(common)?;
    let app = client
        .create_application(name, title, description)
        .map_err(|e| e.to_string())?;
    if common.json {
        print_json(&app)?;
    } else {
        println!(
            "已创建应用 {}（{}），代码库 {}，状态 {}",
            app.name,
            app.title,
            if app.codebase.is_empty() {
                app.name.as_str()
            } else {
                app.codebase.as_str()
            },
            app.status
        );
    }
    Ok(())
}

fn list(common: &CommonArgs) -> Result<(), String> {
    let client = build_client(common)?;
    let applications = client.list_applications().map_err(|e| e.to_string())?;
    if common.json {
        print_json(&serde_json::json!({ "applications": applications }))?;
    } else if applications.is_empty() {
        println!("暂无应用");
    } else {
        for app in &applications {
            let link = if app.access_url.is_empty() {
                "-"
            } else {
                app.access_url.as_str()
            };
            println!("{}\t{}\t{}\t{}", app.name, app.title, app.status, link);
        }
    }
    Ok(())
}

fn safe_local_path(raw: &str) -> Result<PathBuf, String> {
    if raw.is_empty() || raw.contains('\\') || raw.starts_with('/') {
        return Err(format!("非法文件路径: {raw}"));
    }
    let mut out = PathBuf::new();
    for segment in raw.split('/') {
        if segment.is_empty() || segment == "." || segment == ".." {
            return Err(format!("非法文件路径: {raw}"));
        }
        out.push(segment);
    }
    Ok(out)
}

fn codebase_of(app: &Application) -> String {
    if app.codebase.is_empty() {
        app.name.clone()
    } else {
        app.codebase.clone()
    }
}

fn pull(app_name: &str, dir: &str, common: &CommonArgs) -> Result<(), String> {
    let client = build_client(common)?;
    let app = client
        .get_application(app_name)
        .map_err(|e| e.to_string())?;
    let codebase = codebase_of(&app);
    let files = client
        .list_codebase_files(&codebase)
        .map_err(|e| e.to_string())?;
    let root = Path::new(dir);
    std::fs::create_dir_all(root).map_err(|e| format!("创建目录失败 {dir}: {e}"))?;
    let mut pulled = Vec::with_capacity(files.len());
    for file in &files {
        let safe = safe_local_path(&file.name)?;
        let content = client
            .get_codebase_file(&codebase, &file.name)
            .map_err(|e| format!("拉取 {} 失败: {e}", file.name))?;
        let target = root.join(&safe);
        if let Some(parent) = target.parent() {
            std::fs::create_dir_all(parent).map_err(|e| format!("创建目录失败: {e}"))?;
        }
        std::fs::write(&target, content)
            .map_err(|e| format!("写入 {} 失败: {e}", target.display()))?;
        pulled.push(file.name.clone());
    }
    if common.json {
        print_json(&serde_json::json!({
            "app": app.name,
            "codebase": codebase,
            "dir": dir,
            "files": pulled,
        }))?;
    } else {
        println!(
            "已拉取 {} 个文件到 {}（代码库 {}）",
            pulled.len(),
            dir,
            codebase
        );
        for name in &pulled {
            println!("  {name}");
        }
    }
    Ok(())
}

fn push(app_name: &str, dir: &str, common: &CommonArgs) -> Result<(), String> {
    let root = Path::new(dir);
    if !root.is_dir() {
        return Err(format!("目录不存在: {dir}"));
    }
    let client = build_client(common)?;
    let app = client
        .get_application(app_name)
        .map_err(|e| e.to_string())?;
    let codebase = codebase_of(&app);

    let mut files: Vec<(String, PathBuf)> = Vec::new();
    for entry in walkdir::WalkDir::new(root).sort_by_file_name() {
        let entry = entry.map_err(|e| format!("遍历目录失败: {e}"))?;
        if !entry.file_type().is_file() {
            continue;
        }
        let relative = entry
            .path()
            .strip_prefix(root)
            .map_err(|e| format!("相对路径失败: {e}"))?;
        let rel = relative.to_string_lossy().replace('\\', "/");
        if rel.split('/').any(|segment| segment == ".git") {
            continue;
        }
        safe_local_path(&rel)?;
        files.push((rel, entry.path().to_path_buf()));
    }
    files.sort_by(|a, b| a.0.cmp(&b.0));

    let mut pushed = Vec::with_capacity(files.len());
    for (rel, path) in files {
        let content =
            std::fs::read(&path).map_err(|e| format!("读取 {} 失败: {e}", path.display()))?;
        client
            .put_codebase_file(&codebase, &rel, &content)
            .map_err(|e| format!("上传 {} 失败: {e}", rel))?;
        pushed.push(rel);
    }
    if common.json {
        print_json(&serde_json::json!({
            "app": app.name,
            "codebase": codebase,
            "dir": dir,
            "pushed": pushed.len(),
            "files": pushed,
        }))?;
    } else {
        println!(
            "已推送 {} 个文件到代码库 {}（草稿，未发布）",
            pushed.len(),
            codebase
        );
        for name in &pushed {
            println!("  {name}");
        }
    }
    Ok(())
}

fn validate(app_name: &str, dir: &str, common: &CommonArgs) -> Result<(), String> {
    let root = Path::new(dir);
    if !root.is_dir() {
        return Err(format!("目录不存在: {dir}"));
    }
    let client = build_client(common)?;
    client
        .get_application(app_name)
        .map_err(|e| e.to_string())?;
    let issues: Vec<ValidationIssue> = validate_directory(root, app_name);
    let valid = issues.is_empty();
    if common.json {
        print_json(&serde_json::json!({
            "app": app_name,
            "dir": dir,
            "valid": valid,
            "issues": issues,
        }))?;
    } else if valid {
        println!("校验通过: {dir}");
    } else {
        eprintln!("校验失败: {} 个问题", issues.len());
        for issue in &issues {
            eprintln!("  {}: {}", issue.path, issue.message);
        }
    }
    if valid {
        Ok(())
    } else {
        Err(format!("校验失败: {} 个问题", issues.len()))
    }
}

fn run(app_name: &str, common: &CommonArgs) -> Result<(), String> {
    let client = build_client(common)?;
    let response = client
        .run_application(app_name)
        .map_err(|e| e.to_string())?;
    if common.json {
        print_json(&response)?;
    } else {
        println!("预览地址: {}", response.preview_url);
    }
    Ok(())
}

fn publish(app_name: &str, common: &CommonArgs) -> Result<(), String> {
    let client = build_client(common)?;
    let response = client
        .publish_application(app_name)
        .map_err(|e| e.to_string())?;
    if common.json {
        print_json(&response)?;
    } else {
        println!(
            "已发布 {} {}：{}（发布于 {}）",
            response.app, response.version, response.url, response.published_at
        );
    }
    Ok(())
}
