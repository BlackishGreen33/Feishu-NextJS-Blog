# 作品資料

作品、留言板與飛書同步共用 Firebase Realtime Database。[留言權限](../guestbook/BUSINESS.md)與[同步租約](../trigger/BUSINESS.md)由各自的模組管理。

## 作品來源與公開條件

- [Projects](content.go) 供 [projects](../api/public.go) 使用。[作品頁](../../src/features/projects/BUSINESS.md) 則直接呼叫 [getProjectsFromFirebase](../../src/server/firebase-db.ts)。兩者讀取 `projects`，有 Admin 設定時優先使用，未配置 Admin 則走公開 REST。缺 `NEXT_PUBLIC_FIREBASE_DB_URL` 回空列表。
- [Children、Projects](content.go) 與 [normalizeProject、sortProjects](../../src/server/firebase-db.ts) 接受陣列或按鍵儲存的資料。`title`、`slug` 須為非空字串。只有明確的 `is_show=false` 隱藏作品，只有 `is_featured=true` 優先展示。同組依 `updated_at` 新至舊，日期欄缺失用 epoch。
- `stacks` 保留字串或把陣列編為 JSON 字串，其他值用 `[]`。讀取失敗時，Go [projects](../api/public.go) 回 HTTP 200 和 `status=false`，頁面另有空狀態和 404 規則。
