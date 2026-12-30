'use client';

import { Suspense, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { motion } from 'framer-motion';
import useSWR from 'swr';
import { useDebounceValue } from 'usehooks-ts';

import EmptyState from '@/common/components/empty-state';
import { ArticleListResponse, ArticleSummary } from '@/common/contracts/blog';
import { useI18n } from '@/i18n';
import { getLocalePath } from '@/i18n/locales';

import { fetchArticles } from './blog-api';
import BlogCard from './blog-card';
import BlogCardSkeleton from './blog-card-skeleton';
import BlogFeaturedSection from './featured/featured-section';
import Pagination from './pagination';
import SearchBar from './search-bar';

const BlogList = () => (
  <Suspense fallback={<ArticleList page={1} activeTag='' />}>
    <FilteredList />
  </Suspense>
);

const FilteredList = () => {
  const query = useSearchParams();
  const value = Number(query.getAll('page'));
  const page = Number.isInteger(value) && value >= 1 ? value : 1;
  return <ArticleList page={page} activeTag={query.get('tag') || ''} />;
};

const ArticleList = ({
  page,
  activeTag,
}: {
  page: number;
  activeTag: string;
}) => {
  const { messages, locale } = useI18n();
  const [searchTerm, setSearchTerm] = useState('');
  const [debouncedSearchTerm] = useDebounceValue(searchTerm, 500);

  const requestParams = new URLSearchParams({
    page: String(page),
    per_page: '6',
  });
  if (debouncedSearchTerm) {
    requestParams.set('search', debouncedSearchTerm);
  }
  if (activeTag) {
    requestParams.set('tag', activeTag);
  }

  const { data, error, mutate, isValidating } = useSWR<
    ArticleListResponse,
    Error
  >(`/api/blog?${requestParams.toString()}`, fetchArticles, {
    revalidateOnFocus: false,
    refreshInterval: 0,
  });

  const {
    posts: blogData = [],
    total_pages: totalPages = 1,
    total_posts = 0,
  } = (data?.status ? data.data : undefined) || {};

  const updateQuery = (nextPage: number, search: string) => {
    const query = new URLSearchParams({ page: String(nextPage) });
    if (search) query.set('search', search);
    if (activeTag) query.set('tag', activeTag);
    window.history.pushState(
      null,
      '',
      getLocalePath('/blog', locale) + '?' + query.toString(),
    );
  };

  const handlePageChange = async (newPage: number) => {
    await mutate();
    updateQuery(newPage, debouncedSearchTerm);
  };

  const handleSearch = (event: React.ChangeEvent<HTMLInputElement>) => {
    setSearchTerm(event.target.value);
    updateQuery(1, event.target.value);
  };

  const handleClearSearch = () => {
    setSearchTerm('');
    updateQuery(1, '');
  };

  const renderEmptyState = () =>
    !isValidating &&
    (!data?.status || blogData.length === 0) && (
      <EmptyState
        message={
          error ? messages.blog.loadingFailed : messages.blog.noMatchingPosts
        }
      />
    );

  return (
    <div className='space-y-10'>
      {!activeTag && <BlogFeaturedSection />}

      <div className='space-y-5'>
        <div className='mb-6 flex flex-col items-center justify-between gap-3 sm:flex-row'>
          <div className='flex items-center gap-2 px-1 text-xl font-medium'>
            {activeTag ? (
              <div>
                <span className='mr-2 text-neutral-600 dark:text-neutral-400'>
                  {messages.blog.tags}
                </span>
                <span>{`#${activeTag}`}</span>
              </div>
            ) : searchTerm ? (
              <div>
                <span className='mr-2 text-neutral-600 dark:text-neutral-400'>
                  {messages.blog.searchKeyword}
                </span>
                <span className='italic'>{searchTerm}</span>
              </div>
            ) : (
              <h4 className='text-neutral-800 dark:text-neutral-200'>
                {messages.blog.latestArticles}
              </h4>
            )}
            <span className='rounded-full bg-neutral-300 px-2 py-1 text-xs text-neutral-900 dark:bg-neutral-700 dark:text-neutral-50'>
              {total_posts}
            </span>
          </div>
          <SearchBar
            searchTerm={searchTerm}
            onSearchChange={handleSearch}
            onClearSearch={handleClearSearch}
          />
        </div>

        <div className='grid grid-cols-1 gap-5 sm:grid-cols-2 xl:grid-cols-3'>
          {!isValidating ? (
            <>
              {blogData.map((item: ArticleSummary, index: number) => (
                <motion.div
                  key={item.id}
                  initial={{ opacity: 0, scale: 0.8 }}
                  animate={{ opacity: 1, scale: 1 }}
                  transition={{ duration: 0.3, delay: index * 0.1 }}
                >
                  <BlogCard {...item} priority={index < 3} />
                </motion.div>
              ))}
            </>
          ) : (
            <>
              {new Array(3).fill(0).map((_, index) => (
                <BlogCardSkeleton key={index} />
              ))}
            </>
          )}
        </div>

        {!isValidating && data?.status && (
          <Pagination
            totalPages={totalPages}
            currentPage={page}
            onPageChange={(nextPage) => {
              void handlePageChange(nextPage);
            }}
          />
        )}

        {renderEmptyState()}
      </div>
    </div>
  );
};

export default BlogList;
