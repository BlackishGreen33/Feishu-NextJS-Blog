# 留言板認證、發布與分頁

[留言板介面](../../src/features/guestbook/BUSINESS.md) 負責登入和載入。Go 根據 Firebase 身分決定權限，資料存於 Realtime Database。文章下方的 Giscus 與 [DEV 舊評論](../../src/features/blog/comments/BUSINESS.md) 不共用這些留言。

## 誰能看、誰能改

- [configuredPath、List](list.go) 需要 [firebase.Configured](../firebase/database.go) 和 `NEXT_PUBLIC_FIREBASE_CHAT_DB`。缺設定時讀取回 `configured=false` 的匿名空頁，寫入回 503。讀取使用 `private, no-store`。
- [authenticate、verificationKey](auth.go) 以 Google 公鑰核對 Firebase ID token 的簽章、專案、簽發者、UID 與時間。缺少或無效的身分一律視為匿名。管理員依 `GUESTBOOK_ADMIN_UIDS` 逗號清單判定。
- [List](list.go) 對所有人僅回傳 `published`。登入者可發布，作者或管理員可 [Delete](mutations.go) 軟刪除。只有管理員可用 [Moderate](mutations.go) 將狀態改成 `published`、`hidden` 或 `deleted`，包括重新公開。
- [update](mutations.go) 在交易內重讀作者與留言。無登入回 401，無權限回 403，不合 [ValidKey](../firebase/content.go) 的 ID 或缺失留言回 404。狀態連同 `is_show`、新舊格式更新時間一起寫入，僅 `deleted` 保留刪除時間。

## 發布與限額

1. [createGuestbookMessage](../../src/features/guestbook/guestbook-api.ts) 把文字與 ID token 送到 [POST](../../src/app/api/guestbook/messages/route.go)。[Create](mutations.go) 去除首尾空白，拒絕空訊息或超過 500 個 UTF-16 單位的文字。部分 emoji 佔兩個單位。
2. [reserve](mutations.go) 在 `meta/rate-limits/<uid>` 以 [Transaction](../firebase/database.go) 預留額度。每個 UID 自 `windowStartedAt` 起 60 秒最多三次，超過回 429。預留與訊息寫入分開，寫入失敗仍佔一次額度。
3. `Create` 以隨機 ID 新增 `published` 訊息，名稱依序取登入名稱、電郵帳號或 `Guest`。瀏覽器以 [guestbookMutationSchema](../../src/features/guestbook/guestbook-schema.ts) 驗證成功回應後才更新畫面。

## 舊資料與分頁

- [normalize、dates](records.go) 相容舊 Firebase key、`created_at` 日期與 `createdAt` 毫秒數。缺建立時間取 epoch。無有效狀態時先看 `is_show=false`，再看刪除時間，否則視為公開。缺 UID 用空字串，缺名稱或頭像用 `Guest` 或 `profileImage`。
- [List、page.load](list.go) 未指定、重複、為零或不是整數的 `limit` 採 20，其餘限制在 1 至 50。取最新一批可見訊息，頁內由舊到新。`nextCursor` 取本頁最舊的一則。[decodeCursor、compareMessages](records.go) 只接受嚴格早於邊界的 `(created_at, id)`，同時間依英文排序規則比較 ID。解碼失敗回第一頁。
- 每頁最多掃描五批，過濾隱藏、刪除和重複 ID，可能不足一頁。僅當 Firebase 明確指出缺 `created_at` 索引時改為全量讀取後分頁，其他查詢錯誤回 500。

歷史依據見[伺服器接管權限](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/ba80207)與[舊資料庫缺少索引時的讀取](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/e999a41)。
