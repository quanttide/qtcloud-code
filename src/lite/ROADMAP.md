# ROADMAP

## [v0.1.0]

### Added
- [ ] 应用列表页：GET /applications、空态与创建入口、状态与访问链接
- [ ] 创建应用流程：POST /applications 并发送 assistant 首条需求消息，生成后自动进入预览
- [ ] 预览区嵌入 Runner 多文件预览（读取 preview_url，iframe 渲染），不再仅单文件 srcdoc
- [ ] 发布区：POST /applications/{app}/publish，展示/复制访问链接，再次发布覆盖快照

### Changed
- [ ] 页面结构从「助手 / 代码」改为应用工作台：应用列表 → 应用详情（对话 + 预览 + 发布）
- [ ] 应用详情对话区改为应用绑定 codebase：{message, codebase}、codebase/changes、codebase/apply，复用现有 SSE 解析
- [ ] API 客户端迁移到 /applications*、/codebases/{codebase}/files*、/assistant/sessions/{id}/codebase/*、run、publish
- [ ] 错误提示本地化：401 / 404 / 409 / 422 展示可理解错误，不直接暴露状态码与堆栈

### Removed
- [ ] 一级「代码」页与交付物/文件树浏览从 MVP 主流程移除（折叠为调试抽屉或删除）
