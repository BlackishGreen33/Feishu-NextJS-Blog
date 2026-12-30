import Skeleton from 'react-loading-skeleton';

import Card from '@/common/components/card';
import SkeletonLoader from '@/common/components/skeleton-loader';

const BlogCardSkeleton = () => {
  return (
    <SkeletonLoader>
      <Card className='min-w-[326px]'>
        <Skeleton
          height={398}
          containerClassName='flex'
          className='!rounded-xl'
        />
      </Card>
    </SkeletonLoader>
  );
};

export default BlogCardSkeleton;
