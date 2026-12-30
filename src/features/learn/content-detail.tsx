'use client';

import { useParams, useRouter } from 'next/navigation';
import useSWR from 'swr';

import GiscusComment from '@/common/components/giscus-comment';
import {
  contentListSchema,
  SubContentMetaProps,
} from '@/common/contracts/learn';
import { fetchValidated } from '@/common/lib/fetcher';
import { useI18n } from '@/i18n';
import { getLocalePath } from '@/i18n/locales';

import ContentBody from './content-body';
import ContentPlayground from './content-playground';
import NavigationSection from './navigation-section';

interface ContentDetailProps {
  content: string;
  frontMatter: SubContentMetaProps;
}

const ContentDetail = ({ content, frontMatter }: ContentDetailProps) => {
  const router = useRouter();
  const { locale } = useI18n();
  const { content: parentSlug, slug } = useParams<{
    content: string;
    slug: string;
  }>();

  const contentSlug = decodeURIComponent(slug);
  const meta = frontMatter;
  const isShowPlayground = meta?.is_playground ?? false;
  const isShowComment = meta?.is_comment ?? false;
  const initialCode = meta?.initial_code ?? '';

  const { data: resContentData } = useSWR(
    `/api/content?category=${parentSlug}`,
    (url: string) => fetchValidated(url, contentListSchema.parse),
  );

  const contentList = resContentData?.data ?? [];
  const currentId =
    contentList.find((item) => item.slug === contentSlug)?.id ?? 0;
  const previousContent =
    currentId > 0
      ? contentList.find((item) => item.id === currentId - 1)
      : undefined;
  const nextContent =
    currentId < contentList.length - 1
      ? contentList.find((item) => item.id === currentId + 1)
      : undefined;

  const handleNavigation = (step: number) => {
    const targetContent = contentList.find(
      (item) => item.id === currentId + step,
    );

    if (targetContent) {
      const { slug: targetSlug } = targetContent;
      window.scrollTo({ top: 0, behavior: 'smooth' });
      router.push(
        getLocalePath(
          `/learn/${parentSlug}/${encodeURIComponent(targetSlug)}`,
          locale,
        ),
      );
    }
  };

  return (
    <>
      {content && <ContentBody content={content} />}
      <NavigationSection
        currentIndex={currentId}
        totalItems={contentList.length}
        handleNext={() => handleNavigation(1)}
        handlePrevious={() => handleNavigation(-1)}
        previousTitle={previousContent?.title ?? null}
        nextTitle={nextContent?.title ?? null}
      />
      {isShowPlayground && <ContentPlayground initialCode={initialCode} />}
      {isShowComment && (
        <section
          id='comments'
          className='my-10 border-t border-gray-300 dark:border-neutral-700'
        >
          <GiscusComment />
        </section>
      )}
    </>
  );
};

export default ContentDetail;
