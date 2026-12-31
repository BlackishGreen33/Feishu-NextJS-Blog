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
  繁體中文 · <a href="./README.zh-CN.md">简体中文</a> · <a href="./README.en.md">English</a>
</p>

<p align="center">
  一個以飛書知識庫為內容來源的 Next.js 多語內容站範例，採用「同步後渲染」而不是前台直接嵌入飛書頁面。
</p>

<p align="center">
  <a href="https://blog.blackishgreen.dpdns.org">Live Site</a>
  ·
  <a href="https://blackishgreen.vercel.app">Vercel Deployment</a>
  ·
  <a href="#亮點">亮點</a>
  ·
  <a href="#架構">架構</a>
  ·
  <a href="#快速開始">快速開始</a>
  ·
  <a href="#部署">部署</a>
</p>

<p align="center">
  <img src="./.github/assets/readme/homepage-dark.png" alt="Homepage screenshot" width="1200" />
</p>

> [!IMPORTANT]
> 這個專案的核心設計是 `Feishu Wiki / Docx -> Markdown + Article JSON + Assets -> Next.js Rendering`。內容會先同步並標準化，再交給站點渲染，而不是把飛書頁面直接嵌進前端。

## 為什麼做這個專案

大多數以文檔平台作為內容來源的站點，最終都會遇到幾個問題：

- 前台直接嵌入第三方文檔，SEO、樣式控制與載入體驗都受限
- 內容結構散落在不同頁面，首頁、列表頁與詳情頁很難共用同一套資料模型
- 圖片、附件、frontmatter、內鏈與多語路由往往沒有被妥善標準化

這個專案的目標，是提供一個更工程化的實作方式：保留飛書作為寫作入口，同時讓 Next.js 站點保有自己的內容模型、資產管線與部署策略。

## 亮點

- 以飛書知識庫空間作為內容來源，透過官方 API 同步 Wiki / Docx 內容
- 由 Go 將飛書區塊轉為 Markdown，下載圖片與附件並重寫內鏈
- 以標準化 `Article` 模型供首頁、部落格列表與文章詳情頁共用
- 支援 `zh-TW`、`zh-CN`、`en` 三語路由與對應的 canonical / alternate SEO 配置
- 內建文章搜索、命令面板搜索與 `Cmd/Ctrl + K` 快捷入口
- 站點包含首頁、Dashboard、Projects、Blog、Learn、About、Contact、Guestbook、Playground
- Guestbook / Chat Widget 可選配 Firebase Realtime Database
- 支援本地文件存儲與 Vercel Blob 兩種資產後端
- 飛書事件經 Vercel Queues 觸發同步，GitHub Actions 每 6 小時補跑一次

## 架構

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

## 技術棧

| 層級                 | 技術                                       |
| -------------------- | ------------------------------------------ |
| Framework            | Next.js 16, React 19, TypeScript           |
| Styling              | Tailwind CSS 4, Framer Motion, next-themes |
| Backend              | Go 1.27.5, Next.js Go routes               |
| Content              | Feishu Open API, Markdown, YAML            |
| Data Fetching        | SWR, Axios                                 |
| Storage              | Local filesystem, Vercel Blob              |
| Interactive Features | Firebase, command palette, JS playground   |
| Quality Gates        | Oxlint, Prettier, TypeScript, Rstest       |

