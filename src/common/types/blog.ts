import type { z } from 'zod';

import type {
  articleIndexSchema,
  articleListResponseSchema,
  articleSchema,
  articleSummarySchema,
} from '@/common/schemas/blog';
import type { legacyCommentSchema } from '@/common/schemas/comments';

export type ArticleSummary = z.infer<typeof articleSummarySchema>;
export type Article = z.infer<typeof articleSchema>;
export type ArticleIndex = z.infer<typeof articleIndexSchema>;
export type ArticleListResponse = z.infer<typeof articleListResponseSchema>;

export type BlogItemProps = ArticleSummary;
export type BlogDetailProps = Article;

export type BlogFeaturedProps = {
  data: BlogItemProps[];
};

export type CommentItemProps = z.infer<typeof legacyCommentSchema>;
