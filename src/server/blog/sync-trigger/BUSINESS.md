# Feishu 事件同步、queue 與 lease

本文說明如何驗證飛書事件、合併短時間內的修改，以及協調佇列與排程同步。內容轉換及媒體清理見[文章發布規則](../BUSINESS.md)。

## 現行規則與例外

- [Webhook 入口](../../../app/api/webhooks/feishu/route.go)只接受 POST。缺少應用 ID 或驗證 token 時回 503。在 Vercel 上還必須設定加密金鑰。
- [事件驗證](../../../../internal/trigger/webhook.go)限制請求內容為 256 KiB。明文及加密 URL challenge 都要核對 token。加密事件須通過 SHA-256 簽章和前後 10 分鐘的時間檢查。只有 token、應用 ID、文件類型和事件欄位均有效的 docx 編輯事件會觸發同步。
- [事件紀錄](../../../../internal/trigger/state.go)以 `eventId` 去重，保留最近 24 小時內最多 256 筆紀錄。新事件才會增加 `generation`。先寫入 Firebase 再發送訊息，任一步失敗都回 503。來源重送相同事件時會再次安排喚醒，避免上次投遞失敗後漏掉同步。
- [同步排程](../../../../internal/trigger/sync.go)在最後一次編輯後等 120 秒，連續編輯時從第一次起最多等 600 秒。消費者讀取 Firebase 的最新進度，即使收到舊訊息也會依目前的 `generation` 重新排程。
- 佇列與 cron 共用 120 秒租約。[Firebase 交易](../../../../internal/firebase/database.go)每次取得伺服器資料和 ETag，條件寫入衝突時重新讀取並判斷。只有交易提交成功才能執行同步。完成或釋放租約時必須同時核對租約 ID 與 `generation`。
- 同步期間收到的新事件留待下一輪處理。同步失敗時釋放租約，保留 `processedGeneration`。若既有狀態格式或 `generation` 無效，回到初始狀態，可能遺失待處理的進度。其餘選填欄位逐項檢查。
- [佇列消費者](../../../../internal/trigger/queue.go)按 [Vercel Queues HTTP API](https://vercel.com/docs/queues/api) 取得、延後及確認訊息。收到附收據的回調時先向佇列確認租約，只有訊息 ID 時先領取訊息。無效訊息直接確認，不執行同步。`generation` 必須是正安全整數。同步失敗後從 60 秒起加倍延後，最多 3600 秒。第 10 次失敗記錄重試耗盡並確認訊息，待處理的進度留給 cron。
- [Cron 入口](../../../app/api/cron/feishu-sync/route.go)核對 `CRON_SECRET`，租約競爭時回 503 和 `Retry-After: 120`。缺 Firebase Admin 設定時直接同步。更新文件訂閱失敗不會阻止已授權的同步。

## 歷史判斷與理由

原有 transaction 與去重測試記錄了「冷快取不等於遠端空資料」及「先持久化再喚醒」的判斷；2026-10-22 治理集中 state schema、保留公開 import path，新增 malformed webhook 的公開錯誤測試，沒有改動簽章或 lease 算法。

來源：[事件同步 0ec8632](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/0ec8632)、[加密 challenge c7fd3a5](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/c7fd3a5)、[冷快取 lease a472e6c](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/a472e6c)。

## 驗收重點

- 檢查 webhook 驗證、重播限制、事件去重與延遲合併。確認 Firebase 條件寫入衝突後會重新讀取狀態，佇列忽略無效訊息並記錄重試耗盡。

## 子索引與跨域連結

- [內容 owner](../BUSINESS.md)
