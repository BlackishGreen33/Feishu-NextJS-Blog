import { readArticle, readIndex } from './storage';

const getArticleIndex = async () => {
  const index = await readIndex();
  if (!index)
    throw new Error(
      'No synced blog index found. Run pnpm feishu:sync or use the seed data.',
    );
  return {
    ...index,
    articles: index.articles.filter((article) => !article.draft),
  };
};

export const getArticleBySlug = async (slug: string) => {
  const index = await getArticleIndex();
  const indexedArticle = index.articles.find(
    (article) => article.slug === slug,
  );

  if (!indexedArticle || !slug || /[\\/\0]/.test(slug)) {
    return null;
  }

  const article = await readArticle(slug);

  if (
    article?.draft ||
    article?.slug !== indexedArticle.slug ||
    article.sourceNodeToken !== indexedArticle.sourceNodeToken
  ) {
    return null;
  }

  return article;
};

export const getArticleRedirectBySlug = async (slug: string) => {
  const index = await getArticleIndex();
  const redirect = index.redirects?.[slug];

  if (!redirect || index.articles.some((article) => article.slug === slug)) {
    return null;
  }

  const target = index.articles.find(
    (article) => article.slug === redirect.targetSlug,
  );

  return target?.sourceNodeToken === redirect.sourceNodeToken
    ? redirect.targetSlug
    : null;
};

export const getAllArticleSlugs = async () => {
  const index = await getArticleIndex();
  return index.articles.map((article) => article.slug);
};
