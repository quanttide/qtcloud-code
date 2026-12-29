# site 开发指南

`src/site` 是编程云介绍页（Vite + React + TypeScript），对外回答「编程云是什么、能做什么」。线上地址 <https://code.cloud.quanttide.com>。

## 定位与边界

- 纯静态介绍页：定位「约束驱动生成」、六项能力、本机安装命令；
- 不读取 provider 接口，不承载登录、状态与操作；不内置版本号与排期；
- 入口引导在 Lite / Studio / CLI / 文档站，不在本页做业务操作。

## 内容结构

`src/site/src/App.tsx` 一份页面：

- 首屏：标题「编程云」、标语「约束驱动生成」、定位说明（约束定义、AI 生成、机器校验三步闭环）与「看源码」链接；
- 「为什么需要约束而不是劝告」：解释机器可判定的标准与人工 review 的差异；
- 「能做成的六件事」：多语言静态分析、增量质量检测、可配置规则系统、编译器级检测、项目结构检测、符号级代码变换；
- 「装到本机」：`cargo install qtcloud-code-cli`、`qtcloud-code review` 与 `--status` 用法；
- 页脚域名。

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
- 基础设施在 `manifests/terraform/site.tf`，域名为 `code.cloud.quanttide.com`，复用 `*.cloud.quanttide.com` 泛域名证书；
- 发布走 `site/*` tag，由 `qtcloud-devops release publish` 创建 tag 与 GitHub Release 后触发。
