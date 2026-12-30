# 業務知識索引

這裡涵蓋飛書內容從編輯到公開閱讀的流程，以及個人網站各項服務和對應頁面的業務規則，也可依[程式目錄](src/BUSINESS.md)查找。

## 業務域索引

| 業務域             | 程式位置                                                        | 範圍                                       | 知識文件連結                                                                                 |
| ------------------ | --------------------------------------------------------------- | ------------------------------------------ | -------------------------------------------------------------------------------------------- |
| 飛書同步觸發       | `internal/trigger`                                              | 事件驗證、合併編輯、佇列重試與排程租約     | [事件與排程](internal/trigger/BUSINESS.md)                                                   |
| 文章發布           | `internal/feishu`、`internal/docx`、`internal/publish`          | 來源遍歷、轉換、改名、舊版保留與媒體清理   | [發布流程](internal/publish/BUSINESS.md)                                                     |
| 文章讀取與搜尋     | `src/server/blog`、`internal/blog`                              | 本機與 Blob、草稿、永久轉址與全文排名      | [身分與查詢](src/server/blog/BUSINESS.md)                                                    |
| 部落格閱讀         | `src/modules/blog`                                              | 列表、精選、網址、目錄與討論串             | [閱讀介面](src/modules/blog/BUSINESS.md) · [舊評論](src/modules/blog/components/BUSINESS.md) |
| 站內搜尋與 AI 助手 | `src/modules/cmdpallete`、`internal/ai`                         | 命令面板、文章上下文、MiniMax 串流與取消   | [互動](src/modules/cmdpallete/BUSINESS.md) · [AI 回覆](internal/ai/BUSINESS.md)              |
| 留言板             | `src/modules/chat`、`internal/guestbook`                        | 登入、公開分頁、限額、作者刪除與管理員操作 | [介面](src/modules/chat/BUSINESS.md) · [留言規則](internal/guestbook/BUSINESS.md)            |
| 作品與瀏覽計數     | `src/modules/projects`、`internal/firebase`                     | 作品公開條件、列表與詳情、獨立計數         | [作品展示](src/modules/projects/BUSINESS.md) · [資料與計數](internal/firebase/BUSINESS.md)   |
| 活動儀表板         | `src/modules/dashboard`、`internal/services`                    | GitHub 貢獻與 WakaTime 統計的來源及空狀態  | [儀表板](src/modules/dashboard/BUSINESS.md)                                                  |
| 聯絡與預約         | `src/modules/contact`、`internal/services`                      | 表單驗證、Web3Forms 送出與預約連結         | [聯絡表單](src/modules/contact/BUSINESS.md)                                                  |
| 學習與程式練習     | `src/modules/learn`、`internal/learn`、`src/modules/playground` | 課程目錄、MDX、章節導航與瀏覽器執行        | [課程](src/modules/learn/BUSINESS.md) · [Playground](src/modules/playground/BUSINESS.md)     |
| 個人介紹與語系     | `src/i18n`、`src/modules/home`、`src/modules/about`             | 首頁簡介、經歷、標誌、切換語言與標準網址   | [語系與首頁](src/i18n/BUSINESS.md) · [關於](src/modules/about/BUSINESS.md)                   |
| 共用互動與播放狀態 | `src/common/components/elements`、`internal/services`           | 主題、圖片、程式碼背景與 Spotify 播放欄    | [共用元件](src/common/components/elements/BUSINESS.md)                                       |

## 按問題定位

| 問題或任務                           | 先看哪個檔案或入口                                                                                                                                                            |
| ------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 飛書改了，網站仍是舊文               | [recordChange](internal/trigger/state.go) 檢查事件進度，再查 [processWakeup、runSync](internal/trigger/sync.go) 與 [publication.prepare](internal/publish/sync.go) 的重用條件 |
| 倉庫範例、同步快取和正式站為何不同   | 比較 Go [StorageName、Store.read](internal/blog/storage.go) 和頁面 [readArtifact](src/server/blog/storage.ts)                                                                 |
| 文章改名後轉址或詳情出錯             | 從 [getStaticProps](src/pages/blog/%5Bslug%5D.tsx) 進入 [getArticleRedirectBySlug、getArticleBySlug](src/server/blog/repository.ts)                                           |
| 列表找得到文章，搜尋或 AI 卻沒有引用 | 查 [Store.filter、score、Context](internal/blog/search.go) 和 [siteContext](internal/ai/context.go)                                                                           |
| 留言看不到、不能送出或無法刪除       | 查 [page.load](internal/guestbook/list.go)、[authenticate](internal/guestbook/auth.go) 和 [reserve、update](internal/guestbook/mutations.go)                                  |
| 作品頁空白或活動資料缺失             | 作品先查 [getProjectsFromFirebase](src/server/firebase-db.ts)，儀表板先看 [getStaticProps](src/pages/dashboard.tsx) 和 [ReadStats](internal/services/wakatime.go)             |
| 修改首頁簡介或所在地                 | 從 [Introduction](src/modules/home/components/Introduction.tsx) 追到 [getSiteConfig](src/common/config/site.ts) 和 [MESSAGES](src/i18n/messages/index.ts)                     |
| 追查單段公開 API 的方法與處理函式    | [GET、POST、OPTIONS](src/app/api/%5Bservice%5D/route.go) 交給 [Public、endpoints](internal/api/public.go) 分派                                                                |

## 範圍與缺口

- 依 [Go 路由](src/app/api)、[checkGoApis](scripts/smoke-api.ts) 及對應頁面追查。[goRoutes](next.config.js) 啟用的 8 個 Go 入口涵蓋 19 條 API，頁面的預先渲染與瀏覽器互動另由 TypeScript 負責。
- [LEARN_CONTENTS](src/common/constant/learn.ts) 目前為空，未收錄實際課程。站內頁面未找到直接呼叫 `/api/projects` 或 `/api/views` 的程式。外部使用情況及正式環境的 `contentmeta` 讀寫權限待確認。
- 倉庫無法確認正式環境的飛書訂閱與佇列投遞結果、Firebase 資料與存取規則、第三方帳號授權及實際郵件送達情況。此處只記錄程式對這些結果的處理。
