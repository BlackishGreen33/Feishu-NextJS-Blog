# 文章身分、公開閱讀與搜尋

[發布流程](../../../internal/publish/BUSINESS.md) 寫入的 `index.json` 決定可查詢的文章。`sourceNodeToken` 是身分，Slug 是可變的網址片段。改名後的永久別名（alias）將舊 Slug 指回同一節點。

## 讀取來源與例外

| 環境                                | 讀取順序                                                                                                                                                                                                                                 | 程式依據                                                                                  |
| ----------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| 本機或未設定 Blob 憑證              | 每個檔案先讀 `.cache/feishu-blog`，缺檔才讀 `data/feishu-blog`。隨倉庫附的 [index.json](../../../data/feishu-blog/index.json) 只列一篇 CSS 範例。Pages 依檔案修改時間與大小重用解析結果，Go 由 [Seed](../../../data/embed.go) 內嵌範例。 | [readArtifact、readJsonFile](storage.ts)、[Store.read](../../../internal/blog/storage.go) |
| Vercel 且有 `BLOB_READ_WRITE_TOKEN` | 只讀公開 Blob 的 `feishu-blog/`。Pages 以 `head` 取得網址，資料與缺檔結果快取 60 秒。Go 透過 `Get` 讀取，公開儲存不接受 `cache=0`。                                                                                                      | [readBlobJson](storage.ts)、[StorageName、Store.read](../../../internal/blog/storage.go)  |

- [articleIndexSchema、articleSchema、articleSearchIndexSchema](../../common/contracts/blog.ts) 接受額外欄位、可空的 `cover`，舊索引可缺 `redirects`。[z.toJSONSchema](../../../scripts/prepare-go.ts) 匯出相同契約供 Go [validate、Store.Read](../../../internal/blog/storage.go) 檢查。JSON 語法或欄位錯誤會拋錯，不能當作缺檔處理。
- [getArticleIndex](repository.ts) 與 [Store.published](../../../internal/blog/search.go) 在找不到文章索引時報錯，均排除 `draft`。磁碟或 Blob 單獨留有文章檔，不足以讓文章公開。

## 詳情與永久轉址

1. [generateStaticParams](../../app/%5Blocale%5D/blog/%5Bslug%5D/page.tsx) 取公開 Slug，讀取失敗則先產生空路徑集合。[根版面的 generateStaticParams](../../app/%5Blocale%5D/layout.tsx) 提供三種語系，未預建的文章在請求時產生。
2. [readArticle](../../app/%5Blocale%5D/blog/%5Bslug%5D/page.tsx) 先呼叫 [getArticleRedirectBySlug](repository.ts)。舊 Slug 不能是現行公開 Slug，目標須仍公開且 `sourceNodeToken` 等於別名所記錄的節點。成立時用 `encodeURIComponent` 編碼目標片段，再以 [getLocalePath](../../i18n/locales.ts) 保留語系，回永久 308。
3. 沒有有效別名時，[getArticleBySlug](repository.ts) 先找索引，再核對內文的 `slug`、`sourceNodeToken` 和 `draft`。缺檔、草稿、身分不符或不合法的路徑片段均不顯示。有效路徑的文章、轉址及找不到文章的結果均設 `revalidate = 60`。

## 列表與搜尋

- [List、list、Store.filter](../../../internal/blog/search.go) 先讀公開集合，依 [byDate](../../../internal/blog/article.go) 從新到舊排序。只在有搜尋詞時讀 `search-index.json`。搜尋索引缺檔、缺該篇、節點不符或該筆標為草稿時，改用公開索引內的標題、標籤與摘要比對，不讀正文。索引損壞仍報錯。
- [score、excerpt](../../../internal/blog/search.go) 將關鍵詞轉小寫並按空白切分。每個詞都要命中，標題、標籤名稱、摘要、正文分別加 80、50、30、10 分，可跨欄累加。同分保留發布日期順序。`matchedExcerpt` 優先擷取正文，再取摘要，最多取 160 個 UTF-16 單位並在截斷處加 `...`。
- [List](../../../internal/blog/search.go) 設 `s-maxage=60`、`stale-while-revalidate=300`。分頁、精選、網址狀態與討論串見[公開閱讀介面](../../features/blog/BUSINESS.md)。

## 歷史判斷及理由

| 判斷                             | 理由與目前狀態                                                               | 來源                                                                                                                                                                                                                                            |
| -------------------------------- | ---------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 改名保留舊路徑並清理舊 artifact  | 舊連結應找到同一 Article。殘留 JSON 不能使舊路徑繼續回傳過期內容。現行有效。 | [a755b42](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/a755b425b905f0d02017dd330698fff550c469fc)                                                                                                                                |
| 讀取與重用 artifact 必須核對身分 | Slug 與檔案存在不足以證明內容屬於正確 Source Document。現行有效。            | [e38cd14](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/e38cd1422bed1e81738680a094af35529dfbe3ea)、[對應回歸測試 c6cbe6a](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/c6cbe6a34cb6cc571bc53b05748aefdfb581c092) |
| alias 永久保留且不得重用         | 舊網址不能日後指向另一篇 Article。                                           | [901fd1e](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/901fd1e981df93496837c6074dbcc196b7886612)                                                                                                                                |

中文 Slug 曾因轉址未編碼而失敗。[smoke-build.ts 的 main](../../../scripts/smoke-build.ts) 檢查三語 308、目標文章閱讀與搜尋，以及草稿和節點不符的轉址。
