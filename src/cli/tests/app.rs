use std::collections::HashMap;
use std::io::{BufRead, BufReader, Read, Write};
use std::net::{TcpListener, TcpStream};
use std::process::{Command, Output};
use std::sync::{Arc, Mutex};
use std::thread;

#[derive(Debug, Clone)]
struct Request {
    method: String,
    target: String,
    headers: HashMap<String, String>,
    body: Vec<u8>,
}

#[derive(Debug, Clone)]
struct Response {
    status: u16,
    body: String,
    content_type: &'static str,
}

impl Response {
    fn json(status: u16, body: &serde_json::Value) -> Self {
        Self {
            status,
            body: body.to_string(),
            content_type: "application/json",
        }
    }
    fn json_text(status: u16, body: &str) -> Self {
        Self {
            status,
            body: body.to_string(),
            content_type: "application/json",
        }
    }
    fn bytes(status: u16, body: &str, content_type: &'static str) -> Self {
        Self {
            status,
            body: body.to_string(),
            content_type,
        }
    }
}

struct MockServer {
    url: String,
    requests: Arc<Mutex<Vec<Request>>>,
}

impl MockServer {
    fn new<F>(handler: F) -> Self
    where
        F: Fn(&Request) -> Response + Send + Sync + 'static,
    {
        let listener = TcpListener::bind("127.0.0.1:0").expect("bind mock server");
        let addr = listener.local_addr().unwrap();
        let requests = Arc::new(Mutex::new(Vec::new()));
        let recorded = Arc::clone(&requests);
        let handler = Arc::new(handler);
        thread::spawn(move || {
            for stream in listener.incoming() {
                let Ok(stream) = stream else { continue };
                let handler = Arc::clone(&handler);
                let recorded = Arc::clone(&recorded);
                thread::spawn(move || handle_connection(stream, handler, recorded));
            }
        });
        Self {
            url: format!("http://{addr}"),
            requests,
        }
    }

    fn requests(&self) -> Vec<Request> {
        self.requests.lock().unwrap().clone()
    }
}

fn handle_connection(
    stream: TcpStream,
    handler: Arc<dyn Fn(&Request) -> Response + Send + Sync>,
    recorded: Arc<Mutex<Vec<Request>>>,
) {
    let mut writer = match stream.try_clone() {
        Ok(clone) => clone,
        Err(_) => return,
    };
    let mut reader = BufReader::new(stream);
    let mut line = String::new();
    if reader.read_line(&mut line).is_err() {
        return;
    }
    let mut parts = line.split_whitespace();
    let method = parts.next().unwrap_or("").to_string();
    let target = parts.next().unwrap_or("").to_string();
    let mut headers = HashMap::new();
    loop {
        let mut header_line = String::new();
        if reader.read_line(&mut header_line).is_err() {
            return;
        }
        let trimmed = header_line.trim_end_matches(['\r', '\n']);
        if trimmed.is_empty() {
            break;
        }
        if let Some((key, value)) = trimmed.split_once(':') {
            headers.insert(key.trim().to_ascii_lowercase(), value.trim().to_string());
        }
    }
    let length: usize = headers
        .get("content-length")
        .and_then(|value| value.parse().ok())
        .unwrap_or(0);
    let mut body = vec![0u8; length];
    if length > 0 && reader.read_exact(&mut body).is_err() {
        return;
    }
    let request = Request {
        method,
        target,
        headers,
        body,
    };
    recorded.lock().unwrap().push(request.clone());
    let response = handler(&request);
    let reason = match response.status {
        200 => "OK",
        201 => "Created",
        204 => "No Content",
        400 => "Bad Request",
        401 => "Unauthorized",
        404 => "Not Found",
        413 => "Payload Too Large",
        422 => "Unprocessable Entity",
        500 => "Internal Server Error",
        502 => "Bad Gateway",
        _ => "OK",
    };
    let head = format!(
        "HTTP/1.1 {} {}\r\nContent-Type: {}\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
        response.status,
        reason,
        response.content_type,
        response.body.len()
    );
    let _ = writer.write_all(head.as_bytes());
    let _ = writer.write_all(response.body.as_bytes());
    let _ = writer.flush();
}

