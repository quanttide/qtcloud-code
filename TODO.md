# qtcloud-code TODO（总体版本顺序与跨端验收）

> **文件分工（2026-12-29）**
> - **[ROADMAP.md](ROADMAP.md)**：业务目标分解、每个**正式版**的业务结果与准入。
> - **本 TODO**：只保留跨端的**版本顺序、依赖关系、总验收节点、跨端闸门与发布事项**；每个 scope 的具体实现任务、契约与勾选清单一律在各自 TODO：
>   [provider](src/provider/TODO.md) · [runner](src/runner/TODO.md) · [lite](src/lite/TODO.md) · [cli](src/cli/TODO.md) · [studio](src/studio/TODO.md) · [site](src/site/TODO.md)。
>
> **授权边界**：已授权调整各 scope 的 ROADMAP/TODO（规划层）。版本号与顺序是建议；改代码可按任务推进，但改版本字段、打 tag、部署、terraform apply、生产迁移属发布动作：预发布批次本地闸门绿后按既有授权发 alpha/beta 并线上回读，正式 tag 与生产变更需用户发令。

## 0. 当前技术基线（磁盘 + 线上事实）

| 端 | 版本字段 | 最新 tag | 已有技术能力 |
| :-- | :-- | :-- | :-- |
| provider | 无常驻版本文件（CHANGELOG 定版） | `provider/v0.1.0-alpha.9` | `codebase` 与代码库文件直挂、`applications`、`run` / `publish`、内部只读内容接口、assistant `codebase` 上下文、身份云服务 JWT、file/OSS 存储；`QTCLOUD_CODE_RUNNER_BASE_URL` 指向 `https://run.code.cloud.quanttide.com`；旧 `codebase → deliverable → files` 面冻结 |
| lite | 无版本字段（CHANGELOG 定版 `0.1.0-alpha.10`） | `lite/v0.1.0-alpha.10` | 应用工作台：应用列表、创建（含首条需求）、详情（对话写回 + Runner iframe 预览 + 发布链接）、身份云登录；已部署并回读 |
| studio | `pubspec.yaml` = `0.1.0-alpha.4` | `studio/v0.1.0-alpha.4` | 侧边导航「预览」「架构」、身份云登录、架构图、应用级预览（`preview_url` iframe + 状态/访问链接）；已部署并回读 |
| cli | `Cargo.toml` = `0.4.0-alpha.5` | `cli/v0.4.0-alpha.2`（新版本未发 tag） | `app create/list/pull/push/validate/run/publish`；audit / review / reflect / assess / scaffold / refactor / contract |
| site | 无版本字段（CHANGELOG 定版 `0.1.0-alpha.2`） | `site/v0.1.0-alpha.2` | 三核心功能与底层说明介绍页（Lite / CLI / 文档入口）；已部署并线上回读 |
| runner | 无版本字段（CHANGELOG 定版） | `runner/v0.1.0-alpha.4` | 静态服务、manifest 校验、`/api/{app}/schema`、记录存储（file/OSS）与 CRUD、薄 SDK 与标准视图、class-manager 端到端、client_credentials 服务令牌；已部署到 FC + 私有桶 + CDN 域名 `run.code.cloud.quanttide.com` |

线上事实：provider、lite、studio、site、runner 均有预发布部署链路（`deploy-provider.yml`、`deploy-lite.yml`、`release-studio.yml`、`deploy-site.yml`、`deploy-runner.yml`）；runner 已建 FC 函数、私有桶 `qtcloud-code-runner`、CDN 域名并回读核心路径。

provider `v0.1.0-alpha.9` 已部署并回读：`/healthz` 200、新旧路由返回鉴权 401；新增 15 条路由已登记到共享 API 网关（2026-12-29，DeployApi RELEASE）并回读均为鉴权 401（网关路径参数 `{path}` 仅单段，多段路径以 `%2F` 编码）。

runner `v0.1.0-alpha.4` 已部署并回读：`https://run.code.cloud.quanttide.com/healthz` 200；`/preview/class-manager/`、`/a/class-manager/`、`__sdk.js`、`__views/*`、`/api/class-manager/schema` 与记录 CRUD（创建班级/学员/记录并查询）经 CDN 全链路通过；`class-manager` 已由 provider `run`/`publish` 产出预览与访问链接并验证。入口为 CDN 回源 FC HTTP 触发器（FC 自定义域名要求域名备案到阿里云账号报 `InvalidICPLicense`），CDN 缓存关闭（`ttl=0`）并设 Host 为触发器域名。

