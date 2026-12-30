# 語系、首頁文案與網址

## 首頁顯示什麼

- [LOCALES、DEFAULT_LOCALE、MESSAGES](messages/index.ts) 將 [繁體中文 zhTWMessages](messages/zh-TW.ts)、[簡體中文 zhCNMessages](messages/zh-CN.ts) 和 [英文 enMessages](messages/en.ts) 對應到 `zh-TW`、`zh-CN`、`en`。[normalizeLocale、getMessages](index.ts) 對缺少或未知語系採 `zh-TW`。
- [Introduction](../modules/home/components/Introduction.tsx) 經 [useSiteConfig、getSiteConfig](../common/config/site.ts) 讀取 `site.profileGreeting`、`site.profileBio` 及 `site.profileFacts`。個人簡介使用 `profileBio`，所在地取自 `profileFacts`，陣列空時隱藏列表。[經歷與教育](../modules/about/BUSINESS.md) 使用獨立的 `about` 欄位。

## 切換語言與搜尋引擎網址

- [LanguageSwitcher 的 handleSwitchLocale](../common/components/elements/LanguageSwitcher.tsx) 選到目前語系時不動作。切換前先寫入一年有效、路徑為 `/`、`SameSite=Lax` 的 `NEXT_LOCALE`，再將原 `pathname`、`query`、`asPath` 交給 Pages Router 導航。
- [normalizePath、getLocalePath](../common/config/seo.ts) 去掉既有語系前綴、查詢和片段，再按新語系產生網址。繁中不加前綴，其他語系加 `/zh-CN` 或 `/en`。[getCanonicalUrl、getLanguageAlternates](../common/config/seo.ts) 與[文章舊網址轉址](../server/blog/BUSINESS.md) 共用這套規則。
