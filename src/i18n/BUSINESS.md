# 語系、首頁文案與網址

## 首頁顯示什麼

- [LOCALES、DEFAULT_LOCALE](locales.ts) 與 [MESSAGES](messages.ts) 將 [繁體中文 zhTWMessages](zh-tw.ts)、[簡體中文 zhCNMessages](zh-cn.ts) 和 [英文 enMessages](en.ts) 對應到 `zh-TW`、`zh-CN`、`en`。[normalizeLocale](locales.ts) 與 [getMessages](messages.ts) 對缺少或未知語系採 `zh-TW`。
- [Introduction](../features/home/introduction.tsx) 經 [useSiteConfig、getSiteConfig](../common/config/site.ts) 讀取 `site.profileGreeting`、`site.profileBio` 及 `site.profileFacts`。個人簡介使用 `profileBio`，所在地取自 `profileFacts`，陣列空時隱藏列表。[經歷與教育](../features/about/BUSINESS.md) 使用獨立的 `about` 欄位。
- [SkillsSection](../features/home/skills-section.tsx) 顯示 `homeSkillsTitle` 和 [Skills](../features/home/skills.tsx)。伺服器和瀏覽器初次渲染都保留三個空列。掛載後，Skills 將 [STACKS](../common/constants/stacks.tsx) 隨機排列成三列，第二列反向捲動，後續渲染沿用原順序。

## 語系與公開網址

- [proxy](../proxy.ts) 優先採用網址中的 `/zh-TW`、`/zh-CN` 或 `/en`，忽略前綴大小寫。無前綴時，[getPreferredLocale](../proxy.ts) 先讀 `NEXT_LOCALE`，再讀 `Accept-Language` 的第一項。[normalizePreferredLocale](../proxy.ts) 將 `zh-CN`、`zh-Hans` 歸為簡中，`en` 開頭歸為英文，其餘回繁中。
- 繁中在站內改寫至 `/zh-TW`，公開網址維持無前綴。簡中與英文以 307 轉到對應前綴，保留查詢。API、Next.js 內部資源與靜態檔案不做語系協商。[redirects](../../next.config.js) 保留 `/zh-TW/` 首頁別名，其他頁面移除尾斜線時一併移除預設語系前綴。
- [proxy](../proxy.ts) 驗證路徑的百分比編碼，查詢字串不參與。文章、作品、課程的動態路徑及 API 編碼無效時回 400，其他未匹配的路徑回 404。帶副檔名的內容網址未指定語系時保留繁中。
- [RootLayout](../app/%5Blocale%5D/layout.tsx) 將文件語言設為 `zh-Hant`、`zh-Hans` 或 `en`。[useI18n](index.ts) 從路由參數取得語系與文案。

## 切換語言與搜尋引擎網址

- [LanguageSwitcher 的 handleSwitchLocale](../common/components/language-switcher.tsx) 選到目前語系時不動作。切換前先寫入一年有效、路徑為 `/`、`SameSite=Lax` 的 `NEXT_LOCALE`，再透過 `router.push` 切換路徑，保留查詢與片段。
- [LocaleLink](link.tsx) 與[文章舊網址轉址](../server/blog/BUSINESS.md) 使用 [getLocalePath](locales.ts) 產生站內網址。[getPageMetadata、getCanonicalUrl、getLanguageAlternates](../common/config/seo.ts) 依頁面路徑產生標準網址與三種語系連結，不含查詢與片段。
