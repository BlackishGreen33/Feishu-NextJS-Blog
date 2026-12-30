# JavaScript Playground

[PlaygroundPage](../../pages/playground.tsx) 與[課程內的 ContentPlayground](../learn/components/ContentPlayground.tsx) 共用 [Playground](components/Playground.tsx)。課程可傳 `initialCode` 初始化編輯內容。一般與全螢幕顯示共用 `code`、`output` 和 `isError`。

## 執行與例外

1. [CodeEditor 的 handleEditorMount](components/CodeEditor.tsx) 在 Monaco 掛載 500 毫秒後格式化。[CodePlayground](components/CodePlayground.tsx) 在手機改用垂直分區，編輯區重設為 50%。
2. [handleRunCode](components/Playground.tsx) 以瀏覽器的 `Function` 同步執行文字。暫時擷取 `console.log` 的第一個參數，再接上回傳值。執行在目前網頁環境中，沒有隔離或等待非同步工作。
3. 正常返回、語法錯誤及執行中拋錯都先由 `finally` 恢復原來的 `console.log`，才格式化結果或錯誤。`Error` 用字串表示，其他拋出值使用原有的未知錯誤提示。失敗後保留編輯內容，可再次執行。
