# AGENT.md

對任何代理、Codex、Copilot 類工具而言，本檔就是這個 repo 的協作約束與工作入口。

## 專案定位

- 這是一個以 **Feishu/飛書知識庫同步內容** 為主線的 Next.js 個人網站與部落格專案。
- 內容流程是：**飛書文檔 -> Markdown / JSON 索引 / 資產 -> Next.js 頁面渲染**。
- 網頁使用 **Next.js App Router**。`src/app/api` 僅放 Next.js 原生 Go 路由（`experimental.goRoutes`），使用 Turbopack 建置。

## 技術棧與運行前提

- Node.js：本機與 CI 使用 **Node 24 LTS**，版本來源為 `.nvmrc`
- 套件管理：`pnpm@12.31.0`（`package.json`）
- Go：`go.mod` 指定 1.27.5。`predev`、`prebuild`、`prefeishu:sync` 和 `check:go` 會執行 `scripts/prepare-go.ts`，產生內嵌資料並下載模組
- 透過 `corepack pnpm` 執行命令，避免 PATH 中其他 pnpm 版本忽略本專案的 overrides
- 前端：Next.js 16、React 19、TypeScript、Tailwind CSS
- 資料/服務：SWR、Firebase、Vercel Blob、Feishu Open API
- 測試：Rstest（允許空測試集），建置後以 HTTP 驗收主要流程
- 路徑別名：
  - `@/*` -> `src/*`

## 目錄約定

- `src/app/[locale]`
  - `layout.tsx` 設定文件語言與共用版面，`page.tsx` 負責資料讀取、預先渲染、SSR 與 metadata。
- `src/proxy.ts`
  - 處理語系前綴與偏好。繁中公開網址不加前綴，簡中用 `/zh-CN`，英文用 `/en`。
- `src/app/api`
  - `route.go` 宣告 HTTP 方法。單段公開 API 的入口在 `[service]/route.go`，由 `internal/api/public.go` 的 `endpoints` 決定允許的方法與處理函式。聊天、留言板、webhook、佇列及排程有獨立入口。
  - Vercel 會為每個 Go 入口建立函式。新增入口前核對方案上限。Go 模組掃描略過帶方括號的路由目錄，由 `test:smoke` 透過 Next.js 編譯並驗收這些路由。
- `internal`
  - `feishu` 讀來源，`docx` 轉換內容，`publish` 發布文章與資產，`blog` 讀寫索引並執行搜尋，`trigger` 處理 webhook、排程與佇列
  - `firebase` 負責資料庫存取與作品查詢，`guestbook` 負責留言，`ai` 建立站內上下文並串接 MiniMax，`learn` 查課程，`services` 處理其他外部整合
- `src/features/<name>`
  - 按功能放置畫面、瀏覽器請求、驗證與狀態。只有同一功能內的子流程才另開子目錄，例如 `blog/toc` 和 `guestbook/widget`。
  - 每個功能用 `index.ts` 具名匯出公開介面。頁面、版面和其他功能只從 `@/features/<name>` 匯入，同一功能內用相對路徑直接引用檔案，避免繞回自己的公開入口。功能不可反向引用頁面、版面或伺服器程式。
- `src/common`
  - `components/`、`hooks/`、`lib/`、`config/`、`constants/` 與 `styles/` 放跨功能共用的程式，`contracts/` 放前端、伺服器或建置腳本共用的資料契約。共用程式不可依賴功能或頁面。
- `src/layouts`、`src/i18n`
  - 版面組裝導覽及跨頁功能。語系、文案與翻譯型別由 `i18n` 管理。
- `src/server`
  - 供 App Router 預先渲染、SSR 及建置腳本讀取文章、作品、GitHub 與課程資料。`blog/` 判定文章身分與舊網址，避免建置時依賴執行中的 API。
- `scripts/feishu-sync.ts`
  - 載入 Next.js 環境變數並啟動 `scripts/feishu-sync.go`
- `data/feishu-blog`、`public/feishu-assets`
  - 隨倉庫提供的文章與資產。本機同步寫入 `.cache/feishu-blog` 與 `public/local-feishu-assets`
- Firebase 相關資料
  - 作品、留言板與飛書同步狀態使用 Firebase Realtime Database

## 代理工作原則

- 優先做**小而準確**的修改，避免無關重構。
- 站內連結使用 `@/i18n/link`，程式導航使用 `next/navigation` 配合 `getLocalePath`，保留目前語系。
- Go handler 保持精簡，資料讀寫與業務規則放在 `internal` 對應套件。
- Blog 相關修改要維持 `src/common/contracts/blog.ts` 中 `Article` / `ArticleSummary` / `ArticleIndex` 的契約一致。
- 前端只讀已發布的內容。手動 CLI、開發前置流程、排程與佇列都透過 `internal/publish.Sync` 同步飛書。
- `predev` 使用 `--optional`，缺少飛書憑證時跳過同步。手動同步未帶此旗標時應回報缺少的設定。
- 本地沒有飛書憑證時，專案應能繼續使用 repo 內的示例 / 已同步資料運作；不要破壞這個 fallback。
- `data/feishu-blog/**` 與 `public/feishu-assets/**` 屬於同步輸出。除非任務明確要求更新 fixture 或同步結果，否則不要手動改這些檔案。
- 需要持久化的網站資料優先沿用 Firebase Realtime Database 既有配置，不要再引入 Prisma 或新的 SQL schema。
- 變更環境變量相關行為時，先同步檢查 `.env.example`，避免新增隱含配置。

## 程式風格

