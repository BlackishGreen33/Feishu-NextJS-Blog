# 外部活動儀表板

[Dashboard](dashboard.tsx) 分別展示 GitHub 貢獻和 WakaTime 程式開發統計。兩端一律先看實際資料，沒有可展示的內容時再用 `configured` 選擇空狀態文案。

## GitHub 貢獻

1. [GITHUB_ACCOUNTS](../../common/contracts/github.ts) 讀入 [github.json](../../../internal/services/github.json)，只展示 `is_active` 啟用的帳號。[DashboardPage](../../app/%5Blocale%5D/dashboard/page.tsx) 用 [getGithubUser、fetchGithubData](../../server/github.ts) 預載 `personal` 資料，`revalidate = 60`。預載失敗仍產生頁面。
2. [Contributions](contributions/contributions.tsx) 以 SWR 讀取帳號對應的站內網址。[GitHub、githubUser、publicCalendar](../../../internal/services/github.go) 負責 Go 查詢。兩條讀取路徑在個人 token 存在時先走 GraphQL，缺 token 或請求、契約驗證失敗時讀公開 contributions HTML。每次來源請求最多 15 秒，見 `GITHUB_TIMEOUT_MS` 與 [client](../../../internal/services/http.go)。
3. 公開頁成功時 `configured=false`，兩路皆失敗時依有無 token 回報設定狀態。`Contributions` 用 `contributionCalendar.weeks` 是否有內容決定顯示。[Calendar](contributions/calendar.tsx) 顯示每日計數，[Overview](contributions/overview.tsx) 根據日曆計算本週、最佳日和日均貢獻。

## WakaTime 開發統計

- [ReadStats、weeklyStats、wakaData](../../../internal/services/wakatime.go) 分別取得最近 7 天與 `all_time_since_today`，各自處理失敗。僅使用 `WAKATIME_ACCESS_TOKEN` 作為 Bearer 憑證，缺少時不請求且 `configured=false`。有設定但來源拒絕或資料不合法時，該部分回空資料且 `configured=true`。不使用 API key 讀統計，也沒有自動刷新權杖的流程。
- `weeklyStats` 取來源順序的前三個語言，保留分類與編輯器。累計資料失敗時 `text=null`、`total_seconds=0`。[CodingActivity](coding-activity/coding-activity.tsx) 以語言、分類、週總時間或累計文字判斷有無資料，掛載後以 `Asia/Jakarta` 解讀最後更新時間。
- 站內回應由 [githubDataSchema](../../common/contracts/github.ts) 和 [readStatsSchema](coding-activity/activity-schema.ts) 驗證，兩條 Go 入口均用 [cached](../../../internal/services/http.go) 設定共享快取 60 秒、允許在重新驗證時沿用舊資料 30 秒。

[WAKATIME_ACCESS_TOKEN](../../../.env.example) 的設定範例指定 `read_stats` 權限，授權與更新方式見 [README](../../../README.md)。
