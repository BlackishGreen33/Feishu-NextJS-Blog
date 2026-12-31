<h1 align="center">Feishu NextJS Blog</h1>

<p align="center">
  <a href="https://github.com/BlackishGreen33/Feishu-NextJS-Blog"><img src="https://img.shields.io/github/stars/BlackishGreen33/Feishu-NextJS-Blog?style=flat&logo=github" alt="GitHub stars" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/github/license/BlackishGreen33/Feishu-NextJS-Blog" alt="License" /></a>
  <a href="https://nextjs.org/"><img src="https://img.shields.io/badge/Next.js-16.5.3-000000?logo=next.js" alt="Next.js" /></a>
  <a href="https://react.dev/"><img src="https://img.shields.io/badge/React-19.3.1-149eca?logo=react" alt="React" /></a>
  <a href="https://www.typescriptlang.org/"><img src="https://img.shields.io/badge/TypeScript-7.1.2-3178C6?logo=typescript&logoColor=white" alt="TypeScript" /></a>
  <a href="https://tailwindcss.com/"><img src="https://img.shields.io/badge/Tailwind_CSS-4.3.5-38B2AC?logo=tailwind-css&logoColor=white" alt="Tailwind CSS" /></a>
  <a href="https://open.feishu.cn/"><img src="https://img.shields.io/badge/Feishu-Wiki_Sync-00C2A8" alt="Feishu Wiki Sync" /></a>
  <a href="https://vercel.com/docs/vercel-blob"><img src="https://img.shields.io/badge/Vercel-Blob-black?logo=vercel" alt="Vercel Blob" /></a>
</p>

<p align="center">
  <a href="./README.md">繁體中文</a> · 简体中文 · <a href="./README.en.md">English</a>
</p>

<p align="center">
  一个以飞书知识库为内容来源的 Next.js 多语内容站示例，采用“同步后渲染”而不是前台直接嵌入飞书页面。
</p>

<p align="center">
  <a href="https://blog.blackishgreen.dpdns.org">Live Site</a>
  ·
  <a href="https://blackishgreen.vercel.app">Vercel Deployment</a>
  ·
  <a href="#亮点">亮点</a>
  ·
  <a href="#架构">架构</a>
  ·
  <a href="#快速开始">快速开始</a>
  ·
  <a href="#部署">部署</a>
</p>

<p align="center">
  <img src="./.github/assets/readme/homepage-dark.png" alt="Homepage screenshot" width="1200" />
</p>

> [!IMPORTANT]
> 这个项目的核心设计是 `Feishu Wiki / Docx -> Markdown + JSON + Assets -> Next.js Rendering`。内容会先同步并标准化，再交给站点渲染，而不是把飞书页面直接嵌进前端。

## 为什么做这个项目

大多数把文档平台当作内容源的站点，最终都会遇到几个问题：

- 前台直接嵌入第三方文档，SEO、样式控制和加载体验都受限
- 内容结构散落在不同页面，首页、列表页和详情页很难复用同一套数据模型
- 图片、附件、frontmatter、内链与多语言路由往往没有被统一标准化

这个项目的目标，是提供一个更工程化的实现方式：保留飞书作为写作入口，同时让 Next.js 站点拥有自己的内容模型、资源管线和部署策略。

## 亮点

- 以飞书知识库空间作为内容来源，通过官方 API 同步 Wiki / Docx 内容
- 由 Go 将飞书区块转为 Markdown，下载图片与附件并重写内链
- 使用统一的 `Article` 模型供首页、博客列表和文章详情页复用
- 支持 `zh-TW`、`zh-CN`、`en` 三语路由及对应的 canonical / alternate SEO 配置
- 内建文章搜索、命令面板搜索与 `Cmd/Ctrl + K` 快捷入口
- 站点包含首页、Dashboard、Projects、Blog、Learn、About、Contact、Guestbook、Playground
- Guestbook / Chat Widget 可选配 Firebase Realtime Database
- 支持本地文件存储与 Vercel Blob 两种资源后端
- 飞书事件通过 Vercel Queues 触发同步，GitHub Actions 每 6 小时补跑一次

