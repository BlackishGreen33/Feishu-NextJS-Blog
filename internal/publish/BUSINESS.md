# 飛書文章發布與媒體

同步以一個 Wiki 空間為來源，產出 Markdown 文章、索引和媒體。`sourceNodeToken` 是站內文章 ID，`sourceDocumentId` 用來讀取 docx。`sync-state.json` 記錄重用條件與媒體引用。公開查詢另見[文章身分與搜尋](../../src/server/blog/BUSINESS.md)。

## 從來源到發布

1. [predev、feishu:sync](../../package.json) 經 [spawnSync](../../scripts/feishu-sync.ts) 啟動 [main](../../cmd/feishu-sync/main.go)。開發模式帶 `--optional`，[feishu.New](../feishu/client.go) 缺 `FEISHU_APP_ID`、`FEISHU_APP_SECRET` 或 `FEISHU_SPACE_ID` 就跳過，不讀寫內容。其他同步錯誤在可選模式只記錄，手動命令預設失敗退出。[事件與排程](../trigger/BUSINESS.md) 也執行 [Sync](sync.go)。
2. [Client.List、pages、readNode](../feishu/documents.go) 遞迴列出知識庫，每頁 50 筆，只收 docx。缺 `items`、空間不符、重複節點、`has_more` 卻缺少或重複 `page_token` 都中止整輪。合法空清單仍可發布空索引。
3. [publication.prepare、documentState.matches](sync.go) 最多同時處理 3 份文件。先以 Slug 和節點核對舊文章，再用 [Client.Inspect](../feishu/documents.go) 讀來源。文件 ID、`contentVersion`（目前 2）、封面 token 均相同，且有相同 `revisionId` 才重用。來源沒有版本號時，改比對非空編輯時間 `objEditTime`。
4. 需重建時，[render](article.go) 取得 `Client.Blocks`，交給 [docx.Render](../docx/render.go) 轉成正文、頁面中繼資料和媒體引用。缺少根頁、重複區塊 ID、找不到子區塊或樹形展開失敗都拒絕該次轉換。[parseBlock](../docx/blocks.go) 檢查提及、提醒及同步區塊等來源欄位。
5. [assign、publication.publishArticle、Sync](sync.go) 分配網址，寫入媒體與文章，依序發布 `index.json` 和 `search-index.json`。兩份索引成功後，才清理媒體、寫入 `sync-state.json`、移除舊別名的文章檔。各檔分開寫入，後段失敗不會撤回已發布的檔案。

## 文章與舊網址

- [render、flag、sourceArticle.article](article.go) 優先採用頁面中繼資料或文首 YAML 的 `title`，再取 docx 標題、Wiki 節點標題。`hide`、`draft` 任一啟用，或 Wiki 標題有 `[hide]`、`[隐藏]`，就寫入 `draft=true`。`featured` 獨立判定。旗標接受布林真值或忽略大小寫的字串 `true`、`1`、`yes`、`y`、`on`。
- 缺摘要時，[Summarize](../blog/article.go) 取正文前 140 個 UTF-16 單位，截斷時加 `...`。缺封面用 `/images/blog-cover-personal.svg`。閱讀時間依純文字空白分詞，每 220 詞一分鐘，向上取整且至少一分鐘。
- [slugify](article.go) 取 `slug` 或標題，轉小寫後以連字號分隔。[assign](sync.go) 預留既有別名和本輪文章的舊 Slug。空值改用節點 token 末六碼的小寫，重名先附該後綴，再從 `-2` 遞增。改名將舊 Slug 綁定原節點，歷次別名跟隨最新 Slug，節點離開本輪集合時仍保留別名。
- [substitute](article.go) 只替換完整 Markdown 連結及 HTML `href`、`src` 的目標，保留查詢與片段。重用文章若需更新內部連結，[Article.WithContent](../blog/article.go) 保留其他原始欄位。

## 失敗與清理邊界

- [Client.request](../feishu/client.go) 遇到 429 或 2xx 業務錯誤含 `rate limit`、`too many requests` 時最多重試兩次。優先用正數 `Retry-After` 秒數，否則分別等 500、1000 毫秒。
- [publication.prepare](sync.go) 對單篇來源檢查或轉換失敗保留已核對的舊版，沒有舊版則略過。清單中已消失的文件不走此分支。儲存讀取、契約驗證、媒體下載及文章寫入失敗會中止整輪。狀態契約見 [blogSyncStateSchema](../../src/common/contracts/blog-sync.ts)。
- [media、resolve、prune](assets.go) 依 token 共用媒體，下載時由 [Client.Download](../feishu/client.go) 提供原始位元組、內容類型與檔名資訊，每篇最多同時處理 4 個檔案。舊檔存在才重用。新一版任何文件仍引用的 token 或路徑都受保留，刪除失敗保留記錄供後續重試。

## 程式碼文字背景

[renderer.code](../docx/text.go) 以 `data-feishu-code-background` 保存 UTF-16 背景範圍。[renderer.render](../docx/render.go) 對轉成 HTML 的表格、分欄和提示框標記 `data-feishu-code-searchable`。[PlainText](../blog/article.go) 排除一般圍欄程式碼與未標記的背景程式碼，讓摘要、搜尋與閱讀時間沿用同一規則。

歷史依據見[來源與發布分工](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/f2386bd)、[單篇失敗保留舊版](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/65527d8)、[轉換版本變動時重建](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/4475175)。
