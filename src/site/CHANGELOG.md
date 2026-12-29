# Changelog

本 scope 为 `site`（编程云介绍页），版本号与 tag 由用户定；发布走 `site/*` tag 触发 `deploy-site.yml`。

## [0.1.0-alpha.2] — 2026-12-29

### Fixed

- 入口 HTML 的标题与 meta description 同步改为 MVP 定位（「AI 写应用，用户提要求，应用能运行」），不再残留旧「约束驱动生成」文案

## [0.1.0-alpha.1] — 2026-12-29

### Changed

- 首屏与定位改为 MVP 口径「AI 写应用，用户提要求，应用能运行」；移除旧六项质量检测能力文案
- 三个核心功能：创建应用、修改应用、运行应用；底层说明：Provider（代码库与应用）、Runner（运行、结构校验与记录）、CLI（Agent 创建/修改/运行/发布）
- 开始入口改为 Lite、CLI 安装与四分区文档链接；文案与 `docs/intro/index.md` 对齐（代码库/应用两概念、Runner、不依赖办公云）

## [Unreleased]

### Added

- 初始化介绍页：定位（约束驱动生成）、痛点、六项能力、安装与 CI 用法
- `manifests/terraform`：OSS 桶 `qtcloud-code-site` + CDN `code.cloud.quanttide.com` + DNS
