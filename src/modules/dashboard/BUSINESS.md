# 外部活動儀表板

## 現行規則與例外

- GitHub 僅顯示啟用帳號。personal token 有值時使用 GraphQL，沒有 token 時抓公開 contributions HTML。GraphQL 失敗再試公開頁；公開成功仍標記 configured=false，兩者都失敗時有 token 為 true、無 token 為 false。這個旗標表示私有設定，不能拿來判斷是否有公開資料。
- GitHub 日曆消費 colors／months／weeks／totalContributions；hover 顯示當日計數，週、最佳日與日均由日曆計算。動畫延遲依日序固定，避免 render 隨機值破壞 hydration。
- WakaTime 僅以伺服器端 WAKATIME_ACCESS_TOKEN 的 OAuth access token（僅 read_stats 權限）透過 Bearer header 讀取週統計與累計時間，不回退使用 WAKATIME_API_KEY。缺 token 時回傳 configured=false 的空狀態；來源失敗（含 401／403）或異型回應回傳 configured=true 的空狀態。語言只取前三名；categories 與 editors 保留，讀取缺省欄位不強制填造數據。
- last_update 使用 Asia/Jakarta 解讀及顯示距今時間，瀏覽器 effect 才計算，避免 SSR 時鐘差異。API 回應可被 JSON 序列化，保留 60 秒 shared cache／30 秒 stale-while-revalidate。
- [GitHub API](../../../internal/services/github.go) 與[靜態頁預載](../../services/github.ts)共用[帳號設定](../../../internal/services/github.json)。[WakaTime API](../../../internal/services/wakatime.go) 與 GitHub API 的回應由[前端 schema](../../common/schemas/dashboard.ts) 驗證。

## 歷史判斷與理由

- `f5279ff` 的站點重建引入現有展示；`c217f7e` 統一環境設定與缺設定 fallback。本輪保留兩種 GitHub 讀取、WakaTime 空狀態及 API 形狀，不把來源故障當成全站故障。
- 外部 JSON 驗證限於實際消費的欄位，保留額外欄位；不引入第二套 request/cache 設施，前端沿用 SWR。
- WakaTime 官方將 API key 限於外掛上傳活動，讀取統計改用 OAuth access token。personal token 頁面目前沒有 scope 選項，因此以私人 OAuth App 的 authorization-code flow 限定 read_stats，不公開上架；網站不新增 token 刷新流程，過期時須另行安全更新 access token，維持既有 API 與來源失敗隔離。[官方認證文件](https://wakatime.com/developers#authentication)

## 驗收重點

- 檢查缺少設定、GraphQL 回應格式錯誤與公開來源失敗時的顯示。確認 WakaTime 兩個端點使用 Bearer 認證，401／403 時不改用 API key。
