# 留言板互動

[Guestbook](guestbook.tsx) 依登入狀態載入公開留言。前端用 API 回傳的布林值顯示站主徽章與操作按鈕，寫入權限、限額與分頁由[留言板服務](../../../internal/guestbook/BUSINESS.md)檢查。

## 登入與載入

- [SiteLayout](../../layouts/site-layout.tsx) 在留言板以外的頁面掛載 [GuestbookButton](widget/guestbook-button.tsx)，首次點擊才載入 [GuestbookWidget](widget/guestbook-widget.tsx)。
- [GuestbookAuth](guestbook-auth.tsx) 提供 Google 和 GitHub 登入。[useFirebaseGuestbookAuth](use-firebase-guestbook-auth.ts) 訂閱 Firebase 身分變化，未設定時在掛載後結束載入。
- [loadMessages](guestbook.tsx) 在身分變化後重新載入，完整頁每次 20 則，縮小版每次 10 則。[fetchGuestbookMessages](guestbook-api.ts) 隨已登入的請求附上 ID token，並驗證 [guestbookPageSchema](guestbook-schema.ts)。
- `configured=false` 時清空列表。續載用 `nextCursor` 取得較舊的留言，由 [mergeMessages、sortMessages](guestbook.tsx) 依 ID 去重，再按時間和 ID 排序。
- 完整頁依 `viewer.canModerate` 顯示隱藏按鈕，並依每則留言的 `canDelete` 顯示刪除按鈕。小工具只顯示可刪除且 `isOwnMessage` 為真的刪除按鈕。Firebase 身分切換時，介面重新載入對應的操作權限。

## 發布與移除

- [MessageInput](message-input.tsx) 在輸入空白或送出中停用按鈕。等待 [handleSendMessage](guestbook.tsx) 成功後才清空，失敗保留文字，結束後恢復焦點。
- [handleDeleteMessage、handleModerateMessage](guestbook.tsx) 等候 [deleteGuestbookMessage、moderateGuestbookMessage](guestbook-api.ts) 成功，再移除已刪除或已隱藏的項目。重新公開的回應只更新列表內同 ID 的留言，這個畫面沒有另外讀取隱藏清單。
