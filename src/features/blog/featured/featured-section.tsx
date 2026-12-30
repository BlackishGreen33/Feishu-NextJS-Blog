import React, { useMemo } from 'react';
import useSWR from 'swr';

import { ArticleSummary } from '@/common/contracts/blog';

import BlogFeaturedHero from './featured-hero';
import BlogFeaturedHeroSkeleton from './featured-hero-skeleton';
import { fetchArticles } from '../blog-api';

const BlogFeaturedSection = () => {
  const { data, isLoading } = useSWR(
    `/api/blog?page=1&per_page=4&featured=true`,
    fetchArticles,
    {
      revalidateOnFocus: false,
      refreshInterval: 0,
    },
  );

  const featuredData: ArticleSummary[] = useMemo(() => {
    return data?.status ? data.data.posts : [];
  }, [data]);

  return (
    <>
      {!isLoading ? (
        <BlogFeaturedHero data={featuredData} />
      ) : (
        <BlogFeaturedHeroSkeleton />
      )}
    </>
  );
};

export default BlogFeaturedSection;
