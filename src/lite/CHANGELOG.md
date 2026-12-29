# Changelog

本 scope 为 `lite`（编程云轻量入口），版本号与 tag 由用户定；发布走 `lite/*` tag 触发 `deploy-lite.yml`。

## [0.1.0-alpha.10] — 2026-12-29

### Changed

- **应用工作台**：默认页改为应用列表（`GET /applications`），卡片展示标题、名称、说明、状态（草稿 / 已发布）、更新时间与访问链接；空态引导创建应用；创建表单（应用标识、标题、说明、首条需求）调 `POST /applications` 后打开应用详情并自动发送首条需求；列表/详情路由 `#/apps/{app}`
- **应用详情**：对话复用 assistant SSE 流式消息，请求体改为 `{message, codebase}`，回复后拉 `codebase/changes` 并展示待写回变更，确认后 `codebase/apply` 写回并刷新预览；预览区按 `POST /applications/{app}/run` 返回的 `preview_url` 嵌入 Runner 多文件 iframe；发布区调 `POST /applications/{app}/publish` 展示/复制访问链接与版本
- **API 客户端**：`/applications*`、`/codebases/{codebase}/files*`、`/assistant/sessions/{id}/codebase/*`、`run`、`publish`；错误提示本地化（401/403/404/409/422）；保留身份云登录与连接配置（只存服务地址）
- **下线旧页面**：删除「助手」「代码」一级页面与导航；旧 `AssistantPage.tsx` / `CodePage.tsx` 及旧接口函数移除；新增应用列表/详情与对应测试

## [0.1.0-alpha.8] — 2026-12-27

### Changed

- **破坏性**：访问凭据从手工填 `X-Qtcloud-Code-Token` 改为身份云登录（`react-quanttide-auth` + `quanttide-auth`，账号密码换访问令牌，请求带 `Authorization: Bearer`）；「连接」与本地配置只保存服务地址，令牌由身份云客户端保存
- 接口客户端请求头由 `X-Qtcloud-Code-Token` 改为 `Authorization: Bearer`

## [0.1.0-alpha.7] — 2026-12-19

### Changed

- 改为「助手」与「代码」两个页面（`#assistant` / `#code`，默认助手），顶部统一服务地址与令牌连接；原根路径架构图与 `#preview` 预览页下线重新实现
- 「代码」页：按代码库 → 交付物 → 文件浏览，HTML 走 iframe（`srcdoc` + `sandbox="allow-scripts"`），其余文件按文本展示
- 「助手」页：带代码库/交付物上下文调用 `/assistant/sessions/{sessionId}/messages`（SSE 流式回复），支持检查并写回交付物变更、释放/新建会话

### Removed

- 系统架构图契约、数据与渲染（已迁到 studio 的「架构」页）
- 旧 HTML 预览页与架构图事实守卫测试

## [0.1.0-alpha.6] — 2026-12-19

### Added

- HTML 预览页（`#preview` 或 `/preview`）：配置服务地址与 `X-Qtcloud-Code-Token` 后选择代码库、交付物与交付物内的 HTML 文件，通过 iframe（`srcdoc` + `sandbox="allow-scripts"`）渲染代码生成的页面；根路径的四层架构图保持不变
- `src/api/codeClient.ts`：provider 代码库/交付物/文件读取与本地连接配置（`qtcloud-code-lite.connection`）
- 测试补 `src/preview.test.tsx`（mock fetch 走通加载与 iframe 渲染）；修 `tests/architecture-source.test.ts` 中 qtdata 的 MCP 断言——`qtcloud-data` 已移除 `src/mcp-server`

### Changed

- 组框内端位也恒排一行：删掉组内每行密度的分档与 resize 逻辑（perRowFor / usePerRow），并列从头到尾没有行差；整图宽度恒定，窄屏 1:1 横向滚动保字号；测试补「组内端位同 y」断言（每组逐个查）

## [0.1.0-alpha.5] — 2026-12-09

### Changed

- 四条业务线的分组框从两列网格改为恒排一行：量潮课堂、量潮数据、量潮云、量潮咨询是左右关系，折成两行会读成上下；SVG 最小宽度取图的实际宽度（`minWidth`），窄屏不再缩小字号，改 1:1 横向滚动；组内每行密度档位保留，宽屏阈值 1600 → 2400；测试锁住四组同一行、四个 x 互不相同

## [0.1.0-alpha.4] — 2026-12-09

### Fixed

- 未分组的层（从哪进 / 谁在干活 / 背后靠谁）节点恒排一行，不再随窗口折行：四个服务端在中屏与手机上被折成两行两列或竖列，会读成先后流程；手机上整图不够宽改为横向滚动（SVG min-width 680px）；测试锁住四个服务端同 y 并列

## [0.1.0-alpha.3] — 2026-12-09

### Changed

- 架构图扩到四条业务线：新增量潮云（qtcloud）组（量潮云 Lite、工作台、门户）与量潮咨询（qtconsult）组（量潮咨询 Lite、门户），「谁在干活」层补 qtcloud-provider 与 qtconsult-provider（四条线各一个服务端）；图题改为「量潮四条业务线：四层依赖」
- 分组框改两列网格、组内节点按窗口三档折行（窄屏 1 / 中屏 2 / 宽屏 4）：四组并排会把字压太小，网格保持并列不读成层级；守卫测试补 qtcloud / qtconsult 两仓的端位域名与服务端接口回源

## [0.1.0-alpha.2] — 2026-12-09

### Changed

- 同层并列：量潮课堂与量潮数据两个分组框从上下堆叠改为同一行左右并排（同属「谁在用」层，是并列关系），窄屏改为每组每行一个节点，避免并排后字号过小；守卫测试锁住「同一行、左右错开」
- 删除过时文件 `.quanttide/product/`（product-profile.yaml、product-features.yaml）——产品档案一节早随 026e9ff 移除，全仓已无引用

