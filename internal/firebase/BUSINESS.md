# 作品資料與瀏覽計數

作品讀取與計數共用 Realtime Database，但使用的權限不同。留言與飛書同步各自決定[留言權限](../guestbook/BUSINESS.md)與[同步租約](../trigger/BUSINESS.md)。

## 作品來源與公開條件

- [Projects](content.go) 供 [projects](../api/public.go) 使用。[作品頁](../../src/modules/projects/BUSINESS.md) 則直接呼叫 [getProjectsFromFirebase](../../src/server/firebase-db.ts)。兩者讀取 `projects`，有 Admin 設定時優先使用，未配置 Admin 則走公開 REST。缺 `NEXT_PUBLIC_FIREBASE_DB_URL` 回空列表。
- [Children、Projects](content.go) 與 [normalizeProject、sortProjects](../../src/server/firebase-db.ts) 接受陣列或按鍵儲存的資料。`title`、`slug` 須為非空字串。只有明確的 `is_show=false` 隱藏作品，只有 `is_featured=true` 優先展示。同組依 `updated_at` 新至舊，日期欄缺失用 epoch。
- `stacks` 保留字串或把陣列編為 JSON 字串，其他值用 `[]`。讀取失敗時，Go [projects](../api/public.go) 回 HTTP 200 和 `status=false`，頁面另有空狀態和 404 規則。

## 瀏覽計數

- [views](../api/public.go) 將單段公開路由 `/api/views` 的 GET 交給 [Views](content.go) 讀取 `contentmeta/<slug>`，POST 將計數加一。此路徑使用公開 REST，沒有登入或去重判定。缺資料庫網址直接回 0。
- `slug` 缺省會沿用字串 `undefined`，多值以逗號串接。[ValidKey](content.go) 拒絕空值、ASCII 控制字元，以及含有 `.`、`#`、`$`、`[`、`]` 或 `/` 的鍵。已配置時，無效鍵或資料庫失敗由 `views` 回 500。
- [viewCount](content.go) 相容舊的純數字與物件的 `views`，其餘從 0 起算。[database.transaction](database.go) 先取得 ETag，用 `If-Match` 寫回 `slug`、`views` 並保留原物件其他欄位。遇到衝突重讀再算，最多嘗試 25 次。