## 架构

```mermaid
flowchart LR
    A["Feishu Wiki / Docx"] --> B["Go sync"]
    B --> C["Markdown"]
    B --> D["Article JSON Index"]
    B --> E["Downloaded Assets"]
    C --> F["Next.js App Router"]
    D --> F
    E --> F
    E --> G["Local Filesystem or Vercel Blob"]
    F --> H["Home / Blog / Learn / Projects / Dashboard / Guestbook"]
```

## 技术栈

| 层级                 | 技术                                       |
| -------------------- | ------------------------------------------ |
| Framework            | Next.js 16, React 19, TypeScript           |
| Styling              | Tailwind CSS 4, Framer Motion, next-themes |
| Backend              | Go 1.27.5, Next.js Go routes               |
| Content              | Feishu Open API, Markdown, YAML            |
| Data Fetching        | SWR, Axios                                 |
| Storage              | Local filesystem, Vercel Blob              |
| Interactive Features | Firebase, command palette, JS playground   |
| Quality Gates        | Oxlint, Prettier, TypeScript, Rstest       |

页面使用 App Router，繁中网址不加前缀，简中与英文分别使用 `/zh-CN`、`/en`。18 条 API 使用 Next.js 的[实验性 Go 路由](https://nextjs.org/blog/native-languages-in-nextjs)。`predev`、`prebuild` 和 `check:go` 通过 `scripts/prepare-go.ts` 准备多语言页面信息、课程目录、文章契约与 Go 模块。

[网站功能与发布规则](BUSINESS.md)

## 项目结构

```text
.
├── internal/                  # Go 业务逻辑与外部服务
├── .cache/feishu-blog/        # 本地同步的索引与文章
├── public/local-feishu-assets/# 本地下载的资源
├── data/feishu-blog/          # 随仓库提供的文章数据
├── public/feishu-assets/      # 随仓库提供的资源
├── scripts/                   # 同步与仓库工具脚本
│   ├── feishu-sync.ts         # 加载环境变量并启动 Go 命令
│   └── feishu-sync.go         # 调用共用的飞书发布流程
├── src/
│   ├── app/[locale]/          # 共享布局与多语言页面
│   ├── app/api/               # Go 路由，使用 experimental.goRoutes
│   ├── common/                # 共用组件、hooks、工具、数据契约与样式
│   ├── features/              # 按功能组织界面、请求与状态
│   ├── i18n/                  # 语言、文案与翻译类型
│   ├── layouts/               # 网站布局与导航
│   ├── proxy.ts               # 语言选择与网址重写
│   └── server/                # 预渲染与 SSR 使用的数据读取
├── README.md
├── README.zh-CN.md
└── README.en.md
```

## 快速开始

### 1. 安装依赖

使用 Node.js 24（`.nvmrc`）、pnpm 12.31.0（`package.json`）与 Go 1.27.5（`go.mod`）。Corepack 会选用项目指定的 pnpm。

```bash
corepack pnpm install --frozen-lockfile
corepack pnpm check:go
```

### 2. 创建本地环境变量

```bash
cp .env.example .env.local
```

只有同步飞书时需要填写 `FEISHU_*`。本地预览可以沿用仓库内的文章。

```bash
NEXT_PUBLIC_SITE_URL=http://localhost:3000
SITE_URL=http://localhost:3000
IMAGE_REMOTE_HOSTS=

FEISHU_APP_ID=
FEISHU_APP_SECRET=
FEISHU_SPACE_ID=
```

### 3. 从飞书同步内容

```bash
corepack pnpm feishu:sync
```

手动同步缺少凭证会报错。只想预览示例时可跳过这一步，`predev` 会用 `--optional` 安全跳过同步。

### 4. 启动开发服务器

```bash
corepack pnpm dev
```

当飞书凭证已经配置完成时，`predev` 会在启动前尝试同步一次内容。

## 环境变量

| Variable                                                                | Required   | Purpose                                |
| ----------------------------------------------------------------------- | ---------- | -------------------------------------- |
| `NEXT_PUBLIC_SITE_URL`                                                  | Yes        | SEO、sitemap 与公开链接使用的站点 URL  |
| `SITE_URL`                                                              | Yes        | 服务端 canonical URL 兜底值            |
| `FEISHU_APP_ID`                                                         | 飞书同步时 | 飞书应用凭证                           |
| `FEISHU_APP_SECRET`                                                     | 飞书同步时 | 飞书应用凭证                           |
| `FEISHU_SPACE_ID`                                                       | 飞书同步时 | 目标飞书知识库 space                   |
| `BLOB_READ_WRITE_TOKEN`                                                 | Optional   | 在生产环境启用 Vercel Blob             |
| `CRON_SECRET`                                                           | Optional   | 保护定时同步接口                       |
| `NEXT_PUBLIC_FIREBASE_*`                                                | Optional   | 启用 guestbook 与 chat widget          |
| `FIREBASE_ADMIN_*`                                                      | Optional   | 启用 guestbook API 层与服务端校验      |
| `GUESTBOOK_ADMIN_UIDS`                                                  | Optional   | 允许在留言板页执行隐藏/删除的 UID 列表 |
| `IMAGE_REMOTE_HOSTS`                                                    | Optional   | 额外允许的远程图片 host 列表           |
| `CONTACT_FORM_API_KEY`                                                  | Optional   | 联系表单发送密钥                       |
| `DEVTO_KEY`                                                             | Optional   | dev.to 读取 API 密钥                   |
| `GITHUB_READ_USER_TOKEN_PERSONAL`                                       | Optional   | GitHub GraphQL 读取 Token              |
| `SPOTIFY_CLIENT_ID` / `SPOTIFY_CLIENT_SECRET` / `SPOTIFY_REFRESH_TOKEN` | Optional   | Spotify now playing 与设备数据         |
| `WAKATIME_ACCESS_TOKEN`                                                 | Optional   | WakaTime OAuth token                   |
| `MINIMAX_API_KEY` / `MINIMAX_BASE_URL` / `MINIMAX_MODEL`                | Optional   | 配置 AI 助手的密钥、服务地址与模型     |
| `MINIMAX_SYSTEM_PROMPT`                                                 | Optional   | Command Palette AI 的系统提示词        |

### WakaTime 认证迁移

WakaTime 统计读取改用 OAuth access token，两个统计端点均需 `read_stats` 权限。为限制权限，创建私有 [OAuth App](https://wakatime.com/apps)，通过 authorization-code flow 明确指定 `scope=read_stats`，无需公开上架。`/oauth` 的 personal token 页面目前无法选择 scope，不适合仅授权 `read_stats` 的需求。详见[官方认证文档](https://wakatime.com/developers#authentication)。

- 将原始 token 设为服务端的 `WAKATIME_ACCESS_TOKEN`，不要加上 `Bearer ` 前缀，也不要使用 `NEXT_PUBLIC_`。本地设置在 `.env.local`，部署环境则使用托管平台的秘密环境变量。
- 先准备好新环境变量，再部署迁移后的程序；本地修改后须重新启动。程序不再读取 `WAKATIME_API_KEY`，也不会回退使用旧 API key。
- 另行安全保存 OAuth App secret 与 refresh token，按照 token 响应的有效期更新 access token；网站目前只读取 access token，不会自动刷新，也无需部署 App secret 或 refresh token。
- 通过 `/api/read-stats` 确认周统计与 `all_time_since_today` 均有真实数据；仅 HTTP 200 或 `configured: true` 不代表认证成功，401／403 仍会安全返回 unavailable 空状态。
- 旧 API key 仍可供编辑器插件上传活动，不要为这次迁移撤销插件使用的 key。

## 内容工作流

### Frontmatter

每篇飞书文档都可以在顶部写 YAML frontmatter：

```yaml
---
slug: feishu-sync-architecture
title: 飞书同步架构说明
date: 2026-04-17
tags: [Feishu, Next.js]
summary: 这篇文章展示了如何把飞书知识库同步为 Markdown，并由 Next.js 正常渲染。
hide: false
featured: true
draft: false
---
```

### 支持字段

- `slug`
- `title`
- `date`
- `tags`
- `summary`
- `hide`
- `featured`
- `draft`

缺少标题或日期时采用源文档的元数据。没有 `summary` 时提取正文摘要。封面使用飞书文档的封面，缺少时使用站内默认图。

### 同步后会产出什么

- 用于列表页与详情页的标准化文章元数据
- 已经重写的文章内链
- 下载后的封面图与文内资源
- 可直接交给 `react-markdown` 渲染的 Markdown 内容

## 性能审计入口

如果你想跑一版新的外部性能测试，推荐使用这些公开 URL：

- 主域名: [https://blog.blackishgreen.dpdns.org](https://blog.blackishgreen.dpdns.org)
- 稳定部署域名: [https://blackishgreen.vercel.app](https://blackishgreen.vercel.app)

一键测速入口：

- 主域名
  - [PageSpeed Insights](https://pagespeed.web.dev/analysis?url=https%3A%2F%2Fblog.blackishgreen.dpdns.org%2F&form_factor=desktop)
  - [GTmetrix](https://gtmetrix.com/?url=https%3A%2F%2Fblog.blackishgreen.dpdns.org%2F)
- 稳定部署域名
  - [PageSpeed Insights](https://pagespeed.web.dev/analysis?url=https%3A%2F%2Fblackishgreen.vercel.app%2F&form_factor=desktop)
  - [GTmetrix](https://gtmetrix.com/?url=https%3A%2F%2Fblackishgreen.vercel.app%2F)

> [!NOTE]
> 外部性能报告会随着时间、节点位置、DNS 状态与防护策略变化，因此这份 README 以稳定的审计入口和目标 URL 为主，而不是固定一张很快过时的分数截图。如果你的网络环境对自定义域名解析不稳定，建议优先使用 Vercel 部署域名重新测试。

## 验证

在提交前，建议至少跑完这些检查：

```bash
corepack pnpm lint
corepack pnpm typecheck
corepack pnpm check:go
corepack pnpm check:business
corepack pnpm test:smoke
```

常用脚本：

- `corepack pnpm dev`
- `corepack pnpm feishu:sync`
- `corepack pnpm lint`
- `corepack pnpm lint:fix`
- `corepack pnpm typecheck`
- `corepack pnpm check:go`
- `corepack pnpm test`
- `corepack pnpm build`

完整 CI 使用固定的 Quality、Build、Security 与 PR Gate。Quality 会运行 Rstest，允许没有测试文件。Build 执行 `corepack pnpm test:smoke`，在临时副本完成 production build／postbuild，并用本地 fixture 验证阅读、全文搜索、旧网址、草稿与 18 条 API 的 HTTP 行为。`corepack pnpm check:workflows` 需要 PATH 中的 actionlint 1.7.12；CI 会核对官方 archive 的 SHA-256。

依赖变更 PR 使用 `corepack pnpm audit:production` 阻挡 production high／critical，其余每周扫描；漏洞和扫描服务失败分别以 exit 1／2 报告。PR Gate 只有在三个必要工作全部成功时才通过。

Go 模块变更及每周扫描会执行 `corepack pnpm audit:go`，使用 govulncheck 检查程序实际调用的软件包。

## 部署

### Vercel

原生 Go 路由在 Vercel 上以容器运行。`vercel.json` 启用 [Fluid Compute](https://vercel.com/docs/project-configuration/vercel-json#fluid)，内存沿用项目设置。聊天与同步的执行时限由各自 `route.go` 的 `MaxDuration` 决定。

`vercel.json` 将 `feishu-sync` 主题绑定到 Go 消费者。托管环境使用部署的 OIDC 凭证。本地测试队列时仅使用本地代理提供的 `VERCEL_QUEUE_BASE_URL` 和 `VERCEL_QUEUE_TOKEN`。

飞书文档事件会先发送到 webhook，再由 Vercel Queue 延迟触发同步：

- Webhook：`/api/webhooks/feishu`
- Queue consumer：`/api/queues/feishu-sync`（仅接受 Vercel Queue 内部调用）
- 防抖：最后一次修改后 2 分钟同步；持续修改最多等待 10 分钟
- Firebase Realtime Database 保存事件去重、防抖状态与全局同步租约

仓库里的 `.github/workflows/feishu-sync.yml` 可手动触发（`workflow_dispatch`），也会以每 6 小时一次（`17 */6 * * *`）调用同步端点，作为漏事件时的安全网，并补订阅新文档：

- 端点：由仓库的 GitHub Actions 变量 `SYNC_URL` 指定完整 HTTPS 网址（例如 `https://<站点>/api/cron/feishu-sync`）
- 凭证：仓库的 GitHub Actions Secret `CRON_SECRET`，作为 Bearer 凭证发送
- 工作流保留最小权限 `{}`、10 分钟超时与既有重试设置

`SYNC_URL` 不设 fallback，也不会回退到任何固定网域。工作流以 runner 内置标准 URL 解析器验证 `SYNC_URL` 为单一有效 HTTPS 目标（允许主机大小写与明示预设端口 443）；`CRON_SECRET` 不得为空、全空白或含空白／控制字符。未设置或验证失败时，工作流在发送前以非零码结束，不发出请求。只有 2xx 响应视为成功，转址不跟随并以失败结束；响应正文与凭证都不写入日志。

Fork 或从旧版本升级时，先确认「将执行的分支／commit」中的 `.github/workflows/feishu-sync.yml` 已改用 `${{ vars.SYNC_URL }}` 且没有写死站点，再设置 `CRON_SECRET` Secret、`SYNC_URL` 变量与手动执行；确认前不要让排程执行，以免旧版仍调用原站。

正式站切换前，站主应按顺序核对：

1. 更新到已使用 `vars.SYNC_URL` 的版本，核对将执行的分支／commit 与 `.github/workflows/feishu-sync.yml`。
2. 核对 Actions Secret `CRON_SECRET`（原站已有可沿用）非空、无空白且与服务端相同；Fork 则新建此 Secret。
3. 新增／更新 Actions 变量 `SYNC_URL` 为正式同步端点（小写 `https://`、有效 host 与端点路径）。
4. 以 `workflow_dispatch` 手动执行一次，确认成功且日志没有凭证、响应正文或非预期目的地。
5. 确认保留 `17 */6 * * *` 排程与最小权限后，才切换／启用正式站排程。尚未设置时工作流会安全失败，不会调用原站。

推荐的生产环境配置：

- 飞书应用凭证、`FEISHU_VERIFICATION_TOKEN`、`FEISHU_ENCRYPT_KEY`
- Firebase Admin 凭证
- `BLOB_READ_WRITE_TOKEN`
- `CRON_SECRET`
- GitHub Actions 变量 `SYNC_URL` 与对应的 `CRON_SECRET` Secret（供 `.github/workflows/feishu-sync.yml` 使用）
- 对外可访问的站点 URL 变量

## 鸣谢

- [Feishu Open Platform](https://open.feishu.cn/)
- [`feishu-docx`](https://www.npmjs.com/package/feishu-docx) ([表情符号对照表授权](internal/docx/NOTICE))
- [Next.js](https://nextjs.org/)
- [Vercel](https://vercel.com/)

## 许可证

本项目基于 [GPL-3.0](./LICENSE) 开源。
