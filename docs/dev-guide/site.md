# site 开发指南

`src/site` 是编程云介绍页（Vite + React + TypeScript），线上地址 <https://code.cloud.quanttide.com>。

## 定位与边界

- 纯静态介绍页：对外回答「编程云是什么、能做什么、从哪里开始」；
- 不读取 provider/runner 接口，不承载登录、状态与操作；
- MVP 目标文案以三个核心功能为主：**创建应用、修改应用、运行应用**，以及「AI 写应用，用户提要求，应用能运行」；
- 入口引导在 Lite、CLI 与文档站，不在本页做业务操作。

> `0.1.0-alpha.1` 已按 MVP 文案改版：三核心功能、底层说明（Provider / Runner / CLI）与 Lite / CLI / 文档入口；旧六项能力文案已移除。

## 目标内容结构

- 首屏：标题「编程云」、定位「AI 写应用，用户提要求，应用能运行」；
- 三个核心功能：创建应用（描述需求自动生成）、修改应用（按反馈修改页面/功能/逻辑）、运行应用（在线预览、发布、访问链接）；
- 底层说明：Provider 保存应用与发布快照、Runner 运行应用、CLI 供 AI Agent 操作；
- 开始入口：Lite 链接、CLI 安装命令、文档链接。

## 本地开发与构建

```bash
cd src/site
npm ci
npm run dev      # 本地开发
npm run lint     # oxlint
npm run build    # tsc -b && vite build
```

## 部署

- `.github/workflows/deploy-site.yml`：推 `site/*` tag 时 `npm ci && npm run build`，上传 OSS 桶 `qtcloud-code-site`（产物长缓存、入口 no-cache）并刷新 CDN；
- 基础设施在 `manifests/terraform/site.tf`，域名 `code.cloud.quanttide.com`，复用 `*.cloud.quanttide.com` 泛域名证书；
- 发布走 `site/*` tag，由 `qtcloud-devops release publish` 触发。
