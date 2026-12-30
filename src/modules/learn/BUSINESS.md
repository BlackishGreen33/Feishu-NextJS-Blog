# 學習內容與章節

[LEARN_CONTENTS](../../common/constant/learn.ts) 目前為空，倉庫未附課程 MDX。[LearnPage](../../pages/learn/index.tsx) 只列 `is_show` 為真的分類，無項目由 [LearnModule](index.tsx) 顯示空狀態。

## 課程從哪裡來

- [分類頁的 getStaticPaths](../../pages/learn/%5Bcontent%5D/index.tsx) 和 [內容頁的 getStaticPaths](../../pages/learn/%5Bcontent%5D/%5Bslug%5D.tsx) 依完整的 `LEARN_CONTENTS` 與所屬課程建路徑，未預建的路徑不動態生成。`getStaticProps` 找不到分類或指定課程時導向 `/404`。
- [loadMdxFiles](../../common/libs/mdx.ts) 讀取 `src/contents/learn/<category>/*.mdx`，缺目錄回空陣列。[learnCategorySchema、lessonMetaSchema](../../common/schemas/learn.ts) 限定分類為單一路徑片段，驗證中繼資料，把 YAML 日期物件轉 ISO 字串並保留額外欄位。
- [prepare-go.ts 的 lessons](../../../scripts/prepare-go.ts) 在建置時遍歷實際分類目錄，以同一個 loader 產生課程 ID、父分類、Slug 和標題。[Serve](../../../internal/learn/lessons.go) 從內嵌資料回傳 [LearnCard](components/LearnCard.tsx) 所需的 `slug` 計數或 [ContentDetail](components/ContentDetail.tsx) 所需的 `category` 清單。缺參數、多值或不合法路徑回 400，有效但未知的分類回 0 或空清單。首頁的 `is_show` 不參與這份索引。

## 章節與閱讀

- 分類頁按數字 `id` 排序，[groupContentByChapter](../../common/helpers/index.ts) 缺 `chapter_id` 時用 0，缺標題時用 `ungrouped`。[ContentList](components/ContentList.tsx) 僅有一組時預設展開。
- [ContentDetail](components/ContentDetail.tsx) 從目前 Slug 取得 ID，缺失時以 0 計。前後導航按零起算邊界找相鄰的 `id ± 1`，不跨缺號。`handleNavigation` 找到目標後捲到頁首再變更網址。`is_playground` 控制 [Playground](../playground/BUSINESS.md)，`is_comment` 控制 [GiscusComment](../blog/components/GiscusComment.tsx)，兩者預設關閉。
