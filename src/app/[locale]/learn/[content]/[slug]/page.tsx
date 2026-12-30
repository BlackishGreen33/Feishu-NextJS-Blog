import { cache } from 'react';
import { notFound } from 'next/navigation';

import BackButton from '@/common/components/back-button';
import Container from '@/common/components/container';
import { getPageMetadata } from '@/common/config/seo';
import {
  ContentDetail,
  ContentDetailHeader,
  LEARN_CONTENTS,
} from '@/features/learn';
import { getMessages } from '@/i18n/messages';
import { loadMdxFiles } from '@/server/mdx';

type Props = PageProps<'/[locale]/learn/[content]/[slug]'>;

export const dynamicParams = false;

export const generateStaticParams = () =>
  LEARN_CONTENTS.flatMap(({ slug: content }) =>
    loadMdxFiles(content).map(({ slug }) => ({ content, slug })),
  );

const readLesson = cache((content: string, slug: string) => {
  if (!LEARN_CONTENTS.some((item) => item.slug === content)) notFound();
  return loadMdxFiles(content).find((item) => item.slug === slug) ?? notFound();
});

export async function generateMetadata({ params }: Props) {
  const { locale, content, slug } = await params;
  const { frontMatter: meta } = readLesson(content, slug);
  const section = `${getMessages(locale).pages.learnTitle} ${meta.category}`;
  return getPageMetadata(locale, `/learn/${content}/${slug}`, {
    title: `${section} : ${meta.title}`,
    description: `${section} - ${meta.title}${locale === 'en' ? ' with detailed explanations' : ''}`,
    image: meta.cover_url ?? '',
    article: { publishedTime: meta.updated_at, modifiedTime: meta.updated_at },
  });
}

export default async function LearnContentDetailPage({ params }: Props) {
  const { content, slug } = await params;
  const lesson = readLesson(
    decodeURIComponent(content),
    decodeURIComponent(slug),
  );
  return (
    <Container data-aos='fade-up' className='mb-10'>
      <BackButton url={`/learn/${content}`} />
      <ContentDetailHeader {...lesson.frontMatter} />
      <ContentDetail
        content={lesson.content}
        frontMatter={lesson.frontMatter}
      />
    </Container>
  );
}
