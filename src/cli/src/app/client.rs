use std::io::Read;
use std::time::Duration;

use serde::{Deserialize, Serialize, de::DeserializeOwned};

/// Provider 基址默认值。
pub const DEFAULT_BASE_URL: &str = "https://api.quanttide.com/qtcloud-code";

/// 已发布应用信息。
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Published {
    #[serde(default)]
    pub version: String,
    #[serde(default)]
    pub published_at: String,
    #[serde(default)]
    pub url: String,
}

/// 应用对象。
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Application {
    pub name: String,
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub description: String,
    #[serde(default)]
    pub codebase: String,
    #[serde(default)]
    pub manifest: Option<serde_json::Value>,
    #[serde(default)]
    pub status: String,
    #[serde(default)]
    pub preview_url: String,
    #[serde(default)]
    pub access_url: String,
    #[serde(default)]
    pub published: Option<Published>,
    #[serde(default)]
    pub created_at: String,
    #[serde(default)]
    pub updated_at: String,
}

/// 代码库文件元信息。
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FileInfo {
    pub name: String,
    #[serde(default)]
    pub size: u64,
    #[serde(default)]
    pub etag: String,
    #[serde(default)]
    pub updated_at: String,
}

/// `app run` 响应。
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RunResponse {
    pub app: String,
    pub preview_url: String,
}

/// `app publish` 响应。
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PublishResponse {
    pub app: String,
    pub version: String,
    pub url: String,
    pub published_at: String,
}

#[derive(Debug, Deserialize)]
struct ApplicationsResponse {
    #[serde(default)]
    applications: Vec<Application>,
}

#[derive(Debug, Deserialize)]
struct FilesResponse {
    #[serde(default)]
    files: Vec<FileInfo>,
}

#[derive(Debug, Deserialize)]
struct ErrorEnvelope {
    error: ErrorPayload,
}

#[derive(Debug, Deserialize)]
struct ErrorPayload {
    #[serde(default)]
    code: String,
    #[serde(default)]
    message: String,
    #[serde(default)]
    details: Option<serde_json::Value>,
}

/// 客户端错误；保留服务端 `code` 与 `message`。
#[derive(Debug, Clone)]
pub struct ClientError {
    pub status: Option<u16>,
    pub code: Option<String>,
    pub message: String,
    pub details: Option<serde_json::Value>,
}

impl ClientError {
    fn new(status: Option<u16>, code: Option<String>, message: String) -> Self {
        Self {
            status,
            code,
            message,
            details: None,
        }
    }
}

impl std::fmt::Display for ClientError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match (&self.code, &self.details) {
            (Some(code), Some(details)) if !details.is_null() => {
                write!(f, "{code}: {} (details: {details})", self.message)
            }
            (Some(code), _) => write!(f, "{code}: {}", self.message),
            (None, _) => write!(f, "{}", self.message),
        }
    }
}

impl std::error::Error for ClientError {}

/// Provider HTTP 客户端。
#[derive(Debug, Clone)]
pub struct Client {
    base_url: String,
    token: String,
    agent: ureq::Agent,
}

impl Client {
    /// 构造客户端；base_url 去掉尾部斜杠。
    pub fn new(base_url: &str, token: &str) -> Self {
        let agent = ureq::AgentBuilder::new()
            .timeout(Duration::from_secs(60))
            .build();
        Self {
            base_url: base_url.trim_end_matches('/').to_string(),
            token: token.to_string(),
            agent,
        }
    }

    fn url(&self, path: &str) -> String {
        format!("{}{}", self.base_url, path)
    }

    fn auth_header(&self, request: ureq::Request) -> ureq::Request {
        request.set("Authorization", &format!("Bearer {}", self.token))
    }

    fn handle_json<T: DeserializeOwned>(
        &self,
        result: Result<ureq::Response, ureq::Error>,
    ) -> Result<T, ClientError> {
        let response = self.response(result)?;
        let text = response
            .into_string()
            .map_err(|e| ClientError::new(None, None, format!("读取响应失败: {e}")))?;
        serde_json::from_str(&text)
            .map_err(|e| ClientError::new(None, None, format!("解析响应失败: {e}")))
    }

    fn response(
        &self,
        result: Result<ureq::Response, ureq::Error>,
    ) -> Result<ureq::Response, ClientError> {
        match result {
            Ok(response) => Ok(response),
            Err(ureq::Error::Status(status, response)) => {
                let body = response.into_string().unwrap_or_default();
                Err(parse_api_error(status, &body))
            }
            Err(error) => Err(ClientError::new(None, None, format!("请求失败: {error}"))),
        }
    }

    /// 列出应用。
    pub fn list_applications(&self) -> Result<Vec<Application>, ClientError> {
        let response = self.handle_json::<ApplicationsResponse>(
            self.auth_header(self.agent.get(&self.url("/applications")))
                .call(),
        )?;
        Ok(response.applications)
    }

    /// 读取单个应用。
    pub fn get_application(&self, app: &str) -> Result<Application, ClientError> {
        let path = format!("/applications/{}", encode_segment(app));
        self.handle_json(self.auth_header(self.agent.get(&self.url(&path))).call())
    }