fn cli() -> Command {
    Command::new(env!("CARGO_BIN_EXE_qtcloud-code"))
}

fn run_cli(server: &MockServer, args: &[&str]) -> Output {
    cli()
        .env("QTCLOUD_CODE_API_BASE", &server.url)
        .env("QTCLOUD_CODE_TOKEN", "test-token")
        .env_remove("QTCLOUD_SERVICE_TOKEN")
        .args(args)
        .output()
        .expect("run cli")
}

fn app_json(name: &str) -> serde_json::Value {
    serde_json::json!({
        "name": name,
        "title": "班级管理",
        "description": "",
        "codebase": name,
        "status": "draft",
        "preview_url": "",
        "access_url": "",
        "created_at": "2026-12-29T10:00:00Z",
        "updated_at": "2026-12-29T10:00:00Z"
    })
}

const VALID_YAML: &str = "name: class-manager\ntitle: 班级管理\nentities:\n  classes:\n    fields:\n      name: {type: string, required: true}\n      grade: {type: string}\nviews:\n  - id: classes-table\n    type: table\n    entity: classes\n    columns: [name, grade]\n";
const INDEX_HTML: &str = "<script src=\"sub/main.js\"></script>";

#[test]
fn test_app_create_and_list() {
    let server = MockServer::new(|req| match (req.method.as_str(), req.target.as_str()) {
        ("POST", "/applications") => {
            let body: serde_json::Value = serde_json::from_slice(&req.body).unwrap();
            assert_eq!(body["name"], "class-manager");
            assert_eq!(body["title"], "班级管理");
            assert_eq!(body["description"], "管理班级");
            Response::json(201, &app_json("class-manager"))
        }
        ("GET", "/applications") => Response::json(
            200,
            &serde_json::json!({"applications": [app_json("class-manager")]}),
        ),
        _ => Response::json_text(
            404,
            r#"{"error":{"code":"not_found","message":"not found"}}"#,
        ),
    });

    let create = run_cli(
        &server,
        &[
            "app",
            "create",
            "class-manager",
            "--title",
            "班级管理",
            "--description",
            "管理班级",
            "--json",
        ],
    );
    assert!(
        create.status.success(),
        "stderr: {}",
        String::from_utf8_lossy(&create.stderr)
    );
    let created: serde_json::Value = serde_json::from_slice(&create.stdout).unwrap();
    assert_eq!(created["name"], "class-manager");
    assert_eq!(created["status"], "draft");
    let requests = server.requests();
    assert_eq!(requests[0].method, "POST");
    assert_eq!(requests[0].target, "/applications");
    assert_eq!(
        requests[0].headers.get("authorization").map(String::as_str),
        Some("Bearer test-token")
    );

    let list = run_cli(&server, &["app", "list", "--json"]);
    assert!(
        list.status.success(),
        "stderr: {}",
        String::from_utf8_lossy(&list.stderr)
    );
    let listed: serde_json::Value = serde_json::from_slice(&list.stdout).unwrap();
    assert_eq!(listed["applications"][0]["name"], "class-manager");
}

