import { articleListResponseSchema } from '@/common/contracts/blog';
import { fetchValidated } from '@/common/lib/fetcher';

export const fetchArticles = (url: string) =>
  fetchValidated(url, articleListResponseSchema.parse);
