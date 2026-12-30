# 公開文章閱讀與 URL 狀態

[BlogPage](../../app/%5Blocale%5D/blog/page.tsx) 掛載列表。公開集合、搜尋排名、草稿與舊網址由[文章查詢流程](../../server/blog/BUSINESS.md)決定。

## 列表、精選與網址

- [BlogList](blog-list.tsx) 每次請求 6 篇。輸入變動等 500 毫秒才查詢，搜尋與清除都回第 1 頁。[updateQuery](blog-list.tsx) 透過 `window.history.pushState` 更新網址。[FilteredList](blog-list.tsx) 從 `useSearchParams` 讀取 `page` 和第一個 `tag`，頁碼無效時回第 1 頁。[ArticleList](blog-list.tsx) 的搜尋文字只取元件狀態，重新整理或前進後退不從網址的 `search` 回填。
- [BlogFeaturedSection](featured/featured-section.tsx) 取前 4 篇精選，[BlogCarousel](../home/blog-carousel.tsx) 取前 4 篇最新文章。列表、精選、首頁輪播和[命令面板](../command-palette/BUSINESS.md) 共用 [fetchArticles](blog-api.ts)，由 [fetchValidated](../../common/lib/fetcher.ts) 配合 [articleListResponseSchema](../../common/contracts/blog.ts) 驗證，使用 `data.posts`。
- [list](../../../internal/blog/search.go) 將 `page`、`per_page`、`featured_limit` 去除首尾空白後交給 `strconv.Atoi`。非正整數或解析失敗依序採 1、9、4。頁碼不超過最後一頁，空結果保留第 1 頁。
- [Store.filter、list](../../../internal/blog/search.go) 允許組合搜尋、標籤和精選。重複的 `search` 或 `tag` 以逗號串接，標籤轉小寫後比對完整 Slug。只有單一 `featured=true` 會限制 `posts`。`featured_posts` 另從全部公開文章挑選，不受當前搜尋、標籤或分頁影響。

## 文章閱讀目錄與 Giscus

[BlogDetail](blog-detail.tsx) 組裝正文、目錄、標籤與留言。標題由 [rehypeArticleHeadings](../../common/components/markdown/rehype-article-headings.ts) 產生，[useArticleToc](toc/use-article-toc.ts) 追蹤章節，[ArticleTableOfContents](toc/article-table-of-contents.tsx) 與 [RailToc](toc/rail-toc.tsx) 決定顯示方式，[GiscusComment](../../common/components/giscus-comment.tsx) 依 [SITE_GISCUS_CATEGORY](../../common/config/site.ts) 綁定討論。另見 [DEV 舊評論](comments/BUSINESS.md)。

- Blog 的最終 HAST 在 raw HTML 與 sanitize 之後，為正文 H1–H3 產生 SSR anchor 與完整純文字目錄 label；ID 保留中文，重複名稱防碰撞，inline code 延遲載入不會遺漏文字。其他 Markdown 消費端預設不啟用此處理。
- 目錄只讀這些 metadata；視窗達 98rem 時，在正文容器外左側顯示 12rem 寬的 sticky 目錄，與正文間隔 2rem，不占用正文寬度。較窄視窗在文首使用預設收合的 details，沒有標題則隱藏。原生 anchor 保留 hash，scroll margin 避開頂欄，Observer 標示章節並在內容變更／卸載清理，reduced motion 沿用原生偏好。
- 文章底部使用本專案 Announcements 的 Giscus，固定識別為 blog:<Article.id>，specific／strict 配對。改名、Slug 與 locale 變更共用討論；reactions 開啟、輸入框置頂、延遲載入，locale／resolvedTheme 跟隨網站。
- 文末直接顯示標籤連結與 Giscus，不重複顯示「標籤」「留言」標題或兩者間的裝飾分隔線；區域名稱保留給輔助技術。
- 共用 Giscus 元件未傳固定識別時保留 pathname，因此 Learn 仍由既有 is_comment 控制。Giscus app 的 GitHub 安裝授權由維護者完成；缺少外部服務不阻止正文閱讀。
- 留言與 DEV 舊評論／Firebase 留言板各自獨立。Giscus 的實際載入需在瀏覽器確認。
- 採用 Rare UI Rail TOC 的軌道、節點與紙飛機動效，以同一份 metadata／reading line／activeId 驅動並保留原生 anchor、正文外定位及手機收合。不顯示目錄標題；手機入口只顯示圖示，名稱只供輔助技術讀取。來源署名及獨立條款見 [Rare UI 授權](toc/RARE_UI_LICENSE.md)與 README 鳴謝。

2026-10-24 閱讀頁保留同內容 Markdown 的 DOM 身分，避免目錄重繪持有已斷開節點；整篇文章不套 AOS 進場 transform，讓初始 fragment 與 sticky 位置穩定。快速跳躍捲動以被動 scroll／rAF 補足 Observer 跨越取樣。章節偏移在 lg 以下使用 12rem、桌面使用 7rem，避開手機多行語系控制的固定頂欄，包含已捲動後的連續 hash 跳轉。