### 0.1 全局判断（2026-12-29）

**已成立**：Provider 的应用/代码库/发布面、Runner 的运行与记录面、Site 介绍页、Lite/Studio 改版均已在预发布上线；API 级 `class-manager` 链路（创建 → 写文件 → run → publish → 预览/访问 → 记录读写）已跑通。

**阻塞与未验证（按优先级）**：

1. **客户端鉴权接缝（最高优先级）**：Provider `internal/auth` 只认身份云**服务 JWT**（`aud: qtcloud-code`、scope `code:provider`）；Lite/Studio 提交的却是身份云**用户登录令牌**（`POST /oauth/token` password grant）。按代码路径，浏览器登录后调用 Provider 会被 `401`。需要在 Provider 增加用户令牌校验分支（推荐）或引入 BFF；方案须在 `provider/v0.1.0-alpha.10` 定案并测试。
2. **assistant 线上闭环未回读**：Provider→pi（`QTCLOUD_PI_BASE_URL`）的会话创建、SSE 流式、`codebase/changes`、`codebase/apply` 尚未在线验证，直接影响「AI 生成应用」这一核心验收。
3. **真实浏览器验收未做**：依赖 1、2；需另一浏览器访问发布链接并刷新后记录仍在。
4. **发布收口未做**：CLI `v0.4.0-alpha.5` 未打 tag/crates 发布（需用户发令）；旧 `deliverable/contract/verification/submit` 面未删除（验收后）；Lite 入口 `index.html` 标题/meta 仍为旧「系统构成」文案。
5. **Runner 平台债**：域名入口为 CDN 绕开 FC 自定义域名（ICP 校验），缓存全关（`ttl=0`），证书续期绑定依赖本机脚本；正式版前需收口或明确接受并在运维文档记录。

**节奏结论**：实现面基本齐备，剩余工作集中在「鉴权接缝 + assistant 上线验证 + 浏览器验收 + 发布收口」；下一轮按 `v0.1.0-alpha.10`（Provider）→ `lite/v0.1.0-alpha.11` / `studio/v0.1.0-alpha.5` → `v0.1.0-beta.1` → 正式 `v0.1.0` 推进。

## 1. 目标架构与契约归属

```text
Lite / CLI / Studio（内部调试）
        │
        ▼
Provider（代码库 Codebase + 应用 Application + assistant 会话 + 发布动作）
        │
        ▼
Runner（运行草稿/发布快照 + manifest + 记录 CRUD + 表单/表格）
```

- 两个基本概念（Codebase / Application）与数据模型见根 [ROADMAP.md](ROADMAP.md) 与 [docs/intro/index.md](docs/intro/index.md)。
- Provider 目标契约与接口任务：[src/provider/TODO.md](src/provider/TODO.md)；Runner：[src/runner/TODO.md](src/runner/TODO.md)；
  Lite：[src/lite/TODO.md](src/lite/TODO.md)；CLI：[src/cli/TODO.md](src/cli/TODO.md)；
  Studio：[src/studio/TODO.md](src/studio/TODO.md)；Site：[src/site/TODO.md](src/site/TODO.md)。
- 全局接口文档见 `docs/api-references/`；未实现协议在文档中标「MVP 目标」。

## 2. 版本顺序（精确）

> 依赖顺序从上到下；6–12 在 provider `v0.1.0-alpha.6` 完成后可并行推进，按验收路径优先。具体任务与完成定义以各端 TODO 为准。

