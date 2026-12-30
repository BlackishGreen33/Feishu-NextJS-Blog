# DEV 舊評論

[BlogDetail](../blog-detail.tsx) 現在掛載 [GiscusComment](../../../common/components/giscus-comment.tsx)。舊的 [CommentList](comment-list.tsx) 和 `/api/comments` 仍保留，與 [Firebase 留言板](../../guestbook/BUSINESS.md) 的權限及刪除流程各自獨立。

- [Comments](../../../../internal/services/comments.go) 中 `devtoUsername` 目前為空字串，因此直接回成功的空陣列，不向 DEV 取得評論。
- 來源啟用時，`Comments` 將 `post_id` 作為 DEV 的 `a_id`。[sanitizeComments、commentPolicy](../../../../internal/services/comments.go) 檢查 `id_code`、`created_at`、`body_html`、使用者名稱和頭像，遞迴清洗 `children`。bluemonday 僅保留允許的標籤及連結 `href`，允許相對路徑及 http、https、mailto，丟棄 script、style、iframe 內容。
- 來源讀取、解析或欄位驗證失敗時，[cached](../../../../internal/services/http.go) 回 HTTP 200 和 `status=false`。`CommentList` 用 [commentResponseSchema](comment-schema.ts) 驗證結果，依呼叫端 `totalComments` 顯示計數或空狀態，僅渲染頂層 [CommentItem](comment-item.tsx)。
