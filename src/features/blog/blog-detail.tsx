'use client';

import GiscusComment from '@/common/components/giscus-comment';
import MDXComponent from '@/common/components/markdown/mdx-component';
import { Article } from '@/common/contracts/blog';
import { useI18n } from '@/i18n';
import Link from '@/i18n/link';

import BlogHeader from './blog-header';
import ArticleTableOfContents from './toc/article-table-of-contents';
import { useArticleToc } from './toc/use-article-toc';

const BlogDetail = ({
  id,
  title,
  publishedAt,
  updatedAt,
  content,
  tags,
  readingTimeMinutes,
}: Article) => {
  const { messages } = useI18n();
  const { headings, activeId, contentRef } = useArticleToc(content);

  return (
    <>
      <BlogHeader
        title={title}
        reading_time_minutes={readingTimeMinutes}
        published_at={publishedAt}
        updated_at={updatedAt}
      />
      <div className='relative'>
        <ArticleTableOfContents headings={headings} activeId={activeId} />
        <div className='min-w-0'>
          <ArticleTableOfContents
            headings={headings}
            activeId={activeId}
            mobile
          />
          <div
            ref={contentRef}
            className='article-content space-y-6 leading-[1.8] dark:text-neutral-300'
          >
            {content && (
              <MDXComponent withHeadingAnchors>{content}</MDXComponent>
            )}
          </div>
          {tags?.length >= 1 && (
            <nav
              aria-label={messages.blog.tags}
              className='my-10 flex flex-wrap gap-2'
            >
              {tags.map((tag) => (
                <Link
                  key={tag.slug}
                  href={{ pathname: '/blog', query: { tag: tag.slug } }}
                  className='rounded-full bg-neutral-200 px-4 py-1 text-[14px] font-medium text-neutral-600 transition-colors hover:bg-neutral-300 hover:text-neutral-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-neutral-500 dark:bg-neutral-700 dark:text-neutral-200 dark:hover:bg-neutral-600 dark:hover:text-white'
                >
                  {`#${tag.name}`}
                </Link>
              ))}
            </nav>
          )}
          <section
            id='comments'
            aria-label={messages.blog.comments}
            className='mt-10'
          >
            <GiscusComment discussionTerm={`blog:${id}`} isEnableReaction />
          </section>
        </div>
      </div>
    </>
  );
};

export default BlogDetail;