| 序号 | 版本 | 端 | 版本目标（一句话） | 细单 |
| :-- | :-- | :-- | :-- | :-- |
| 1 | `provider/v0.1.0-alpha.6` | provider | 代码库文件直挂、`applications`、`run`/`publish`、assistant 改 `codebase` 上下文、内部只读内容接口 | [provider TODO](src/provider/TODO.md) |
| 2 | `runner/v0.1.0-alpha.1` | runner | 工程骨架、Provider 内容来源接口、`/preview` 与 `/a` 静态服务与内容交付协议 | [runner TODO](src/runner/TODO.md) |
| 3 | `runner/v0.1.0-alpha.2` | runner | `app.yaml` manifest 校验与记录存储/CRUD | [runner TODO](src/runner/TODO.md) |
| 4 | `runner/v0.1.0-alpha.3` | runner | 表单/表格视图与薄 SDK、class-manager 端到端 | [runner TODO](src/runner/TODO.md) |
| 5 | `provider/v0.1.0-alpha.7` | provider | 验收加固、错误码补测、文档对齐与发布回读 | [provider TODO](src/provider/TODO.md) |
| 6 | `runner/v0.1.0-alpha.4` | runner | client_credentials 服务令牌 + FC 函数/私有桶/CDN 域名部署与回读 | [runner TODO](src/runner/TODO.md) |
| 7 | `provider/v0.1.0-alpha.8` | provider | 部署注入 `QTCLOUD_CODE_RUNNER_BASE_URL=https://run.code.cloud.quanttide.com` | [provider TODO](src/provider/TODO.md) |
| 8 | `provider/v0.1.0-alpha.9` | provider | 发布前依赖检查忽略 Runner 注入路径（`__sdk.js`、`__views/`） | [provider TODO](src/provider/TODO.md) |
| 9 | `cli/v0.4.0-alpha.3` | cli | Provider 客户端 + `app create` / `app list` | [cli TODO](src/cli/TODO.md) |
| 10 | `cli/v0.4.0-alpha.4` | cli | `app pull` / `app push` / `app validate` | [cli TODO](src/cli/TODO.md) |
| 11 | `cli/v0.4.0-alpha.5` | cli | `app run` / `app publish`、测试与文档 | [cli TODO](src/cli/TODO.md) |
| 12 | `lite/v0.1.0-alpha.9` | lite | 应用列表、创建应用与 API 客户端迁移 | [lite TODO](src/lite/TODO.md) |
| 13 | `lite/v0.1.0-alpha.10` | lite | 应用详情闭环（对话 + 预览 + 发布） | [lite TODO](src/lite/TODO.md) |
| 14 | `studio/v0.1.0-alpha.4` | studio | 应用级预览（读取 `preview_url`） | [studio TODO](src/studio/TODO.md) |
| 15 | `site/v0.1.0-alpha.1` | site | 三个核心功能与底层说明文案改版 | [site TODO](src/site/TODO.md) |
| 16 | `provider/v0.1.0-alpha.10` | provider | 身份云用户令牌接入（Lite/Studio）、assistant 线上闭环回读、契约核对 | [provider TODO](src/provider/TODO.md) |
| 17 | `lite/v0.1.0-alpha.11` | lite | 真实登录全链路（创建 → 对话生成/写回 → 预览 → 发布）、入口文案修正 | [lite TODO](src/lite/TODO.md) |
| 18 | `studio/v0.1.0-alpha.5` | studio | 真实登录后应用列表/预览验证 | [studio TODO](src/studio/TODO.md) |
| 19 | `cli/v0.4.0-alpha.5` | cli | 打 tag 与 crates.io 发布（需用户发令）；令牌获取方式确认 | [cli TODO](src/cli/TODO.md) |
| 20 | `v0.1.0-beta.1` | provider / runner / lite / studio / site（cli 0.4.0-beta.1，需发令） | 契约冻结；真实浏览器验收 `class-manager`；旧面删除；文档/README 收口 | 各端 TODO |
| 21 | `v0.1.0` 正式版 | provider / runner / lite / studio / site；cli `v0.4.0` | 满足根 ROADMAP §5 准入后由用户发令 | 各端 TODO「发布与收口」 |
| 22 | `v0.2.0-alpha` 及以后 | 视范围 | Gitea 作为代码库正本（方案 B）、发布版本回退、破坏性契约收口 | 各端 TODO「后续」 |

## 3. 跨端总验收节点

细节在对应端 TODO；根目录只定义检查节点：

1. **provider `v0.1.0-alpha.6` + runner `v0.1.0-alpha.1`～`alpha.4` 完成后**：provider 与 runner 全路由集成测试全绿（鉴权矩阵、发布快照与草稿隔离、静态交付协议、manifest、记录校验与隔离、路径安全）；`class-manager` 可在 `/preview` 创建班级、登记学员、查询记录，并经预发布域名走通 `run`/`publish`。
2. **cli `v0.4.0-alpha.5` 完成后**：`app create → pull → validate → push → run → publish` 本地/预发布跑通；mock 测试与错误分支全绿。
3. **lite `v0.1.0-alpha.10`、studio `v0.1.0-alpha.4`、site `v0.1.0-alpha.1` 完成后**：应用列表/详情/对话写回/预览/发布与真实流程一致；site 文案与 `docs/intro` 一致。
4. **正式 `v0.1.0` 前**：真实浏览器完成 `class-manager` 创建 → AI 生成 → 修改 → 预览 → 发布 → 另一浏览器访问并持久化记录的验收；文档/README 与实现一致。
   > **当前依赖**：先完成 `provider/v0.1.0-alpha.10` 的用户令牌接入与 assistant 线上回读，再发 `lite/v0.1.0-alpha.11` / `studio/v0.1.0-alpha.5` 验证。

