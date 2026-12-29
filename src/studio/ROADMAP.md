# ROADMAP

## [v0.1.0]

### Added

- [x] 保留侧边导航「预览」「架构」与身份云登录（POST /oauth/token，令牌仅当前会话内存）
- [x] 保留四层架构图作为内部认知资料
- [x] 校验与发布门禁：dart format、flutter analyze、flutter test 通过；studio/* tag 构建上传 qtcloud-code-studio 桶并刷新 CDN

### Changed

- [ ] 定位为内部预览/调试工具，不作为 MVP 用户主入口（主流程在 Lite 与 CLI）
- [ ] 预览页从代码库/交付物/文件选择改为应用级预览：读取应用 preview_url 并在 iframe 渲染
- [x] 文档同步 MVP 定位与迁移状态（不提供编辑、写回、发布与令牌持久化）
