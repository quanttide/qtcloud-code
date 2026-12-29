# ROADMAP

## [v0.1.0]

### Added

- [ ] 代码库文件直挂：GET /codebases/{codebase}/files 与 GET/PUT/DELETE /codebases/{codebase}/files/{path...}（写支持 If-Match）
- [ ] 应用模型与接口：GET/POST /applications、GET/DELETE /applications/{app}（codebase 绑定、manifest、status、preview_url / access_url、published）
- [ ] POST /applications/{app}/run：返回绑定代码库草稿的 Runner 预览地址
- [ ] POST /applications/{app}/publish：冻结草稿为 applications/<app>/published/<version>/ 快照并返回访问链接
- [ ] 发布前静态依赖检查：入口 index.html 存在、入口引用的相对路径资源在草稿中存在（文本匹配，不执行脚本）

### Changed

- [ ] assistant 会话改为 codebase 上下文：请求体 {message, codebase}、同步 codebases/<codebase>/files/、变更与写回改名 codebase/changes / codebase/apply
- [ ] 存储布局新增 applications/ 前缀，代码库文件与快照复用 internal/store 的 file/oss 与 ETag 能力
- [ ] 文档与迁移说明同步 MVP 模型（旧面冻结、Gitea 后置为代码库正本方案 B）

### Deprecated

- [ ] 冻结旧面：deliverable / contract / verification / submit 闸门不再扩展，验收后删除
