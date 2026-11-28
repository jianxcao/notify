# Notify - 统一多渠道消息通知中枢

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![GitHub stars](https://img.shields.io/github/stars/jianxcao/notify?style=social)](https://github.com/jianxcao/notify/stargazers)
[![GitHub forks](https://img.shields.io/github/forks/jianxcao/notify?style=social)](https://github.com/jianxcao/notify/network/members)
[![GitHub issues](https://img.shields.io/github/issues/jianxcao/notify)](https://github.com/jianxcao/notify/issues)
[![Docker Pulls](https://img.shields.io/docker/pulls/jianxcao/notify)](https://hub.docker.com/r/jianxcao/notify)
[![GitHub release](https://img.shields.io/github/v/release/jianxcao/notify)](https://github.com/jianxcao/notify/releases)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8.svg)](https://golang.org/)
[![Vue Version](https://img.shields.io/badge/Vue-3.5+-42b883.svg)](https://vuejs.org/)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://github.com/jianxcao/notify/pulls)

一个轻量、现代、可扩展的统一多渠道消息通知与编排中枢。支持 **企业微信应用 / 企微群机器人 / 钉钉 / 飞书 / Telegram** 多路并发触达，内置 **Emby 插件** 并保留外部 `.so` 插件体系，配备基于 **Apple 液态玻璃（Liquid Glass）** 与多套亮/暗主题打造的移动端 PWA 管理控制台。

---

## ✨ 核心特性

### 🚀 多渠道并发通知
- **企业微信应用（WeChat Work App）**：支持多实例、Access Token 自动缓存与并发刷新重试、指定成员投递与图文卡片。
- **企业微信群机器人（WeChat Work Webhook）**：支持群机器人 Key 配置与代理转发。
- **飞书（Feishu）**：基于官方开放平台 SDK，支持富文本、自动上传封面图片，自动识别 `open_id` / `union_id` / `user_id` / `chat_id` / `email`。
- **钉钉（DingTalk）**：支持 Markdown 消息、可选加签密钥（`secret`）与手机号 `@` 提醒。
- **Telegram**：支持多 `chat_id`、代理配置、图文推送与 Markdown 异常自动回退纯文本。

### 🧩 内置 Emby 插件与外部插件体系
- **内置 Emby 插件**：开箱即用，无需手动匹配 Go 版本编译 `.so`，自动解析 Emby 播放/暂停/停止/新剧入库事件、封面图片与外链（TMDB / IMDb / Trakt / Emby 主页）；老用户升级自动继承 `/config/plugins/emby/setting.json`。
- **外部 `.so` 插件扩展**：完整保留动态插件加载机制，支持将自定义 Go `.so` 插件放入 `PLUGINS_DIR` 热加载，并在 Web 端提供动态表单渲染与在线沙盒测试。

### 🎨 现代 Apple 液态玻璃多主题 UI & 移动端 PWA
- **6 套精选主题 + 跟随系统**：内建 **Apple 液态玻璃（浅色 / 深色）**、**极简昼白**、**暖砂纸感**、**碳黑工程**、**OLED 纯黑**，支持真实光学毛玻璃折射与动态状态栏配色。
- **极致轻量化与全端适配**：基于 Vue 3 + Pinia + UnoCSS + 原生 Design Tokens 构建，桌面端采用可折叠毛玻璃侧边栏，移动端提供安全区顶栏、底部悬浮液态玻璃导航栏与底部抽屉（Bottom Sheet），支持 **PWA 一键安装与离线资源缓存**。
- **分栏消息模板工作室**：支持 Go Template 语法（`upper` / `lower` / `trim` / `formatTime` / `{{if}}` 等），所有模板字段支持自动增高与拖拽缩放，提供一键插入变量、实时消息卡片预览、单条分享与批量 JSON 导入导出。
- **开发者友好与实时日志**：每个通知应用自动生成 `cURL` / `GET` / `Form-Data` / `PUT` 接入代码、内置双模测试台与高强度随机 Token 生成器；实时日志页通过 SSE 流式推送服务端事件，支持级别筛选、搜索、暂停缓冲与 `.log` 下载。

### 🔒 安全与稳定性
- 管理后台与 SSE 日志流统一受 HTTP Basic Auth 保护（常量时间校验，支持环境变量免鉴权模式）。
- 每个通知应用可独立开启 Bearer Token（`Authorization: Bearer <token>` 或 `?token=`）鉴权。
- YAML 配置文件原子替换写入（兼容 Docker 单文件挂载与软链接），API 编辑渠道时自动保留脱敏密钥（`***`）。

> 🛡️ **安全提醒与使用声明**
> 1. 生产环境部署请务必设置强管理员账号密码（`NOTIFY_USERNAME` / `NOTIFY_PASSWORD`），并为外部 Webhook 应用开启 Token 鉴权。
> 2. 建议通过 HTTPS 反向代理暴露服务并定期备份 `/config` 目录。
> 3. 本项目仅供学习与个人使用，请遵守各通知平台的使用规范。

---

## 🏗️ 系统架构

```
┌───────────────────────────┐    ┌───────────────────────────┐    ┌──────────────────┐
│     Web 管理控制台 (PWA)    │    │    Go 1.27 + Gin 服务      │    │    多渠道并发投递   │
│ Vue 3 + Pinia + UnoCSS    │───▶│ REST API · SSE 日志流      │───▶│ 企业微信应用/群机器 │
│ 6 套主题 · Apple 液态玻璃   │    │ 模板引擎 · 内置/外部插件链   │    │ 飞书 · 钉钉 · TG   │
└───────────────────────────┘    └─────────────┬─────────────┘    └──────────────────┘
                                               │
                                               ▼
                                 ┌───────────────────────────┐
                                 │  YAML 原子配置 & 插件目录   │
                                 │  /config/config.yaml      │
                                 │  /config/plugins/*        │
                                 └───────────────────────────┘
```

---

## 🎨 界面预览

### 仪表盘（Apple 液态玻璃 · 深色 / 浅色）

实时展示事件接入层 → Notify 路由核心 → 多渠道触达拓扑、系统指标卡与应用快捷测试入口：

![仪表盘 - Apple 液态玻璃深色](doc/img/dashboard-dark.png)

![仪表盘 - Apple 液态玻璃浅色](doc/img/dashboard-light.png)

### 多套亮 / 暗与 Apple 液态玻璃主题工作台

支持 6 套独立视觉主题与「跟随系统深浅色」实时切换，无需刷新页面：

![外观与液态玻璃主题](doc/img/themes.png)

### 通知应用管理与接入编排

可视化呈现每个应用的鉴权状态、插件/模板引擎与目标通知渠道，内置四协议接入文档与测试发送台：

![通知应用列表](doc/img/apps.png)

![编辑通知应用](doc/img/app-edit.png)

### 通知渠道管理

支持五大平台全彩品牌图标识别、应用绑定依赖提示与密钥脱敏保护：

![通知渠道列表](doc/img/notifiers.png)

![编辑通知渠道](doc/img/notifier-edit.png)

### 消息模板分栏工作室

左侧所有 Go 模板字段（标题、内容、链接、封面、目标）均支持自动增高与拖拽缩放，右侧实时模拟渲染效果并内置测试变量沙盒：

![消息模板列表](doc/img/templates.png)

![消息模板分栏编辑器](doc/img/template-edit.png)

### 插件中心与内置 Emby 动态配置

内置 `Emby插件` 开箱即用，同时支持外部 `.so` 插件动态表单配置与在线沙盒转换测试：

![Emby 插件动态配置](doc/img/plugins.png)

### 实时 SSE 运行日志终端

零延迟流式接收服务端结构化日志，支持级别计数过滤、关键词搜索、暂停缓存与导出：

![实时运行日志](doc/img/logs.png)

### 移动端响应式与 PWA 液态玻璃体验

专为手机浏览器与 PWA 独立窗口优化，提供底部悬浮液态玻璃导航栏与底部抽屉面板：

| 移动端仪表盘与液态玻璃底栏 | 底部抽屉（主题切换 & PWA 安装） |
| :---: | :---: |
| <img src="doc/img/mobile.png" alt="移动端仪表盘" width="320" /> | <img src="doc/img/mobile-sheet.png" alt="移动端底部抽屉" width="320" /> |

---

## 🚀 快速开始

### 使用 Docker Compose（推荐）

1. 创建 `docker-compose.yml`：

```yaml
services:
  notify:
    image: jianxcao/notify:latest
    container_name: notify
    ports:
      - "8088:8088"
    volumes:
      - ./config:/config
    environment:
      - TZ=Asia/Shanghai
      - NOTIFY_USERNAME=admin
      - NOTIFY_PASSWORD=change_me_strong_password
      - CONFIG_FILE=/config/config.yaml
      - PLUGINS_DIR=/config/plugins
      - LOG_LEVEL=info
      - LOG_FORMAT=text
    restart: unless-stopped
```

2. 启动服务：

```bash
mkdir -p ./config
docker compose up -d
```

3. 打开浏览器访问 `http://localhost:8088`，即可通过 Web 界面完成全部配置（支持在手机或桌面浏览器中点击「安装应用」以 PWA 独立应用模式运行）。

### 使用 Docker Run

```bash
mkdir -p ./config

docker run -d \
  --name notify \
  -p 8088:8088 \
  -v "$(pwd)/config:/config" \
  -e TZ=Asia/Shanghai \
  -e NOTIFY_USERNAME=admin \
  -e NOTIFY_PASSWORD=change_me_strong_password \
  -e CONFIG_FILE=/config/config.yaml \
  -e PLUGINS_DIR=/config/plugins \
  -e LOG_LEVEL=info \
  --restart unless-stopped \
  jianxcao/notify:latest
```

### 常用接入文档
- [Emby Webhook 配置说明](doc/emby.md)
- [PVE 告警配置说明](doc/pve.md)
- [Docker Hub 与 GitHub Release 自动发布配置](.github/workflows/DOCKER-HUB-SETUP.md)

---

## 💻 本地开发与构建

### 环境要求
- **Go**: `1.27.4+`
- **Node.js**: `22+` 与 `pnpm`

### 一键本地构建与启动

```bash
mkdir -p config-test/plugins && touch config-test/config.yaml
bash start.sh
```

或前后端分离热更新开发：

```bash
# 终端 1：启动后端 API（监听 8088）
cd backend
CONFIG_FILE=../config-test/config.yaml PLUGINS_DIR=../config-test/plugins PORT=8088 go run ./cmd/notify

# 终端 2：启动前端 Vite 开发服务（监听 5173，已自动代理 /api 到 8088）
cd frontend
pnpm install --frozen-lockfile
pnpm dev
```

---

## 📖 发送通知 API

通知接口同时支持 `POST`、`PUT`（JSON / `x-www-form-urlencoded` / `multipart/form-data`）与 `GET`（Query 参数）：

```bash
# 1. JSON POST（带 Bearer Token 鉴权）
curl -X POST "http://localhost:8088/api/v1/notify/prod_deploy" \
  -H "Authorization: Bearer your_secure_token" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "生产环境发布完成",
    "content": "**notify:v0.2.0** 已完成滚动更新并通过健康检查。",
    "level": "success",
    "image": "https://example.com/cover.png",
    "url": "https://ci.example.com/builds/819",
    "targets": ["ou_7d8a6e6df7621556ce0d21922b676706ccs", "user@example.com"]
  }'

# 2. GET Query 方式（支持通过 ?token= 传鉴权令牌）
curl "http://localhost:8088/api/v1/notify/prod_deploy?token=your_secure_token&title=告警&content=磁盘空间不足&level=warning"
```

### 核心接口一览

| 分类 | 方法与路径 | 说明 |
| --- | --- | --- |
| **健康检查** | `GET /api/v1/health` | 返回服务状态、版本、鉴权模式及已启用应用端点 |
| **通知推送** | `POST \| PUT \| GET /api/v1/notify/{app_id}` | 触发对应应用的插件/模板渲染与多渠道发送 |
| **应用管理** | `GET \| POST /api/v1/admin/apps`、`GET \| PUT \| DELETE /api/v1/admin/apps/{app_id}` | 通知应用 CRUD |
| **渠道管理** | `GET /api/v1/admin/notifiers`、`GET \| PUT \| DELETE /api/v1/admin/notifiers/{name}` | 通知渠道实例配置（自动脱敏与保留密钥） |
| **模板管理** | `GET \| POST /api/v1/admin/templates`、`GET \| PUT \| DELETE /api/v1/admin/templates/{id}` | Go 消息模板管理 |
| **插件管理** | `GET /api/v1/admin/plugins[/{id}]`、`PUT .../{config\|enable\|disable}`、`POST .../test` | 内置与外部插件配置、启停及沙盒测试 |
| **实时日志** | `GET /api/v1/logs/stream` | 受 Basic Auth 保护的 SSE 实时日志流 |

### 🎯 飞书接收者 ID 自动识别
- **open_id**：`ou_` 开头（用户应用内身份）
- **union_id**：`on_` 开头（用户跨应用统一身份）
- **chat_id**：`oc_` 开头（群组会话）
- **email**：包含 `@` 的邮箱地址
- **user_id**：其他字符串按租户内用户 ID 处理

---

## 🛠️ 项目结构与环境变量

```text
notify/
├── backend/
│   ├── cmd/notify/                 # 服务入口
│   └── pkg/
│       ├── app/                    # 通知编排与 Go 模板渲染引擎
│       ├── builtinplugins/emby/    # 内置 Emby 插件与内嵌 UI Schema
│       ├── config/                 # 并发安全与原子写入 YAML 配置管理
│       ├── logger/                 # 结构化日志与 SSE 广播流
│       ├── notifier/               # 企微/钉钉/飞书/Telegram 渠道实现
│       ├── pluginmgr/              # 内置 + 外部 .so 插件加载与升级兼容
│       ├── pluginsdk/              # 插件接口与反射适配器
│       └── server/                 # Gin HTTP/SSE 路由与鉴权中间件
├── frontend/
│   └── src/
│       ├── components/ui/          # 原生无障碍液态玻璃基础组件库
│       ├── components/layout/      # 桌面侧边栏、移动端底栏与主题工作台
│       ├── components/dialog/      # 应用/渠道/模板/插件业务弹窗
│       ├── pages/                  # 仪表盘/应用/渠道/模板/插件/日志/登录页
│       ├── store/                  # Pinia 状态与多主题引擎
│       └── styles/                 # 6 套主题 Token 与 Apple 液态玻璃样式
├── .github/workflows/              # CI 门禁、Docker Hub + Release 与插件构建
├── Dockerfile                      # Node 22 + Go 1.27.4 多阶段镜像构建
└── start.sh                        # 本地一键构建启动脚本
```

### 环境变量

| 变量名 | 描述 | 默认值 |
| --- | --- | --- |
| `NOTIFY_USERNAME` | 管理后台与日志流 Basic Auth 用户名（与密码同时配置时启用） | 空（免鉴权） |
| `NOTIFY_PASSWORD` | 管理后台与日志流 Basic Auth 密码 | 空（免鉴权） |
| `PORT` | HTTP 服务监听端口 | `8088` |
| `CONFIG_FILE` | YAML 主配置文件路径 | `/config/config.yaml` |
| `PLUGINS_DIR` | 插件配置与外部 `.so` 存放目录 | `/config/plugins` |
| `STATIC_DIR` | 前端静态构建目录 | `/app/static` |
| `LOG_LEVEL` | 日志级别（`debug` / `info` / `warn` / `error`） | `info` |
| `LOG_FORMAT` | 日志格式（`text` / `json`） | `text` |
| `TZ` | 时区设置 | `Asia/Shanghai` |

---

## 🌟 项目统计

![Star History Chart](https://api.star-history.com/svg?repos=jianxcao/notify&type=Date)

## 📝 许可证

本项目采用 [MIT 许可证](LICENSE) 开源，欢迎提交 Issue 与 Pull Request。

---

<div align="center">

**🌟 如果这个项目对您有帮助，欢迎点一个 Star！🌟**

Made with ❤️ by [jianxcao](https://github.com/jianxcao)

</div>
