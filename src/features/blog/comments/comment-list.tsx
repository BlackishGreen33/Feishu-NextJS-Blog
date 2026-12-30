import useSWR from 'swr';

import EmptyState from '@/common/components/empty-state';
import Loading from '@/common/components/loading';
import { fetchValidated } from '@/common/lib/fetcher';

import CommentItem from './comment-item';
import { commentResponseSchema } from './comment-schema';

type CommentListProps = {
  id: number;
  totalComments: number;
};

const CommentList = ({ id, totalComments }: CommentListProps) => {
  const { data, isLoading } = useSWR(
    `/api/comments?post_id=${id}`,
    (url: string) => fetchValidated(url, commentResponseSchema.parse),
  );

  const commentsData = data?.status ? data.data : [];

  if (isLoading) return <Loading />;

  return (
    <section className='space-y-5 pt-4 pb-6'>
      {totalComments >= 1 ? (
        <>
          <div className='pb-5 text-xl font-semibold'>
            {totalComments} Comment{totalComments > 1 && 's'}
          </div>
          {commentsData?.map((comment) => (
            <CommentItem key={comment?.id_code} {...comment} />
          ))}
        </>
      ) : (
        <EmptyState message='No Comment.' />
      )}
    </section>
  );
};

export default CommentList;
