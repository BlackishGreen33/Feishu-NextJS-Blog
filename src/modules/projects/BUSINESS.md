# 作品展示

[作品來源與公開條件](../../../internal/firebase/BUSINESS.md) 決定哪些作品入選、排序和欄位格式。頁面由 Pages Router 直接讀取 Firebase，`/api/projects` 另有 Go 入口。

| 入口                                                                 | 資料與顯示                                                                                                                                                                             | 找不到或讀取失敗                                            |
| -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| [作品列表的 getStaticProps](../../pages/projects/index.tsx)          | [getProjectsFromFirebase](../../server/firebase-db.ts) 取得公開清單，`revalidate: 60`。`ProjectsPage` 初始 6 項，[Projects](components/Projects.tsx) 觸發 `loadMore` 每次多顯示 2 項。 | 交付空陣列，顯示 `messages.projects.noData`，仍可重新生成。 |
| [作品詳情的 getServerSideProps](../../pages/projects/%5Bslug%5D.tsx) | 每次請求以 [getProjectBySlugFromFirebase](../../server/firebase-db.ts) 從公開清單比對 Slug。[ProjectDetail](components/ProjectDetail.tsx) 有 `content` 才展示 Markdown。               | 隱藏、查無或讀取失敗均回 `notFound`。                       |

[ProjectCard](components/ProjectCard.tsx) 與 [ProjectDetail](components/ProjectDetail.tsx) 使用 [parseProjectStacks](../../common/schemas/projects.ts) 解析技術清單。無效 JSON 或非字串陣列顯示空列表，不改寫來源。
