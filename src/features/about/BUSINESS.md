# 關於、履歷與經歷

[About](about.tsx) 依語系顯示個人故事、履歷、經歷與教育四個頁籤。[Resume](resume.tsx) 優先嵌入 `SITE_RESUME_EMBED_URL`，缺少時取 `SITE_RESUME_URL`。首頁自介、所在地與技能展示另見[語系與首頁文案](../../i18n/BUSINESS.md)。

## 資料來源與標誌

- [Story](story.tsx) 和 [EducationList](education-list.tsx) 透過 [useI18n](../../i18n/index.ts) 分別讀取 `messages.about.storyHtml` 和 `messages.about.education.items`。
- [CareerList](career-list.tsx) 從 [getCareers](careers.ts) 取得 `about.career.items`，其中 `BYTEDANCE_LOGO` 對應內嵌圖片。
- 復旦大學使用[本機校徽](../../../public/images/fudan.png)，取自[復旦大學標識原稿](https://www.fudan.edu.cn/fdbsxz/list.htm)。
- [Logo、logos](../../../internal/services/logo.go) 僅代理 `ccnu`、`xyzq` 對應的固定網址，未列入的鍵回 404。來源回 300 以上狀態時保留該狀態，網路錯誤回 500。成功時沿用來源 Content-Type，共享快取一天，重新驗證期間可沿用七天舊資料。

## 顯示規則

- [CareerList](career-list.tsx) 沒有資料時顯示空狀態。有資料時依結束時間由新至舊排序，同日再依開始時間排序。仍在職的項目在取得瀏覽器時間前優先排列，掛載後以當下時間作為結束日。
- [時間軸月份](../../common/lib/date.ts)與年資計算都以當地日曆解析起訖日期，避免 UTC 以西的訪客看到月初日期落在上個月。
- [CareerCard](career-card.tsx) 共用清單掛載時取得的 `asOf`，取得前暫不顯示在職年資。年數用 `differenceInYears`，月數取 `differenceInMonths` 除以 12 的餘數再加 1。已結束的經歷直接使用結束日。
- [Tabs](../../common/components/tabs.tsx) 的四個頁籤使用 Animata Fluid Tabs 的適配版，保留三語標籤及原內容。方向鍵／Home／End 移動焦點，Enter／Space 或點擊才切換面板。面板保留 tab／tabpanel 關聯，只掛載選中的內容，減少動態效果時停用滑動。
- 經歷與教育的 [Timeline](timeline.tsx) 使用 Aceternity Timeline 的適配版，桌面日期與節點跟隨區段，手機日期改在內容上方。光束跟隨頁面捲動，減少動態效果時改為靜態。日期只顯示在時間軸，不在內容重複。
- [CareerCard](career-card.tsx) 按 `responsibilities` 的專案名稱列出工作內容。[EducationCard](education-card.tsx) 按 `highlights` 的標題分組，競賽依語系檔內的榮譽順序排列，獎項以粗體顯示。兩種卡片都只在有內容時顯示展開按鈕。
- 教育依結束年份新至舊、再依起始年份排序，未結束的項目優先，空清單保留空狀態。

第三方來源與授權見[共用聲明](../../common/components/THIRD_PARTY_NOTICES.md)。