## 4. 预发布节奏与工程闸门

1. **alpha**：契约/字段/端点/页面在真实代码中迭代，允许连发与修正；每个 alpha 必须本地闸门绿、可部署到预发布并线上回读核心路径；不承诺稳定。
2. **beta**：契约冻结，只修缺陷与体验；补齐正式版业务验收证据（由各端 TODO 定义）。
3. **rc（可选）**：只修阻塞、冻结回归；是否设置由发布时风险与用户决定。
4. **正式**：满足 ROADMAP §5 准入且用户发令；改版本字段 + CHANGELOG + tag，盯 CI/部署，线上回读。
5. **每端闸门命令**：见各端 TODO「闸门」；根目录不重复维护。实际执行前须全部通过。

## 5. 阻塞缺陷（命中即不得切对应正式版）

1. 发布链接运行的是草稿或错误应用；跨应用读取/修改代码或记录成立。
2. 发布缺少或未冻结 `app.yaml` / `index.html`；发布后修改草稿仍影响线上快照。
3. 记录丢失、跨应用混写或刷新后不持久化；引用校验可被绕过写入脏数据。
4. 路径穿越、元文件（`README.md`、`SOURCE.txt`）暴露，或管理凭据/服务令牌进入浏览器或生成的应用。
5. AI 写回丢文件却返回成功，或 `app.yaml` 不合法时仍写回/发布。
6. 发布前依赖检查失效，入口引用的静态资源缺失仍发布成功。
7. provider / runner 未配置鉴权时业务路由仍可访问；未配置 `QTCLOUD_PI_BASE_URL` 时 assistant 误报可用。
8. 旧 `deliverable` / `contract` / `verification` / `submit` 面在验收后被继续扩展，或重新成为主链路。
9. 客户端用户登录后调用 Provider 仍 `401`（用户令牌未接入），或靠向浏览器下发服务凭据绕过。
10. assistant 线上链路（provider → pi）未回读：无法由自然语言生成应用并写回代码库。

## 6. 发布与平台事项（跨端）

- 预发布 tag 触发真实部署：发布后必须线上回读（FC/OSS/CDN bundle）；冷启动 502 按既有重试判断，不把一次 504 当故障。
- provider 新增路由需在网关登记并回读；生产网关与 terraform 变更需用户发令。
- runner 已完成预发布部署资源：FC 函数 `qtcloud-code-runner-prod`、私有存储桶 `qtcloud-code-runner`、CDN 域名 `run.code.cloud.quanttide.com` 与 CI tag 触发（`deploy-runner.yml`）；正式发布前做资源与证书续期收口。
- 存储纪律：状态与发布快照进 Provider 桶；记录进 Runner 存储；`app.yaml` 与草稿不进镜像；环境隔离按既有平台约定。
- 文档四分区（`intro / user-guide / dev-guide / api-references`）与实现同步；README 同步 MVP 定位与 `src/runner`。
- 身份模型：服务令牌供 Runner/CLI/Agent，用户登录令牌供 Lite/Studio；两者均在 Provider 服务端验签，浏览器不持有服务凭据（用户令牌接入方案见 `provider/v0.1.0-alpha.10`）。
- Runner 入口与证书：预发布用 CDN 回源 FC 触发器并关闭缓存；正式版前确认接受该方案或完成域名备案后切 FC 自定义域名，证书续期脚本纳入运维。

## 7. 各端 TODO 索引

| 端 | 负责范围 | 细单 |
| :-- | :-- | :-- |
| provider | 代码库文件、应用模型、assistant、run/publish、旧面冻结 | [src/provider/TODO.md](src/provider/TODO.md) |
| runner | 静态运行、manifest、记录 CRUD、视图/SDK | [src/runner/TODO.md](src/runner/TODO.md) |
| lite | 应用列表与详情、对话、预览、发布 | [src/lite/TODO.md](src/lite/TODO.md) |
| cli | `app` 命令组、Provider 客户端、测试 | [src/cli/TODO.md](src/cli/TODO.md) |
| studio | 应用级预览、架构页、测试 | [src/studio/TODO.md](src/studio/TODO.md) |
| site | 三个核心功能文案与发布 | [src/site/TODO.md](src/site/TODO.md) |
