# runner · 编程云最小运行环境

`src/runner` 是编程云 MVP 的最小运行环境（Go）：让应用真正跑起来。当前 `v0.1.0-alpha.1` 提供静态内容服务——`/preview/{app}/...` 运行绑定代码库的当前草稿，`/a/{app}/...` 运行当前发布快照；内容来自 Provider 内部只读接口。manifest 校验、记录 CRUD 与表单/表格视图在后续 alpha 加入。

## 运行

```bash
LISTEN_ADDR=:8090 \
QTCLOUD_CODE_PROVIDER_BASE_URL=https://api.quanttide.com/qtcloud-code \
QTCLOUD_CODE_PROVIDER_TOKEN=<身份云服务令牌> \
go run ./cmd/server
```

| 环境变量 | 默认 | 用途 |
|:---------|:-----|:-----|
| `LISTEN_ADDR` | `:8090` | 监听地址 |
| `QTCLOUD_CODE_PROVIDER_BASE_URL` | 必填 | Provider 基址（本地或线上 `https://api.quanttide.com/qtcloud-code`） |
| `QTCLOUD_CODE_PROVIDER_TOKEN` | 无 | 调用 Provider 内部只读接口的身份云服务令牌（`code:provider`） |
| `QTCLOUD_CODE_PROVIDER_TIMEOUT_SECONDS` | `30` | 读取 Provider 文件请求超时（秒） |

令牌只在本服务持有，不下发浏览器或生成的应用。

## 路由

| 方法 | 路径 | 行为 |
|:-----|:-----|:-----|
| GET / HEAD | `/preview/{app}/...` | 读取绑定代码库草稿（`source=draft`），多文件与 SPA 回退 |
| GET / HEAD | `/a/{app}/...` | 读取当前发布快照（`source=published`） |
| GET | `/healthz` | 健康检查：`{"status":"ok"}` |

内容交付协议：按扩展名定 `Content-Type`（HTML 严格 `text/html`）、`X-Content-Type-Options: nosniff`、`Content-Disposition: inline`、`ETag`/`Last-Modified` 条件请求 304、单段 Range 206（不满足回 416）、拒绝路径穿越、不暴露 `README.md` 与 `SOURCE.txt`、SPA 回退只对无扩展名路径生效、预览 `no-store`、发布资源 `public` 缓存。

## 校验

```bash
gofmt -l . && go vet ./... && go test ./...
```
