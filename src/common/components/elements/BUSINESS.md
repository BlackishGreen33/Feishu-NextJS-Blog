# 共通互動與播放狀態

## 掛載、主題與瀏覽器狀態

- [ThemeSwitcher](ThemeSwitcher.tsx) 與其他瀏覽器介面使用 [useHasMounted](../../hooks/useHasMounted.ts)。SSR／首次 hydration 顯示 placeholder，掛載後讀 next-themes resolvedTheme。精簡模式的 [AnimatedThemeToggler](AnimatedThemeToggler.tsx) 採用 Magic UI circle Theme Toggler 的 MIT 適配版，保留圓形按鈕與 light／dark setter。View Transition 從按鈕展開，250ms ease-out。減少動態效果、API 不可用或失敗時直接切換，卸載與結束時釋放動畫。完整選單沿用既有行為。
- [useIsMobile](../../hooks/useIsMobile.ts) 在 SSR 與首次 hydration 都先使用未初始化的 viewport，掛載後才讀寬度。保留初始 `<769` 公式，effect 同步後使用 `<821`，不合併既有 breakpoint。[useLoading](../../hooks/useLoading.ts) 在 Router 首次 ready 後解除，沒有改成每次導航重新 loading。
- [Image、shouldBypassOptimizer](Image.tsx) 在來源改變時重置載入狀態和 `currentSrc`，出錯時才切換到已設定的備用圖片。`/feishu-assets/` 與 `/local-feishu-assets/` 開頭的路徑跳過圖片最佳化。
- 語言與 URL 的唯一規則來源為 [語系與網址](../../../i18n/BUSINESS.md)。

## Spotify 播放狀態

1. [NowPlayingDock](NowPlayingDock.tsx) 分別請求曲目和裝置，使用 [nowPlayingSchema、deviceSchema](../../schemas/spotify.ts) 驗證。只有 `songUrl` 非空才顯示播放欄。
2. [player](../../../../internal/services/spotify.go) 需要 `SPOTIFY_CLIENT_ID`、`SPOTIFY_CLIENT_SECRET` 和 `SPOTIFY_REFRESH_TOKEN`，缺一就不連線。憑證齊全時先換取 access token，再查詢播放器。播放器回 204 或狀態碼大於 400 時，裝置回空陣列、曲目回 `null`。HTTP 400、網路失敗、權杖或使用欄位格式錯誤回 500。
3. [AvailableDevices](../../../../internal/services/spotify.go) 依來源的 `type` 對照 `deviceInfo` 決定顯示型號與圖示，忽略來源裝置 ID。未識別的類型使用 `Unknown Device` 和 `device-unknown`。
4. [NowPlaying、trackInfo](../../../../internal/services/spotify.go) 以 `item` 有無決定是否回傳曲目。`is_playing` 若存在須為布林值，但不單獨控制顯示。專輯封面取第一個寬度為 640 的圖片，寬度可為 `null`，沒有符合項目就省略封面。

## 程式碼與互動游標

- [feishuHtmlSanitizeSchema](../../libs/htmlSanitizer.ts) 只允許程式碼標籤保留受限的語言類別與背景資料。[CodeBlockBase](CodeBlock.tsx) 使用 PrismLight 的常用語言及別名，未知語言以原名稱／純文字顯示。One Light／One Dark 跟隨 resolvedTheme，工具列語言名稱與複製按鈕並列，複製不包含樣式標記。
- [parseCodeBackgrounds](../../libs/codeBackgrounds.ts) 解析的背景資料是完整純文字 UTF-16 的半開區間及固定飛書色碼。非法、重疊或越界資料不套背景，仍顯示原文。背景 span 在語法 token 內，保留前景色，明暗主題採相同色系。
- [article-reading.css](../../styles/article-reading.css) 對可用按鈕、連結、選單及選擇控制設定 `cursor: pointer`。停用的控制項使用 `not-allowed`。
- 程式碼外框改接 Cult UI Code Block 的 MIT 單段外觀，控制列與正文共用背景，原有 Prism／精確飛書背景不變。介面顏色使用 Radix slate／teal 的語意變數。第三方來源及調整見 [授權聲明](THIRD_PARTY_NOTICES.md)。
- 語言與複製圖示置於右上角，使用浮動控制讓程式碼從頂部排起並繞開控制，不保留整列空白工具列。複製按鈕沒有可見文字，保留 aria-label、勾選回饋與 screen-reader status。
- [ClientCodeBlock](CodeBlock.tsx) 呼叫 `useHasMounted`，讓 SSR 與第一次 hydration 都使用相同 placeholder。不使用立即 resolve 的 no-SSR loader，避免同一模組已載入時產生不同初始 DOM。
