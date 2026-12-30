# 留言板互動

[Chat](components/Chat.tsx) 依登入狀態載入公開留言。顯示哪些操作由回傳的 `viewer` 決定，實際權限、限額與分頁由[留言板服務](../../../internal/guestbook/BUSINESS.md)檢查。

## 登入與載入

- [ChatAuth](components/ChatAuth.tsx) 提供 Google 和 GitHub 登入。[useFirebaseGuestbookAuth](hooks/useFirebaseGuestbookAuth.ts) 訂閱 Firebase 身分變化，未設定時在掛載後結束載入。
- [loadMessages](components/Chat.tsx) 在身分變化後重新載入，完整頁每次 20 則，縮小版每次 10 則。[fetchGuestbookMessages](../../services/guestbook.ts) 隨已登入的請求附上 ID token，並驗證 [guestbookPageSchema](../../common/schemas/guestbook.ts)。
- `configured=false` 時清空列表。續載用 `nextCursor` 取得較舊的留言，由 [mergeMessages、sortMessages](components/Chat.tsx) 依 ID 去重，再按時間和 ID 排序。

## 發布與移除

- [ChatInput](components/ChatInput.tsx) 在輸入空白或送出中停用按鈕。等待 [handleSendMessage](components/Chat.tsx) 成功後才清空，失敗保留文字，結束後恢復焦點。
- [handleDeleteMessage、handleModerateMessage](components/Chat.tsx) 等候 [deleteGuestbookMessage、moderateGuestbookMessage](../../services/guestbook.ts) 成功，再移除已刪除或已隱藏的項目。`published` 回應只更新列表內同 ID 的留言，這個畫面沒有另外讀取隱藏清單。