## [0.1.0-alpha.1] — 2026-12-09

### Changed

- 节点文案按定义句重写：每节点三行——中文名、括号真名、一句通俗解释；用户定义逐字落地（量潮课堂服务端（qtclass-provider）管理量潮课堂的原始业务数据 / 量潮课堂小程序（qtclass-lite）学员访问课堂的入口 / 量潮身份云服务端（qtcloud-auth-provider）提供用户认证等功能的账号系统），Studio 统一叫工作台、CLI 统一叫命令行工具；层名改为「谁在用 / 从哪进 / 谁在干活 / 背后靠谁」（待定稿）
- 域名、接口路径等技术标识移入悬停（SVG `<title>`），不再占正行；删除旧 detail 里的技术行话（Go/FC 容器、九条路由、Flutter Web 等）与自造组件名 qtcloud-x-provider；死样式 .nodeMeta / .edge / .edgeHead / .edgeLabel 一并删除；守卫测试补两条：每节点必须有通俗解释、不得出现自造名

### Changed

- 四层结构定型：调用方（量潮课堂与量潮数据同层，虚线分区）→ 接入（公共 API 网关）→ 业务 provider（qtclass-provider 与 qtdata-provider 并列）→ 平台 provider（qtcloud-x-provider，目前实际依赖的是身份云 qtcloud-auth-provider）
- 砍掉 OSS 节点：存储不再进这张图；数据侧 provider 名称按业务口径叫 qtdata-provider

### Added

- 同一张图加入量潮数据（qtdata）这一组：调用方层用虚线框分成「量潮课堂」与「量潮数据」两个分区，各自列自己的端位（数据侧的解决方案清单 Lite、数据看板 Studio、生成 Blueprint 的 CLI、MCP 连接器）；核心服务层并列 qtclass-provider 与 qtcloud-provider；依赖层是 OSS 内容与报名、身份云
- 契约新增 `groups`（层内虚线分区）与渲染支持；守卫测试补 qtdata 侧事实（MCP 走 /qtcloud-auth、provider 的 /blueprints）

### Changed

- 连线全部去掉，只用分层表达：契约移除 `Edge`，页面不再画箭头与边标签；层序即依赖方向（调用方 → 接入 → 核心 → 它依赖的），层内节点并列

### Changed

- 删掉应用架构与部署架构两张图，改为一张围绕 qtclass-provider 的图：调用方（Lite / Studio / CLI）→ 公共 API 网关（/qtclass）→ qtclass-provider → 它依赖的 OSS 内容与报名、身份云（经网关 /qtcloud-auth 回查）
- 跨行的连线统一走「下沿→上沿」，跨行边不再按斜度判断锚点；汇入同一节点的多条边标签沿曲线错开，顶层三条不写字（会压方框且含义自明）

### Fixed

- 按源码修正应用架构：身份云经网关（`/qtcloud-auth` 前缀，客户端登录与 provider 回查 `/qtcloud-auth/userinfo` 同走这条）；删除「内容正本（教程仓）」节点——它产出文件、不是运行时服务，不属于系统架构；服务层改为 Provider 与身份云并列

### Changed

- 应用架构按运行链重排：Site 作为纯静态站单列最上层（不进运行链）；Lite / Studio / CLI 三个客户端端位并列；三者共用同一个公共 API 网关，网关转 provider，provider 读写 OSS 内容与报名；身份与教程仓移到最下层外部依赖

### Changed

- 架构图改为纵向分层：层与层自上而下，层内节点横排；宽屏每行 4 个、窄屏每行 2 个自动折行，手机上不再靠横向滑动

### Changed

- 拆成两张图：应用架构（跑起来谁调谁，断了功能就挂）与部署架构（改动发到哪，断了只是发布失败）。部署桶、CDN、证书只进部署图，内容桶与身份只进应用图，同一节点不跨图出现
- 契约改为 `diagrams[]`：每张图自带标题、一句问句、列定义与节点集合；节点改 `column` + `style`，不再硬编码三列

### Fixed

- 删掉 Site → 内容桶那条并不存在的依赖：Site 的招生文案是仓内 `data/*.md`，构建期打进包，运行时不发任何请求；OSS 只作为它的部署目标桶（`qtclass-site`），与内容桶 `qtclass-provider` 是两回事。内容桶节点相应改名并收短元信息

### Changed

- 重写为只有架构图：删掉能力、检测规则、支持语言、需求对照四节与「谁调谁」清单，页面上除图内标签外没有别的文字；节点放大（236×66），访问面顺序改为 Lite / Studio / Site / CLI 以消除连线交叉
- 产品档案数据（`data/product/`、`models/product.ts` 及其守卫）随文字一并移除，只留 `data/architecture/`

### Added

- 新增「系统构成 · 量潮课堂」一节：分层构图（访问面 / 数据面 / 支撑）画四个端位、系统级网关、数据面、OSS 内容与报名字典、身份与教程仓；图下按「谁调谁」逐条给调用关系，再逐件交代职责、入口、接口、输入与部署触发
- 事实取自 qtclass 仓的端位 README、deploy workflow 与 Terraform（FC / OSS），并加守卫测试：域名须在 workflow 逐字命中、接口路径与桶名须在 provider README 命中

### Added

- 初始化展示站：能力、检测规则（含阈值）、支持语言、需求对照四节，契约 `src/models/product.ts`
- 「文案不改写」守卫测试：页面条目须在产品档案 YAML 里逐字命中
- `manifests/terraform/lite.tf`：OSS 桶 `qtcloud-code-lite` + CDN `lite.code.cloud.quanttide.com` + DNS
