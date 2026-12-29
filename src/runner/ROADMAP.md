# ROADMAP

## [v0.1.0]

### Added

- [ ] 新增 src/runner（Go）进程与路由：/preview/{app}/ 运行草稿、/a/{app}/ 运行发布快照
- [ ] 多文件静态服务与内容交付协议：相对路径资源、SPA 回退、流式输出、Content-Type、nosniff、Range/206、ETag/304、路径穿越防护
- [ ] app.yaml manifest 解析与校验（实体、字段类型、必填与引用关系）
- [ ] 记录存储与数据 API：applications/<app>/records/<entity>/<record-id>.json，列表 / 创建 / 读取 / 更新 / 删除与字段精确过滤
- [ ] 表单/表格视图协议与薄 SDK：按 manifest views 渲染 form / table 并调用同源记录 API
- [ ] 应用隔离与安全：按 app 隔离代码、记录与发布快照，管理凭据不下发浏览器
- [ ] 配置与部署：LISTEN_ADDR、QTCLOUD_CODE_STORE_* / OSS_*、QTCLOUD_CODE_PROVIDER_BASE_URL、QTCLOUD_CODE_RUNNER_PUBLIC_BASE
- [ ] 端到端验收：class-manager 预览、记录 CRUD、发布访问与非法输入拒绝
