# CHANGELOG

## [0.1.0-alpha.1] - 2026-12-29

### Added

- 初始化 runner：Go 工程骨架、`GET /healthz` 与路由挂载；配置 `LISTEN_ADDR`、`QTCLOUD_CODE_PROVIDER_BASE_URL`、`QTCLOUD_CODE_PROVIDER_TOKEN`、`QTCLOUD_CODE_PROVIDER_TIMEOUT_SECONDS`
- Provider 只读内容来源接口（`internal/contentsource.Source`）与 HTTP 实现（`internal/provider`）：按应用与 `source=draft|published` 读取绑定代码库草稿或发布快照文件，多段路径以 `%2F` 编码通过网关，携带身份云服务令牌
- 静态内容服务：`GET/HEAD /preview/{app}/...` 读草稿、`GET/HEAD /a/{app}/...` 读当前发布快照；支持多文件与目录 `index.html`、SPA 回退（仅无扩展名路径）、按扩展名定 `Content-Type`（HTML 严格 `text/html`）、`nosniff`、`inline`、ETag/Last-Modified 条件请求 304、单段 Range 206 与 416、路径穿越拒绝、`README.md` / `SOURCE.txt` 不暴露、预览 `no-store` / 发布 `public` 缓存策略
- 测试：Provider 客户端路径编码与错误映射、静态协议（Content-Type、Range/206、304、HEAD、路径穿越、元文件、SPA 回退、草稿与发布隔离、上游失败）