- TypeScript 使用 strict 模式；全域啟用 unused、explicit-any、Promise 與 no-unsafe-\* 規則。不可信資料先用 unknown 與領域 schema 驗證。
- 正式來源 max-lines 為 400、測試 1000 有效行（略過空白／註解）；產生檔與型別宣告除外，不另設不透明的行數檢查器。
- 保留 React purity／set-state-in-effect／static-components；必要外部初始化例外只限單行，附理由並驗證行為。不要用 microtask 隱藏 state 同步。
- no-unused-vars 的 ignoreRestSiblings 僅支援刻意移除欄位再傳 rest 的慣例；一般未使用變數仍為錯誤。
- 伺服器與 CLI 使用 Oxlint no-console 的內建 allow；瀏覽器 console 擷取僅限 Playground 產品區塊，其他 debug log 仍禁止。
- Oxlint 透過 JavaScript 外掛 `simple-import-sort` 檢查 import 與 export 排序。
- `src` 內手寫的 JS／TS 檔名使用 kebab-case，元件名稱保留 PascalCase，Next.js 特殊路由檔名依框架約定。跨目錄共用程式優先用 `@/`。
- `scripts/oxlint-boundaries.mjs` 檢查靜態匯入、型別、重導出及固定路徑的動態匯入和 `require()`。`apis/`、`api.ts` 和 `*-api.ts` 不依賴 React。
- 新增必須在匯入時執行的初始化時，檢查 `package.json` 的 `sideEffects`，避免裁剪必要的樣式或註冊程式。
- 沿用現有 JSON 回應風格；本 repo 常見格式為：
  - 成功：`{ status: true, data: ... }`
  - 失敗：`{ status: false, error: ... }`
- Tailwind class 與格式交給 Prettier；不要手動做與 repo 風格相反的排版。
- `src/app/[locale]/**` 中的頁面組件保持簡潔，主要畫面邏輯與組件拆分到 `src/features/**`。

## 常用命令

- 安裝依賴：`corepack pnpm install`
- 開發：`corepack pnpm dev`
- 手動同步飛書：`corepack pnpm feishu:sync`
- Oxlint（含 TypeScript 型別規則）：`corepack pnpm lint`
- 型別檢查：`corepack pnpm typecheck`
- Go 驗證：`corepack pnpm check:go`，格式使用 `gofmt`
- 業務知識索引：`corepack pnpm check:business`
- 測試：`corepack pnpm test`
- 建置：`corepack pnpm build`
- 格式化：`corepack pnpm format`

## 驗證準則

做完程式碼修改後，至少依影響範圍執行對應檢查：

- 一般修改：`corepack pnpm lint && corepack pnpm typecheck`
- 邏輯或資料流修改：驗證實際輸入與輸出。Rstest 允許零個測試，不能以空測試集通過作為驗收依據。
- 路由、Next.js 配置、SSR/資料取得、建置流程變更：執行 `corepack pnpm test:smoke`
- 飛書同步相關修改：至少確認
  - 無憑證時 optional sync 仍會安全跳過
  - 本地文章索引 / 文章讀取流程未被破壞

## CI 與提交規則

- GitHub Actions 的 Quality 執行以下檢查
  - `corepack pnpm check:go` 與 `gofmt`
  - `corepack pnpm lint`
  - `corepack pnpm typecheck`
  - `corepack pnpm test`
  - `corepack pnpm format:check`
  - `corepack pnpm check:business`
  - `corepack pnpm check:workflows`（actionlint 1.7.12 須在 PATH，CI 以官方 archive SHA-256 核對後安裝）
- Build job 使用 `corepack pnpm test:smoke`：複製建置輸入與依賴至系統暫存目錄、排除正式憑證，執行完整 production build／postbuild 與閱讀、全文搜尋、語系偏好、文章別名、網站地圖、草稿及 18 條 Go API 的 HTTP 檢查，結束後清理。
- Security 在依賴變更時執行 `corepack pnpm audit:production`，並在 Go 模組變更時執行 `corepack pnpm audit:go`。每週重查兩者。JavaScript 稽核的 exit 1 表示 high／critical，exit 2 表示掃描服務或工具失敗。
- PR Gate 必須確認 Quality、Build、Security 全部成功；必要工作 cancelled／skipped 也失敗。
- 業務規則由根 `BUSINESS.md` 逐層索引；規則變動須更新對應 owner，未影響規則時在 PR 說明理由。結構檢查不替代語義審查。
- Husky `pre-commit` 會執行 `corepack pnpm lint-staged`
- Husky `commit-msg` 會執行 `node scripts/validate-commit-msg.js`
- 提交訊息格式固定為 `<emoji> <type>(<scope>): <desc>`
- 目前允許的 type / emoji 對應：
  - `✨ feat`
  - `🐛 fix`
  - `📝 docs`
  - `🔧 chore`
  - `🚀 ci`
  - `♻️ refactor`
  - `💄 style`
  - `✅ test`
  - `⚡ perf`
  - `⏪ revert`
  - `▲ vercel`

## 變更建議

- 新增頁面時，優先複用 `src/features` 與 `src/common/components` 既有模式。
- 修改 blog 時先區分同步、搜尋與網頁讀取，分別由 `internal/publish/sync.go`、`internal/blog/search.go`、`src/server/blog/repository.ts` 切入。
- 新增 API 時，盡量對齊既有錯誤處理與快取策略，不要讓單一 API 的風格與其他路由差太多。
- 若任務只是文件、文案或設定小改，避免順手清理與任務無關的檔案。
