# ROADMAP

## [v0.4.0]

### Added

- [ ] 新增 app 命令组：create / list / pull / push / validate / run / publish
- [ ] Provider 客户端与配置：默认基址 https://api.quanttide.com/qtcloud-code、--base-url / 环境变量、Authorization: Bearer、--json 输出
- [ ] app create（POST /applications）与 app list（GET /applications）
- [ ] app pull（GET /applications/{app} + GET /codebases/{codebase}/files*）与 app push（PUT /codebases/{codebase}/files/{path...}）
- [ ] app validate（本地 manifest 与文件清单校验）与 app run（POST /applications/{app}/run）
- [ ] app publish（POST /applications/{app}/publish，打印访问链接）
- [ ] 错误面向 Agent 可读（保留服务端 code / message，非零退出码）与 mock / fake HTTP 测试（覆盖 create/pull/push/validate/run/publish 与错误分支）

### Changed

- [ ] 保留 audit / review / reflect / assess / scaffold / refactor / contract 为开发辅助，不占 MVP 主链路
- [ ] 文档与命令参考同步 app 命令组（user-guide、API 参考、README）
