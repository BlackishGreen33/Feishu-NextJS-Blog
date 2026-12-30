# 飛書編輯事件、佇列與排程

編輯事件用來通知網站重讀知識庫。事件不攜帶文章內容，也不決定公開範圍。佇列與排程最終都呼叫 [publish.Sync](../publish/sync.go)，內容轉換與清理見[文章發布](../publish/BUSINESS.md)。

## 從編輯到同步

1. [Webhook](webhook.go) 接收 [POST 回調](../../src/app/api/webhooks/feishu/route.go)。通過驗證的 `drive.file.edit_v1` 且 `file_type=docx` 必須有 `event_id`、`file_token`。其他合法事件回 `code=0`，不安排同步。
2. [recordChange](state.go) 先在 Firebase `system/feishu-sync-trigger` 記錄進度，再送出 `eventId`、`generation`。最近 24 小時保留最多 256 筆。新事件才增加 `generation`，重送沿用原代次並再次嘗試投遞。任一步失敗回 503。
3. [Queue、queue.consume](queue.go) 取得訊息後，[processWakeup](sync.go) 重讀最新進度。`processedGeneration >= generation` 即結束。否則取最後一次編輯後 120 秒和本輪首次編輯後 600 秒中的較早時間。未到期就以最新代次重新投遞。
4. [runSync](sync.go) 用 [firebase.Transaction](../firebase/database.go) 取得 120 秒租約。ETag 衝突後重讀，代次改變或租約仍有效就不執行。完成或釋放時核對租約 ID 與租約代次。成功才推進 `processedGeneration`，期間抵達的較新事件留待後續處理。

## 驗證與例外

- [Webhook、signatureError、decrypt](webhook.go) 限制請求為 256 KiB。缺 `FEISHU_APP_ID` 或 `FEISHU_VERIFICATION_TOKEN` 回 503，Vercel 另要求 `FEISHU_ENCRYPT_KEY`。設定金鑰後，編輯事件須加密並通過 SHA-256 簽章與前後 10 分鐘時間檢查，再驗證 token 和應用 ID。`url_verification` 允許明文或未簽章的加密 challenge，仍須核對 token。
- [experimentalTriggers](../../vercel.json) 以 `queue/v2beta` 綁定 `feishu-sync`。部署後由 [Vercel Queues](https://vercel.com/docs/queues/concepts) 私下呼叫，外部網址不能驗證投遞。本機 [checkGoApis](../../scripts/smoke-api.ts) 的 GET 只確認入口可用。[queue.request](queue.go) 使用佇列 HTTP v3。回調帶收據時先續租，僅帶訊息 ID 時先領取。已領取且缺少事件 ID 或代次不是正安全整數的訊息會被確認並略過。
- [queue.consume](queue.go) 在處理失敗後從 60 秒起加倍延後，最多 3600 秒。第 10 次失敗記錄並確認訊息，未完成的進度保留給排程。[normalize](state.go) 對無法解析或 `generation` 無效的狀態回到初始值，可能失去待辦進度。其餘欄位逐項檢查。
- [Feishu Sync 工作流](../../.github/workflows/feishu-sync.yml) 可手動觸發，也以 `17 */6 * * *` 呼叫 [Cron](sync.go)。缺少或不符 `CRON_SECRET` 的 Bearer 憑證回 401。[ReconcileSubscriptions](../feishu/documents.go) 嘗試更新 docx 訂閱，失敗仍執行同步。`scheduledSync` 即使沒有新事件也會同步，租約競爭回 503 和 `Retry-After: 120`。缺 Firebase Admin 設定時直接呼叫 `publish.Sync`，不取得租約。

歷史依據見[先記錄事件再投遞](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/0ec8632)、[加密 challenge](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/c7fd3a5)與[租約須讀遠端狀態](https://github.com/BlackishGreen33/Feishu-NextJS-Blog/commit/a472e6c)。
