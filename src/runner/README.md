# runner · 编程云最小运行环境

`src/runner` 是编程云 MVP 的最小运行环境（Go）：让应用真正跑起来。当前 `v0.1.0-alpha.4` 提供静态内容服务（`/preview/{app}/...` 草稿、`/a/{app}/...` 发布快照）、`app.yaml` manifest 解析校验、记录 CRUD API 与薄 JS SDK / 标准表单表格视图（按应用隔离）。内容来自 Provider 内部只读接口；记录存本地目录或 OSS。

线上：FC 3.0 函数 `qtcloud-code-runner-prod` + CDN 加速域名 `https://run.code.cloud.quanttide.com`（回源 FC HTTP 触发器，见 `manifests/terraform/runner.tf`），发布由 `.github/workflows/deploy-runner.yml` 在 `runner/*` tag 触发。

## 运行

```bash
LISTEN_ADDR=:8090 \
QTCLOUD_CODE_PROVIDER_BASE_URL=https://api.quanttide.com/qtcloud-code \
QTCLOUD_CODE_AUTH_CLIENT_ID=<服务账号 client_id> \
QTCLOUD_CODE_AUTH_CLIENT_SECRET=<服务账号 client_secret> \
QTCLOUD_CODE_STORE_PATH=data \
go run ./cmd/server
```

| 环境变量 | 默认 | 用途 |
|:---------|:-----|:-----|
| `LISTEN_ADDR` | `:8090` | 监听地址 |
| `QTCLOUD_CODE_PROVIDER_BASE_URL` | 必填 | Provider 基址（本地或线上 `https://api.quanttide.com/qtcloud-code`） |
| `QTCLOUD_CODE_AUTH_TOKEN_URL` | `<issuer>/oauth/token` | 身份云 token 端点（client_credentials 换取服务令牌） |
| `QTCLOUD_CODE_AUTH_ISSUER` | `https://api.quanttide.com/qtcloud-auth` | 身份云 issuer，用于推导 token 端点 |
| `QTCLOUD_CODE_AUTH_CLIENT_ID` / `_CLIENT_SECRET` | 无 | 服务账号凭据（scope `code:provider`）；配置后按 `client_credentials` 换取 15 分钟服务令牌并缓存续换 |
| `QTCLOUD_CODE_PROVIDER_TOKEN` | 无 | 静态服务令牌（未配置客户端凭据时的回退，适合本地联调） |
| `QTCLOUD_CODE_PROVIDER_TIMEOUT_SECONDS` | `30` | 读取 Provider 文件请求超时（秒） |
| `QTCLOUD_CODE_STORE_DRIVER` | `file` | 记录存储驱动：`file` 或 `oss` |
| `QTCLOUD_CODE_STORE_PATH` | `data`（file）/ 必填（oss） | file 驱动是本地目录，oss 驱动是桶名 |
| `QTCLOUD_CODE_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | oss 驱动端点 |
| `QTCLOUD_CODE_OSS_ACCESS_KEY_ID` / `_SECRET` | 无 | oss 驱动凭据 |

令牌与客户端凭据只在本服务持有，不下发浏览器或生成的应用。

## 路由

| 方法 | 路径 | 行为 |
|:-----|:-----|:-----|
| GET / HEAD | `/preview/{app}/...` | 读取绑定代码库草稿（`source=draft`），多文件与 SPA 回退 |
| GET / HEAD | `/a/{app}/...` | 读取当前发布快照（`source=published`） |
| GET | `/healthz` | 健康检查：`{"status":"ok"}` |
| GET | `/api/{app}/schema` | 返回 manifest；`?source=draft\|published` 可选（默认发布快照优先，未发布回退草稿） |
| GET / POST | `/api/{app}/records/{entity}` | 查询（`limit`/`offset`/字段精确过滤）与创建记录 |
| GET / PATCH / DELETE | `/api/{app}/records/{entity}/{id}` | 读取、部分更新、删除记录 |
| GET | `/preview\|a/{app}/__sdk.js` | 薄 JS SDK：`window.qtcloudCode.schema/records/renderForm/renderTable` |
| GET | `/preview\|a/{app}/__views/{view}` | 按 manifest 的 `views` 渲染标准表单/表格页面 |

内容交付协议：按扩展名定 `Content-Type`（HTML 严格 `text/html`）、`X-Content-Type-Options: nosniff`、`Content-Disposition: inline`、`ETag`/`Last-Modified` 条件请求 304、单段 Range 206（不满足回 416）、拒绝路径穿越、不暴露 `README.md` 与 `SOURCE.txt`、SPA 回退只对无扩展名路径生效、预览 `no-store`、发布资源 `public` 缓存。

记录字段按 manifest 校验：未知字段、类型不符、必填缺失、引用目标不存在回 `400 invalid_record`（带 `details`）；manifest 不合法回 `422 invalid_manifest`（带 `details`）。记录按应用隔离，草稿预览与发布访问共用同一份记录。

SDK 只调用同源 `/api/{app}/...`（自动带 `source=draft|published`），不持有任何管理凭据；标准视图页面与 SDK 使用同一套渲染逻辑。

## 校验

```bash
gofmt -l . && go vet ./... && go test ./...
```
