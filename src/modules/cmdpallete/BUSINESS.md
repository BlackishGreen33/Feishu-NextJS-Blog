# 站內搜尋與 AI 互動

1. [CommandPalette](../../common/components/elements/CommandPalette.tsx) 開啟時結合選單和[公開文章](../../server/blog/BUSINESS.md)。輸入變動等 500 毫秒後查詢，`ARTICLE_RESULT_LIMIT` 為 5。沒有關鍵詞時取最新文章。
2. 關鍵詞非空、文章已載入且所有分組都沒有結果，才顯示 [QueryNotFound](components/QueryNotFound.tsx)。可改用 Google 搜尋或詢問 AI。選擇 AI 後 `askAssistantClicked` 會停用選單選取。
3. [useAiAssistant](hooks/useAiAssistant.ts) 的 `handleAskAiAssistant` 先中止前一次請求，清空舊回覆，再由 [sendMessageStream](../../services/ai.ts) 送出問題。站內資訊、語系和上游錯誤由 [AI 助手](../../../internal/ai/BUSINESS.md) 處理。
4. 收到第一段文字就停止等待，後續逐段附加。若已有部分回覆，發生錯誤時保留文字並在末尾附上提示。[AiResponses](components/AiResponses.tsx) 使用 [normalizeStreamingMarkdown](libs/normalizeStreamingMarkdown.ts) 處理尚未完成的 Markdown，逐步顯示並關閉原始 HTML。
5. [handleAiClose](hooks/useAiAssistant.ts) 中止請求並重設狀態。每個回呼都會比對 `AbortController` 身分，避免舊結果覆蓋新問題。