#[test]
fn test_app_pull_push_validate() {
    let state = Arc::new(Mutex::new(false));
    let state_clone = Arc::clone(&state);
    let server = MockServer::new(move |req| {
        let fail_push = *state_clone.lock().unwrap();
        match (req.method.as_str(), req.target.as_str()) {
            ("GET", "/applications/class-manager") => {
                Response::json(200, &app_json("class-manager"))
            }
            ("GET", "/codebases/class-manager/files") => Response::json(
                200,
                &serde_json::json!({"files": [
                    {"name": "app.yaml", "size": VALID_YAML.len(), "etag": "e1", "updated_at": ""},
                    {"name": "index.html", "size": INDEX_HTML.len(), "etag": "e2", "updated_at": ""},
                    {"name": "sub/main.js", "size": 14, "etag": "e3", "updated_at": ""}
                ]}),
            ),
            ("GET", "/codebases/class-manager/files/app.yaml") => {
                Response::bytes(200, VALID_YAML, "application/octet-stream")
            }
            ("GET", "/codebases/class-manager/files/index.html") => {
                Response::bytes(200, INDEX_HTML, "application/octet-stream")
            }
            ("GET", t) if t.contains("sub%2Fmain.js") => {
                Response::bytes(200, "console.log(1)", "application/octet-stream")
            }
            ("PUT", t) if t.starts_with("/codebases/class-manager/files/") => {
                if fail_push && t.ends_with("app.yaml") {
                    return Response::json_text(
                        422,
                        r#"{"error":{"code":"invalid_manifest","message":"app.yaml 不合法","details":[{"path":"name","message":"必填"}]}}"#,
                    );
                }
                Response::json(
                    200,
                    &serde_json::json!({"name": "x", "size": req.body.len(), "etag": "e", "updated_at": ""}),
                )
            }
            _ => Response::json_text(
                404,
                r#"{"error":{"code":"not_found","message":"not found"}}"#,
            ),
        }
    });

    let dir = tempfile::tempdir().unwrap();
    let dir_str = dir.path().to_string_lossy().to_string();

    let pull = run_cli(
        &server,
        &["app", "pull", "class-manager", &dir_str, "--json"],
    );
    assert!(
        pull.status.success(),
        "stderr: {}",
        String::from_utf8_lossy(&pull.stderr)
    );
    let pulled: serde_json::Value = serde_json::from_slice(&pull.stdout).unwrap();
    assert_eq!(pulled["files"].as_array().unwrap().len(), 3);
    assert_eq!(
        std::fs::read_to_string(dir.path().join("app.yaml")).unwrap(),
        VALID_YAML
    );
    assert_eq!(
        std::fs::read_to_string(dir.path().join("sub/main.js")).unwrap(),
        "console.log(1)"
    );
    assert!(
        server
            .requests()
            .iter()
            .any(|r| r.target.contains("sub%2Fmain.js")),
        "多段路径应以 %2F 编码"
    );

    std::fs::write(dir.path().join("sub/main.js"), "console.log(2)").unwrap();
    let push = run_cli(
        &server,
        &["app", "push", "class-manager", &dir_str, "--json"],
    );
    assert!(
        push.status.success(),
        "stderr: {}",
        String::from_utf8_lossy(&push.stderr)
    );
    let pushed: serde_json::Value = serde_json::from_slice(&push.stdout).unwrap();
    assert_eq!(pushed["pushed"], 3);
    let put_requests: Vec<_> = server
        .requests()
        .into_iter()
        .filter(|r| r.method == "PUT")
        .collect();
    assert_eq!(put_requests.len(), 3);
    let nested = put_requests
        .iter()
        .find(|r| r.target.contains("sub%2Fmain.js"))
        .expect("嵌套路径 PUT");
    assert_eq!(nested.body, b"console.log(2)");

    let validate = run_cli(
        &server,
        &["app", "validate", "class-manager", &dir_str, "--json"],
    );
    assert!(
        validate.status.success(),
        "stderr: {}",
        String::from_utf8_lossy(&validate.stderr)
    );
    let validated: serde_json::Value = serde_json::from_slice(&validate.stdout).unwrap();
    assert_eq!(validated["valid"], true);
    assert_eq!(validated["issues"].as_array().unwrap().len(), 0);

    // 本地校验失败：缺少依赖与 name 不一致
    std::fs::write(
        dir.path().join("index.html"),
        "<script src=\"missing.js\"></script>",
    )
    .unwrap();
    std::fs::write(
        dir.path().join("app.yaml"),
        VALID_YAML.replace("name: class-manager", "name: other-app"),
    )
    .unwrap();
    let invalid = run_cli(
        &server,
        &["app", "validate", "class-manager", &dir_str, "--json"],
    );
    assert!(!invalid.status.success());
    let issues: serde_json::Value = serde_json::from_slice(&invalid.stdout).unwrap();
    assert_eq!(issues["valid"], false);
    let rendered = issues["issues"].to_string();
    assert!(rendered.contains("missing.js"), "{rendered}");
    assert!(rendered.contains("不一致"), "{rendered}");

    // 服务端 422 错误保留 code/message 且非零退出
    std::fs::write(dir.path().join("app.yaml"), VALID_YAML).unwrap();
    std::fs::write(dir.path().join("index.html"), INDEX_HTML).unwrap();
    *state.lock().unwrap() = true;
    let failed = run_cli(
        &server,
        &["app", "push", "class-manager", &dir_str, "--json"],
    );
    assert!(!failed.status.success());
    let stderr = String::from_utf8_lossy(&failed.stderr);
    assert!(stderr.contains("invalid_manifest"), "{stderr}");
    assert!(stderr.contains("app.yaml 不合法"), "{stderr}");
}