    /// 创建应用。
    pub fn create_application(
        &self,
        name: &str,
        title: &str,
        description: Option<&str>,
    ) -> Result<Application, ClientError> {
        let mut body = serde_json::json!({"name": name, "title": title});
        if let Some(description) = description {
            body["description"] = serde_json::Value::String(description.to_string());
        }
        self.handle_json(
            self.auth_header(self.agent.post(&self.url("/applications")))
                .send_json(body),
        )
    }

    /// 列出代码库文件元信息。
    pub fn list_codebase_files(&self, codebase: &str) -> Result<Vec<FileInfo>, ClientError> {
        let path = format!("/codebases/{}/files", encode_segment(codebase));
        let response = self.handle_json::<FilesResponse>(
            self.auth_header(self.agent.get(&self.url(&path))).call(),
        )?;
        Ok(response.files)
    }

    /// 读取代码库文件正文；多段路径整体以 `%2F` 编码以通过网关。
    pub fn get_codebase_file(&self, codebase: &str, path: &str) -> Result<Vec<u8>, ClientError> {
        let url = self.url(&format!(
            "/codebases/{}/files/{}",
            encode_segment(codebase),
            encode_path(path)
        ));
        let response = self.response(self.auth_header(self.agent.get(&url)).call())?;
        let mut reader = response.into_reader();
        let mut bytes = Vec::new();
        reader
            .read_to_end(&mut bytes)
            .map_err(|e| ClientError::new(None, None, format!("读取文件失败: {e}")))?;
        Ok(bytes)
    }

    /// 上传代码库文件草稿。
    pub fn put_codebase_file(
        &self,
        codebase: &str,
        path: &str,
        content: &[u8],
    ) -> Result<FileInfo, ClientError> {
        let url = self.url(&format!(
            "/codebases/{}/files/{}",
            encode_segment(codebase),
            encode_path(path)
        ));
        self.handle_json(
            self.auth_header(self.agent.put(&url))
                .set("Content-Type", "application/octet-stream")
                .send_bytes(content),
        )
    }

    /// 触发运行并返回预览地址。
    pub fn run_application(&self, app: &str) -> Result<RunResponse, ClientError> {
        let url = self.url(&format!("/applications/{}/run", encode_segment(app)));
        self.handle_json(self.auth_header(self.agent.post(&url)).call())
    }

    /// 发布当前草稿。
    pub fn publish_application(&self, app: &str) -> Result<PublishResponse, ClientError> {
        let url = self.url(&format!("/applications/{}/publish", encode_segment(app)));
        self.handle_json(self.auth_header(self.agent.post(&url)).call())
    }
}

fn parse_api_error(status: u16, body: &str) -> ClientError {
    if let Ok(envelope) = serde_json::from_str::<ErrorEnvelope>(body) {
        let code = envelope.error.code;
        let message = envelope.error.message;
        let code = if code.is_empty() { None } else { Some(code) };
        let message = if message.is_empty() {
            format!("HTTP {status}")
        } else {
            message
        };
        return ClientError {
            status: Some(status),
            code,
            message,
            details: envelope.error.details,
        };
    }
    let trimmed = body.trim();
    let message = if trimmed.is_empty() {
        format!("HTTP {status}")
    } else {
        trimmed.to_string()
    };
    ClientError::new(Some(status), None, message)
}

/// 对单个路径段做百分号编码。
pub fn encode_segment(raw: &str) -> String {
    encode_bytes(raw)
}

/// 对多段路径编码：斜杠也编码为 `%2F`，以通过网关单段 `{path}` 参数。
pub fn encode_path(raw: &str) -> String {
    encode_bytes(raw)
}

fn encode_bytes(raw: &str) -> String {
    let mut out = String::with_capacity(raw.len());
    for byte in raw.bytes() {
        match byte {
            b'A'..=b'Z' | b'a'..=b'z' | b'0'..=b'9' | b'-' | b'_' | b'.' | b'~' => {
                out.push(byte as char)
            }
            _ => out.push_str(&format!("%{byte:02X}")),
        }
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_encode_path_escapes_slash() {
        assert_eq!(encode_path("src/main.js"), "src%2Fmain.js");
        assert_eq!(encode_segment("class-manager"), "class-manager");
        assert_eq!(
            encode_path("素材/图片.png"),
            "%E7%B4%A0%E6%9D%90%2F%E5%9B%BE%E7%89%87.png"
        );
    }

    #[test]
    fn test_parse_api_error_keeps_code_and_message() {
        let err = parse_api_error(
            422,
            r#"{"error":{"code":"invalid_manifest","message":"app.yaml 不合法","details":[{"path":"name","message":"必填"}]}}"#,
        );
        assert_eq!(err.code.as_deref(), Some("invalid_manifest"));
        assert_eq!(err.message, "app.yaml 不合法");
        assert!(err.details.is_some());
        let text = err.to_string();
        assert!(text.contains("invalid_manifest"));
        assert!(text.contains("app.yaml 不合法"));
    }
}
