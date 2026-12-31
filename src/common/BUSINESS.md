# 共用元件與瀏覽器互動

## 掛載、主題與瀏覽器狀態

- [ThemeSwitcher](components/theme-switcher.tsx) 與其他瀏覽器介面使用 [useHasMounted](hooks/use-has-mounted.ts)。SSR／首次 hydration 顯示 placeholder，掛載後讀 next-themes resolvedTheme。精簡模式的 [AnimatedThemeToggler](components/animated-theme-toggler.tsx) 採用 Magic UI circle Theme Toggler 的 MIT 適配版，保留圓形按鈕與 light／dark setter。View Transition 從按鈕展開，250ms ease-out。減少動態效果、API 不可用或失敗時直接切換，卸載與結束時釋放動畫。完整選單沿用既有行為。
- [useIsMobile](hooks/use-is-mobile.ts) 在 SSR 與首次 hydration 都先使用未初始化的 viewport，掛載後才讀寬度。保留初始 `<769` 公式，effect 同步後使用 `<821`，不合併既有 breakpoint。
- [Image、shouldBypassOptimizer](components/image.tsx) 在來源改變時重置載入狀態和 `currentSrc`，出錯時才切換到已設定的備用圖片。`/feishu-assets/` 與 `/local-feishu-assets/` 開頭的路徑跳過圖片最佳化。經歷與教育的 `/api/logo?` 圖片直接由瀏覽器請求，避免本機 Next.js 圖片最佳化器以模擬請求呼叫 Go 路由時回傳 500。
- 語言與 URL 的唯一規則來源為 [語系與網址](../i18n/BUSINESS.md)。

## 程式碼與互動游標

- [feishuHtmlSanitizeSchema](components/markdown/html-sanitizer.ts) 只允許程式碼標籤保留受限的語言類別與背景資料。[CodeBlockBase](components/markdown/code-block.tsx) 使用 PrismLight 的常用語言及別名，未知語言以原名稱／純文字顯示。One Light／One Dark 跟隨 resolvedTheme，工具列語言名稱與複製按鈕並列，複製不包含樣式標記。
- [parseCodeBackgrounds](components/markdown/code-backgrounds.ts) 解析的背景資料是完整純文字 UTF-16 的半開區間及固定飛書色碼。非法、重疊或越界資料不套背景，仍顯示原文。背景 span 在語法 token 內，保留前景色，明暗主題採相同色系。
- [article-reading.css](styles/article-reading.css) 對可用按鈕、連結、選單及選擇控制設定 `cursor: pointer`。停用的控制項使用 `not-allowed`。
- 程式碼外框改接 Cult UI Code Block 的 MIT 單段外觀，控制列與正文共用背景，原有 Prism／精確飛書背景不變。介面顏色使用 Radix slate／teal 的語意變數。第三方來源及調整見 [授權聲明](components/THIRD_PARTY_NOTICES.md)。
- 語言與複製圖示置於右上角，使用浮動控制讓程式碼從頂部排起並繞開控制，不保留整列空白工具列。複製按鈕沒有可見文字，保留 aria-label、勾選回饋與 screen-reader status。
- [ClientCodeBlock](components/markdown/code-block.tsx) 呼叫 `useHasMounted`，讓 SSR 與第一次 hydration 都使用相同 placeholder。不使用立即 resolve 的 no-SSR loader，避免同一模組已載入時產生不同初始 DOM。