#[test]
fn test_app_run_publish_and_errors() {
    let server = MockServer::new(|req| match (req.method.as_str(), req.target.as_str()) {
        ("POST", "/applications/class-manager/run") => Response::json(
            200,
            &serde_json::json!({"app": "class-manager", "preview_url": "https://apps.example/preview/class-manager/"}),
        ),
        ("POST", "/applications/class-manager/publish") => Response::json(
            200,
            &serde_json::json!({
                "app": "class-manager",
                "version": "v1",
                "url": "https://apps.example/a/class-manager/",
                "published_at": "2026-12-29T10:00:00Z"
            }),
        ),
        _ => Response::json_text(
            404,
            r#"{"error":{"code":"not_found","message":"应用不存在"}}"#,
        ),
    });

    let run = run_cli(&server, &["app", "run", "class-manager", "--json"]);
    assert!(
        run.status.success(),
        "stderr: {}",
        String::from_utf8_lossy(&run.stderr)
    );
    let run_json: serde_json::Value = serde_json::from_slice(&run.stdout).unwrap();
    assert_eq!(
        run_json["preview_url"],
        "https://apps.example/preview/class-manager/"
    );

    let publish = run_cli(&server, &["app", "publish", "class-manager", "--json"]);
    assert!(
        publish.status.success(),
        "stderr: {}",
        String::from_utf8_lossy(&publish.stderr)
    );
    let publish_json: serde_json::Value = serde_json::from_slice(&publish.stdout).unwrap();
    assert_eq!(publish_json["version"], "v1");
    assert_eq!(publish_json["url"], "https://apps.example/a/class-manager/");

    let missing = run_cli(&server, &["app", "validate", "missing", "--json"]);
    assert!(!missing.status.success());
    let stderr = String::from_utf8_lossy(&missing.stderr);
    assert!(stderr.contains("not_found"), "{stderr}");
    assert!(stderr.contains("应用不存在"), "{stderr}");

    // 缺少令牌时直接报错且不发请求
    let before = server.requests().len();
    let no_token = cli()
        .env("QTCLOUD_CODE_API_BASE", &server.url)
        .env_remove("QTCLOUD_CODE_TOKEN")
        .env_remove("QTCLOUD_SERVICE_TOKEN")
        .args(["app", "list"])
        .output()
        .unwrap();
    assert!(!no_token.status.success());
    assert!(String::from_utf8_lossy(&no_token.stderr).contains("令牌"));
    assert_eq!(server.requests().len(), before);
}