頁面使用 App Router，繁中網址不加前綴，簡中與英文分別使用 `/zh-CN`、`/en`。18 條 API 使用 Next.js 的[實驗性 Go 路由](https://nextjs.org/blog/native-languages-in-nextjs)。`predev`、`prebuild` 和 `check:go` 透過 `scripts/prepare-go.ts` 準備多語頁面資訊、課程目錄、文章契約與 Go 模組。

[網站功能與發布規則](BUSINESS.md)

## 專案結構

```text
.
├── internal/                  # Go 業務邏輯與外部服務
├── .cache/feishu-blog/        # 本機同步的索引與文章
├── public/local-feishu-assets/# 本機下載的資產
├── data/feishu-blog/          # 隨倉庫提供的文章資料
├── public/feishu-assets/      # 隨倉庫提供的資產
├── scripts/                   # 同步與倉庫工具腳本
│   ├── feishu-sync.ts         # 載入環境變數並啟動 Go 命令
│   └── feishu-sync.go         # 呼叫共用的飛書發布流程
├── src/
│   ├── app/[locale]/          # 共用版面與多語頁面
│   ├── app/api/               # Go 路由，使用 experimental.goRoutes
│   ├── common/                # 共用元件、hooks、工具、資料契約與樣式
│   ├── features/              # 依功能整理畫面、請求與狀態
│   ├── i18n/                  # 語系、文案與翻譯型別
│   ├── layouts/               # 網站版面與導覽
│   ├── proxy.ts               # 語系判定與網址改寫
│   └── server/                # 預先渲染與 SSR 使用的資料讀取
├── README.md
├── README.zh-CN.md
└── README.en.md
```

## 快速開始

### 1. 安裝依賴

使用 Node.js 24（`.nvmrc`）、pnpm 12.31.0（`package.json`）與 Go 1.27.5（`go.mod`）。Corepack 會選用專案指定的 pnpm。

```bash
corepack pnpm install --frozen-lockfile
corepack pnpm check:go
```

### 2. 建立本地環境變數

```bash
cp .env.example .env.local
```

只有同步飛書時需要填寫 `FEISHU_*`。本機預覽可以沿用倉庫內的文章。

```bash
NEXT_PUBLIC_SITE_URL=http://localhost:3000
SITE_URL=http://localhost:3000
IMAGE_REMOTE_HOSTS=

FEISHU_APP_ID=
FEISHU_APP_SECRET=
FEISHU_SPACE_ID=
```

### 3. 從飛書同步內容

```bash
corepack pnpm feishu:sync
```

手動同步缺少憑證會報錯。只想預覽範例時可跳過這一步，`predev` 會用 `--optional` 安全略過同步。

### 4. 啟動開發伺服器

```bash
corepack pnpm dev
```

當飛書憑證已配置完成時，`predev` 會在啟動前先嘗試同步一次內容。

## 環境變數

| 變數                                                                    | 必填       | 用途                                  |
| ----------------------------------------------------------------------- | ---------- | ------------------------------------- |
| `NEXT_PUBLIC_SITE_URL`                                                  | Yes        | SEO、sitemap 與公開鏈接使用的站點 URL |
| `SITE_URL`                                                              | Yes        | 伺服器端 canonical URL 的兜底值       |
| `FEISHU_APP_ID`                                                         | 飛書同步時 | 飛書應用憑證                          |
| `FEISHU_APP_SECRET`                                                     | 飛書同步時 | 飛書應用憑證                          |
| `FEISHU_SPACE_ID`                                                       | 飛書同步時 | 目標飛書知識庫 space                  |
| `BLOB_READ_WRITE_TOKEN`                                                 | Optional   | 在生產環境啟用 Vercel Blob            |
| `CRON_SECRET`                                                           | Optional   | 保護定時同步端點                      |
| `NEXT_PUBLIC_FIREBASE_*`                                                | Optional   | 啟用 guestbook 與 chat widget 功能    |
| `FIREBASE_ADMIN_*`                                                      | Optional   | 啟用 guestbook API 層與服務端驗證     |
| `GUESTBOOK_ADMIN_UIDS`                                                  | Optional   | 允許在留言板頁面執行隱藏/刪除的 UID   |
| `IMAGE_REMOTE_HOSTS`                                                    | Optional   | 額外允許的遠端圖片 host 清單          |
| `CONTACT_FORM_API_KEY`                                                  | Optional   | 聯絡表單送信金鑰                      |
| `DEVTO_KEY`                                                             | Optional   | dev.to 讀取 API 金鑰                  |
| `GITHUB_READ_USER_TOKEN_PERSONAL`                                       | Optional   | GitHub GraphQL 讀取 Token             |
| `SPOTIFY_CLIENT_ID` / `SPOTIFY_CLIENT_SECRET` / `SPOTIFY_REFRESH_TOKEN` | Optional   | Spotify now playing 與裝置資料        |
| `WAKATIME_ACCESS_TOKEN`                                                 | Optional   | WakaTime OAuth token                  |
| `MINIMAX_API_KEY` / `MINIMAX_BASE_URL` / `MINIMAX_MODEL`                | Optional   | 配置 AI 助手的金鑰、服務網址與模型    |
| `MINIMAX_SYSTEM_PROMPT`                                                 | Optional   | Command Palette AI 的系統提示詞       |

### WakaTime 認證遷移

WakaTime 統計讀取改用 OAuth access token，兩個統計端點皆需 `read_stats` 權限。為限制權限，建立私人 [OAuth App](https://wakatime.com/apps)，透過 authorization-code flow 明確指定 `scope=read_stats`，不需公開上架。`/oauth` 的 personal token 頁面目前無法選擇 scope，不適合僅授權 `read_stats` 的需求。詳見[官方認證文件](https://wakatime.com/developers#authentication)。

- 將原始 token 設為伺服器端的 `WAKATIME_ACCESS_TOKEN`，不要加上 `Bearer ` 前綴，也不要使用 `NEXT_PUBLIC_`。本地設定在 `.env.local`，部署環境則使用託管平台的秘密環境變數。
- 先準備好新環境變數，再部署遷移後的程式；本地修改後須重新啟動。程式不再讀取 `WAKATIME_API_KEY`，也不會回退使用舊 API key。
- 另行安全保存 OAuth App secret 與 refresh token，依 token 回應的有效期限更新 access token；網站目前只讀取 access token，不會自動刷新，也不需部署 App secret 或 refresh token。
- 透過 `/api/read-stats` 確認週統計與 `all_time_since_today` 皆有真實資料；僅 HTTP 200 或 `configured: true` 不代表認證成功，401／403 仍會安全回傳 unavailable 空狀態。
- 舊 API key 仍可供編輯器外掛上傳活動，不要為這次遷移撤銷外掛使用的 key。

## 內容工作流

### Frontmatter

每篇飛書文件都可以在頂部寫 YAML frontmatter：

```yaml
---
slug: feishu-sync-architecture
title: 飛書同步架構說明
date: 2026-04-17
tags: [Feishu, Next.js]
summary: 這篇文章展示了如何把飛書知識庫同步為 Markdown，並由 Next.js 正常渲染。
hide: false
featured: true
draft: false
---
```

### 支援欄位

- `slug`
- `title`
- `date`
- `tags`
- `summary`
- `hide`
- `featured`
- `draft`

缺少標題或日期時採用來源文件的中繼資料。沒有 `summary` 時擷取正文摘要。封面使用飛書文件的封面，缺少時使用站內預設圖。

### 同步後會產出什麼

- 用於列表頁與詳情頁的標準化文章中繼資料
- 已重寫的文章內鏈
- 下載後的封面圖與文內資產
- 可直接交給 `react-markdown` 渲染的 Markdown 內容

## 性能審核入口

如果你想跑一版新的外部性能測試，建議使用以下公開 URL：

- 主域名：[https://blog.blackishgreen.dpdns.org](https://blog.blackishgreen.dpdns.org)
- 穩定部署域名：[https://blackishgreen.vercel.app](https://blackishgreen.vercel.app)

一鍵測評入口：

- 主域名
  - [PageSpeed Insights](https://pagespeed.web.dev/analysis?url=https%3A%2F%2Fblog.blackishgreen.dpdns.org%2F&form_factor=desktop)
  - [GTmetrix](https://gtmetrix.com/?url=https%3A%2F%2Fblog.blackishgreen.dpdns.org%2F)
- 穩定部署域名
  - [PageSpeed Insights](https://pagespeed.web.dev/analysis?url=https%3A%2F%2Fblackishgreen.vercel.app%2F&form_factor=desktop)
  - [GTmetrix](https://gtmetrix.com/?url=https%3A%2F%2Fblackishgreen.vercel.app%2F)

> [!NOTE]
> 外部性能報告會隨時間、節點位置、DNS 狀態與防護策略改變，因此這份 README 以穩定的審核入口與目標 URL 為主，而不是固定一張很快過時的分數圖。如果你的網路環境對自訂域名解析不穩，建議優先使用 Vercel 部署域名重新測試。

## 驗證

提交前建議至少跑完以下檢查：

```bash
corepack pnpm lint
corepack pnpm typecheck
corepack pnpm check:go
corepack pnpm check:business
corepack pnpm test:smoke
```

常用腳本：

- `corepack pnpm dev`
- `corepack pnpm feishu:sync`
- `corepack pnpm lint`
- `corepack pnpm lint:fix`
- `corepack pnpm typecheck`
- `corepack pnpm check:go`
- `corepack pnpm test`
- `corepack pnpm build`

完整 CI 使用固定的 Quality、Build、Security 與 PR Gate。Quality 會執行 Rstest，沒有測試檔時允許通過。Build 會執行 `corepack pnpm test:smoke`，在暫存副本完成 production build／postbuild，並以本地 fixture 驗證閱讀、全文搜尋、舊網址、草稿與 18 條 API 的 HTTP 行為。`corepack pnpm check:workflows` 需要 PATH 中的 actionlint 1.7.12；CI 會核對官方 archive 的 SHA-256。

相依異動 PR 使用 `corepack pnpm audit:production` 阻擋 production high／critical，其餘每週掃描；漏洞與掃描服務失敗分別以 exit 1／2 回報。PR Gate 只有在三個必要工作都成功時才通過。

Go 模組變更及每週掃描會執行 `corepack pnpm audit:go`，使用 govulncheck 檢查程式實際呼叫的套件。

## 部署

### Vercel

原生 Go 路由在 Vercel 上以容器執行。`vercel.json` 啟用 [Fluid Compute](https://vercel.com/docs/project-configuration/vercel-json#fluid)，記憶體沿用專案設定。聊天與同步的執行時限由各自 `route.go` 的 `MaxDuration` 決定。

`vercel.json` 將 `feishu-sync` 主題綁到 Go 消費者。託管環境使用部署的 OIDC 憑證。本機測試佇列時僅使用本機代理提供的 `VERCEL_QUEUE_BASE_URL` 和 `VERCEL_QUEUE_TOKEN`。

飛書文件事件會先送到 webhook，再由 Vercel Queue 延遲觸發同步：

- Webhook：`/api/webhooks/feishu`
- Queue consumer：`/api/queues/feishu-sync`（只接受 Vercel Queue 內部呼叫）
- 防抖：最後一次修改後 2 分鐘同步；持續修改最多等待 10 分鐘
- Firebase Realtime Database 保存事件去重、防抖狀態與全域同步租約

倉庫裡的 `.github/workflows/feishu-sync.yml` 可手動觸發（`workflow_dispatch`），也以每 6 小時一次（`17 */6 * * *`）呼叫同步端點，作為漏事件時的安全網，並補訂閱新文件：

- 端點：由倉庫的 GitHub Actions 變數 `SYNC_URL` 指定完整 HTTPS 網址（例如 `https://<站點>/api/cron/feishu-sync`）
- 憑證：倉庫的 GitHub Actions Secret `CRON_SECRET`，作為 Bearer 憑證送出
- 工作流保留最小權限 `{}`、10 分鐘超時與既有重試設定

`SYNC_URL` 不設 fallback，也不會退回任何固定網域。工作流以 runner 內建標準 URL 解析器驗證 `SYNC_URL` 為單一有效 HTTPS 目標（允許主機大小寫與明示預設埠 443）；`CRON_SECRET` 不得為空、全空白或含空白／控制字元。未設定或驗證失敗時，工作流在發送前以非零碼結束，不發出請求。只有 2xx 回應視為成功，轉址不跟隨並以失敗結束；回應本文與憑證都不寫入日誌。

Fork 或從舊版本升級時，先確認「將執行的分支／commit」中的 `.github/workflows/feishu-sync.yml` 已改用 `${{ vars.SYNC_URL }}` 且沒有寫死站點，再設定 `CRON_SECRET` Secret、`SYNC_URL` 變數與手動執行；確認前不要讓排程執行，以免舊版仍呼叫原站。

正式站切換前，站主依序核對：

1. 更新到已使用 `vars.SYNC_URL` 的版本，核對將執行的分支／commit 與 `.github/workflows/feishu-sync.yml`。
2. 核對 Actions Secret `CRON_SECRET`（原站已有可沿用）非空、無空白且與伺服器端相同；Fork 則新建此 Secret。
3. 新增／更新 Actions 變數 `SYNC_URL` 為正式同步端點（小寫 `https://`、有效 host 與端點路徑）。
4. 以 `workflow_dispatch` 手動執行一次，確認成功且日誌沒有憑證、回應本文或非預期目的地。
5. 確認保留 `17 */6 * * *` 排程與最小權限後，才切換／啟用正式站排程。尚未設定時工作流會安全失敗，不會呼叫原站。

建議的生產環境配置：

- Feishu app credentials、`FEISHU_VERIFICATION_TOKEN`、`FEISHU_ENCRYPT_KEY`
- Firebase Admin credentials
- `BLOB_READ_WRITE_TOKEN`
- `CRON_SECRET`
- GitHub Actions 變數 `SYNC_URL` 與對應的 `CRON_SECRET` Secret（供 `.github/workflows/feishu-sync.yml` 使用）
- public site URL variables

## 鳴謝

- [Rare UI](https://rareui.com/)：文章章節導航採用 Rail TOC；保留[獨立授權與署名](src/features/blog/toc/RARE_UI_LICENSE.md)。
- [Feishu Open Platform](https://open.feishu.cn/)
- [`feishu-docx`](https://www.npmjs.com/package/feishu-docx) ([表情符號對照表授權](internal/docx/NOTICE))
- [Next.js](https://nextjs.org/)
- [Vercel](https://vercel.com/)

## 授權

本專案採用 [GPL-3.0](./LICENSE) 授權。
