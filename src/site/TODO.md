# site TODO（技术实现与预发布任务）

> **分工（2026-12-29）**：本文件承载 Site **技术实现与预发布任务**；业务结果与正式版准入见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)，全局版本批次见根 [TODO.md](../../TODO.md)。

## 当前基线

- 无版本字段（CHANGELOG 定版 `0.1.0-alpha.2`）；最新 tag `site/v0.1.0-alpha.2`（已部署并回读）。
- 已有三核心功能文案、底层说明与入口链接；`manifests/terraform/site.tf`、`deploy-site.yml` 部署链路。

## 目标内容结构（`v0.1.0-alpha.1`）

- 首屏：标题「编程云」、定位「AI 写应用，用户提要求，应用能运行」；
- 三个核心功能：创建应用（描述需求自动生成）、修改应用（按反馈修改页面/功能/逻辑）、运行应用（在线预览、发布、访问链接）；
- 底层说明：Provider 保存代码库与应用快照、Runner 运行应用、CLI 供 AI Agent 操作；
- 开始入口：Lite 链接、CLI 安装命令、文档链接。

## 预发布任务

### `v0.1.0-alpha.1`：MVP 文案改版

- [x] 首屏定位、三个核心功能与底层说明改版
- [x] 开始入口改 Lite / CLI / 文档链接；移除旧六项能力文案
- [x] 文案与 `docs/intro/index.md` 核对一致（代码库/应用两概念、Runner、不依赖办公云）
- [x] 闸门：`cd src/site && npm run lint && npm run build`

### 发布与收口

- [x] CHANGELOG 定版；tag 触发 `deploy-site.yml`；线上回读页面与链接（`site/v0.1.0-alpha.1` / `alpha.2` 已部署，回读标题与三核心文案）

## 阻塞缺陷（Site 侧）

- 介绍页把未实现能力写成现状；出现旧六项能力或旧定位文案。
- 页面调用 provider/runner 接口或承载登录/操作。
