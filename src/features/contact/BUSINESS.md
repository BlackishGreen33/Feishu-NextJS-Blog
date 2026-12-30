# 聯絡表單與預約

1. [ContactForm 的 handleSubmit](contact-form.tsx) 以瀏覽器 `required`、`email` 和 [contactFormSchema](contact-schema.ts) 檢查 `name`、`email`、`message`。送出期間顯示進度，[sendContactForm](contact-api.ts) 把請求內容包在 `formData`。
2. [Contact](../../../internal/services/contact.go) 接收 `application/json` 或 `application/ld+json`。三欄必須是非空字串，不另要求電郵有頂級網域。只轉送這三欄，`access_key` 由伺服器的 `CONTACT_FORM_API_KEY` 提供，忽略呼叫端多送的欄位。
3. [fetchObject](../../../internal/services/http.go) 以 multipart 表單送到 Web3Forms。需上游 2xx 且回傳 JSON 物件，`message` 可省略，若有則須為字串。[Contact](../../../internal/services/contact.go) 不檢查上游 `success` 旗標。缺金鑰、輸入或回應格式錯誤及請求失敗都回 500 和 `Something went wrong!`。
4. `handleSubmit` 依站內 HTTP 200 顯示成功並清空，失敗保留文字。此結果不確認收件人已收到郵件。

[BookACall](book-a-call.tsx) 獨立讀取 `SITE_BOOK_CALL_URL`，沒有預約網址就顯示 `messages.contact.noScheduleLink`。
