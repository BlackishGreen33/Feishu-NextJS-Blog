import { cache } from 'react';
import { notFound, permanentRedirect } from 'next/navigation';

import BackButton from '@/common/components/back-button';
import Container from '@/common/components/container';
import { getPageMetadata } from '@/common/config/seo';
import { SITE_DEFAULT_BLOG_COVER } from '@/common/config/site';
import { BlogDetail } from '@/features/blog';
import { getLocalePath } from '@/i18n/locales';
import {
  getAllArticleSlugs,
  getArticleBySlug,
  getArticleRedirectBySlug,
} from '@/server/blog/repository';

export const revalidate = 60;
export const dynamic = 'force-static';

export async function generateStaticParams() {
  const slugs = await getAllArticleSlugs().catch(() => []);
  return slugs.map((slug) => ({ slug }));
}

type Props = PageProps<'/[locale]/blog/[slug]'>;

const readArticle = cache(async (locale: string, slug: string) => {
  const target = await getArticleRedirectBySlug(slug);
  if (target)
    permanentRedirect(
      getLocalePath(`/blog/${encodeURIComponent(target)}`, locale),
    );
  const article = await getArticleBySlug(slug);
  if (!article) notFound();
  return article;
});

export async function generateMetadata({ params }: Props) {
  const { locale, slug } = await params;
  const article = await readArticle(locale, slug);
  return getPageMetadata(locale, `/blog/${article.slug}`, {
    title: article.title,
    description: article.summary,
    image: article.cover || SITE_DEFAULT_BLOG_COVER,
    article: {
      publishedTime: article.publishedAt,
      modifiedTime: article.updatedAt,
    },
  });
}

export default async function BlogDetailPage({ params }: Props) {
  const { locale, slug } = await params;
  // Next 16 encodes page params, while generateMetadata receives the original slug.
  const article = await readArticle(locale, decodeURIComponent(slug));
  return (
    <Container>
      <BackButton url='/blog' />
      <BlogDetail {...article} />
    </Container>
  );
}
