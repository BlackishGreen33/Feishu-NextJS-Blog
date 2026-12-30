# 作品展示

[作品來源與公開條件](../../../internal/firebase/BUSINESS.md) 決定哪些作品入選、排序和欄位格式。頁面由伺服器元件直接讀取 Firebase，`/api/projects` 另有 Go 入口。

| 入口                                                               | 資料與顯示                                                                                                                                                                | 找不到或讀取失敗                                            |
| ------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| [ProjectsPage](../../app/%5Blocale%5D/projects/page.tsx)           | [getProjectsFromFirebase](../../server/firebase-db.ts) 取得公開清單，`revalidate = 60`。[Projects](projects.tsx) 的 `visibleProjects` 初始為 6，捲動載入時每次增加 2 項。 | 交付空陣列，顯示 `messages.projects.noData`，仍可重新生成。 |
| [readProject](../../app/%5Blocale%5D/projects/%5Bslug%5D/page.tsx) | 每次請求以 [getProjectBySlugFromFirebase](../../server/firebase-db.ts) 從公開清單比對 Slug。[ProjectDetail](project-detail.tsx) 有 `content` 才展示 Markdown。            | 隱藏、查無或讀取失敗均回 `notFound`。                       |

[ProjectCard](project-card.tsx) 與 [ProjectDetail](project-detail.tsx) 使用 [parseProjectStacks](../../common/contracts/projects.ts) 解析技術清單。無效 JSON 或非字串陣列顯示空列表，不改寫來源。
