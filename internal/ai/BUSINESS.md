# AI 助手的站內資訊與回覆

[命令面板](../../src/features/command-palette/BUSINESS.md) 管理輸入與顯示，Go 決定提供哪些公開資料給 MiniMax。留言板另見[留言權限](../guestbook/BUSINESS.md)。

## 從提問到回覆

1. [sendMessageStream](../../src/features/command-palette/ai-api.ts) 送出 `prompt`、`locale`、`currentPath` 和 `stream`。[POST](../../src/app/api/chat/route.go) 交給 [Chat](chat.go)。無法解析、非字串或去除空白後為空的提問回 400，訊息為 `Prompt is required.`。只有布林值 `true` 會啟用串流。
2. [siteContext](context.go) 使用 [prepare-go.ts 的 locales](../../scripts/prepare-go.ts) 在建置時內嵌的頁名、描述與語言。未知語系回到 `DefaultLocale`。路徑移除查詢、片段與當前語系前綴，從 `/blog/` 後取得 Slug。
3. [blog.Context](../blog/search.go) 在請求時按[公開搜尋規則](../../src/server/blog/BUSINESS.md)選最多三篇，沒有匹配才取最新三篇。當前 Slug 符合公開索引且文章身分一致時，另附標題、摘要、標籤和 [Summarize](../blog/article.go) 截取的前 1200 個 UTF-16 正文單位。讀取失敗由 `Chat` 回 500，不呼叫模型。
4. [complete](provider.go) 將系統提示（可用 `MINIMAX_SYSTEM_PROMPT` 覆寫）與站內資訊組成一則 system 訊息，再附上去除首尾空白的本次提問。`MINIMAX_MODEL` 預設 `MiniMax-M2.7`，`temperature=0.7`、`max_completion_tokens=1024`、`n=1`、`reasoning_split=true`。`MINIMAX_API_KEY` 只由伺服器讀取。

## 串流與錯誤邊界

- [complete、streamReply](provider.go) 處理字串或文字陣列、移除思考標記，區分累積與增量文字。一般請求成功回 `reply`，缺金鑰為 500，上游成功卻無可顯示文字為 502，取消為 499。
- [Chat](chat.go) 在建立上下文後先送 HTTP 200 並開啟 SSE。後續用 `chunk` 傳文字，正常結束送 `done`，上游失敗送 `error`，最後寫入 `[DONE]`。取消會中止上游，已開啟的串流不把 499 當成錯誤事件。
- [createSSEParser](../../src/features/command-palette/sse.ts) 和 Go 的 `streamReply` 在結尾補齊事件分隔。[sendMessageStream](../../src/features/command-palette/ai-api.ts) 用 `aiBrowserEventSchema` 驗證內容，忽略無效事件，正常讀完才通知完成。錯誤後不再通知完成，使用者取消不顯示錯誤。[useAiAssistant](../../src/features/command-palette/use-ai-assistant.ts) 忽略已取消請求的回呼。
