# Docker Hub 与 GitHub Release 发布指南

## 📋 概述

[build-docker.yml](build-docker.yml)（**Release & Docker Hub**）负责在打版本 Tag 或手动触发时，依次完成：

1. **发布前门禁校验**（Go `vet` + `-race` 单元测试、前端 `vue-tsc` + `eslint` + `vite build`）
2. **多架构 Docker 镜像构建与推送**（`linux/amd64` + `linux/arm64` 推送至 Docker Hub）
3. **自动创建 / 更新 GitHub Release**（自动生成 Changelog，并附带 Docker 拉取命令与镜像 Digest）

## ⚙️ 必需 Secrets 配置

在仓库 **Settings → Secrets and variables → Actions** 中添加以下 Secrets：

| Secret 名称 | 说明 |
| --- | --- |
| `DOCKERHUB_USERNAME` | Docker Hub 用户名（决定镜像仓库 `<username>/notify`） |
| `DOCKERHUB_TOKEN` | Docker Hub Access Token（建议具备 Read & Write 权限） |

> `GITHUB_TOKEN` 由 GitHub Actions 自动注入，无需手动配置（工作流已声明 `contents: write` 权限用于发布 Release）。

## 🚀 发布方式

### 方式一：推送 Git Tag 自动发布（推荐）

```bash
# 正式版本（自动推送 v0.2.0 / 0.2.0 / 0.2 / latest 镜像 + 创建正式 GitHub Release）
git tag v0.2.0
git push origin v0.2.0

# 预发布版本（自动标记 Pre-release，不覆盖 latest 标签）
git tag v0.2.0-beta.1
git push origin v0.2.0-beta.1
```

### 方式二：GitHub Actions 页面手动触发（`workflow_dispatch`）

进入仓库 **Actions → Release & Docker Hub → Run workflow**，可自由组合以下参数：

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `version` | `""` | 版本号/标签（如 `v0.2.0`、`v0.2.0-rc.1`）；勾选 `create_release` 时必填，仅构建开发快照镜像可留空（默认 `dev-<sha>`） |
| `push_docker` | `true` | 是否构建并推送 `linux/amd64` & `linux/arm64` 镜像到 Docker Hub |
| `push_latest` | `true` | 是否同时更新 `latest` 标签（预发布版本与 `dev-*` 自动跳过） |
| `create_release` | `true` | 是否自动打 Tag 并创建 / 更新 GitHub Release |
| `prerelease` | `false` | 标记为 Pre-release（当 `version` 含 `-` 时自动为 `true`） |
| `draft` | `false` | 创建为草稿 Release，便于发布前二次编辑说明 |
| `skip_tests` | `false` | 跳过发布前测试门禁（仅紧急情况使用） |

## 🏷️ 镜像标签规则

- **正式版（如 `v0.2.0`）**：`<username>/notify:v0.2.0`、`0.2.0`、`0.2`、`latest`
- **预发布版（如 `v0.2.0-rc.1`）**：`<username>/notify:v0.2.0-rc.1`、`0.2.0-rc.1`（不会覆盖 `latest`）
- **手动开发快照（`version` 留空且关闭 `create_release`）**：`<username>/notify:dev-<7位SHA>`
