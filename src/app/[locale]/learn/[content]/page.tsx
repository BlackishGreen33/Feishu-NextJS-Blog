import { notFound } from 'next/navigation';

import BackButton from '@/common/components/back-button';
import Container from '@/common/components/container';
import PageHeading from '@/common/components/page-heading';
import { getPageMetadata } from '@/common/config/seo';
import { ContentList, LEARN_CONTENTS } from '@/features/learn';
import { getMessages } from '@/i18n/messages';
import { loadMdxFiles } from '@/server/mdx';

type Props = PageProps<'/[locale]/learn/[content]'>;

export const dynamicParams = false;
export const generateStaticParams = () =>
  LEARN_CONTENTS.map(({ slug }) => ({ content: slug }));

const findCategory = (slug: string) =>
  LEARN_CONTENTS.find((item) => item.slug === slug) ?? notFound();

export async function generateMetadata({ params }: Props) {
  const { locale, content } = await params;
  const category = findCategory(content);
  return getPageMetadata(locale, `/learn/${category.slug}`, {
    title: `${getMessages(locale).pages.learnTitle} ${category.title}`,
    description: category.description,
    image: category.image,
  });
}

export default async function LearnContentPage({ params }: Props) {
  const category = findCategory(decodeURIComponent((await params).content));
  const lessons = loadMdxFiles(category.slug).sort(
    (a, b) => a.frontMatter.id - b.frontMatter.id,
  );
  return (
    <Container data-aos='fade-up'>
      <BackButton url='/learn' />
      <PageHeading title={category.title} description={category.description} />
      <ContentList
        sortedSubContents={lessons}
        content={category}
        title={category.title}
      />
    </Container>
  );
}
