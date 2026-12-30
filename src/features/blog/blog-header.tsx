import { useEffect, useState } from 'react';
import { motion } from 'framer-motion';
import { FaRegEye as ViewIcon } from 'react-icons/fa';

import { formatDate } from '@/common/lib/date';
import { useI18n } from '@/i18n';

interface BlogHeaderProps {
  title: string;
  reading_time_minutes?: number;
  published_at?: string;
  updated_at?: string;
}

const BlogHeader = ({
  title,
  published_at,
  updated_at,
  reading_time_minutes,
}: BlogHeaderProps) => {
  const { locale, messages } = useI18n();
  const [isScrolled, setIsScrolled] = useState(false);

  useEffect(() => {
    const handleScroll = () => {
      const scrollTop =
        window.pageYOffset || document.documentElement.scrollTop;
      setIsScrolled(scrollTop > 250);
    };

    window.addEventListener('scroll', handleScroll);

    return () => {
      window.removeEventListener('scroll', handleScroll);
    };
  }, []);

  const transition = { duration: 0.3, ease: 'easeInOut' as const };
  const titleVariants = {
    initial: { opacity: 0, y: -20 },
    animate: { opacity: 1, y: 0 },
  };

  return (
    <>
      {!isScrolled ? (
        <motion.h1
          className='text-2xl font-semibold'
          initial='initial'
          animate='animate'
          variants={titleVariants}
          transition={transition}
        >
          {title}
        </motion.h1>
      ) : (
        <motion.div
          className='shadow-bottom bg-light dark:bg-dark top-0 z-10 border-b border-neutral-300 py-6 backdrop-blur lg:sticky dark:border-neutral-600'
          initial='initial'
          animate='animate'
          variants={titleVariants}
          transition={transition}
        >
          <h1 className='text-lg font-semibold lg:text-xl'>{title}</h1>
        </motion.div>
      )}
      <div className='mb-6 flex flex-col justify-between gap-2 border-b border-dashed border-neutral-600 pt-5 pb-6 text-[14px] text-neutral-600 sm:flex-row dark:text-neutral-400'>
        <div>
          {messages.blog.publishedAt}
          <span className='px-1 font-medium'>
            {published_at ? formatDate(published_at, undefined, locale) : ''}
          </span>
        </div>

        <div className='flex items-center gap-5'>
          {updated_at && (
            <div className='flex items-center gap-1 font-medium'>
              <ViewIcon size={16} />
              <div className='ml-0.5 flex gap-1'>
                <span>{messages.blog.updatedAt}</span>
                <span>{formatDate(updated_at, undefined, locale)}</span>
              </div>
            </div>
          )}
          <div className='flex items-center gap-1 font-medium'>
            <div className='ml-0.5 flex gap-1'>
              <span>{reading_time_minutes}</span>
              <span>{messages.blog.minutesRead}</span>
            </div>
          </div>
        </div>
      </div>
    </>
  );
};

export default BlogHeader;
