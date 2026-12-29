import { NextPage } from 'next';

import Container from '@/common/components/elements/Container';
import { NextSeo } from '@/common/components/elements/NextSeo';
import { useSiteConfig } from '@/common/config/site';
import { useI18n } from '@/i18n';
import BlogListNew from '@/modules/blog';

const BlogPage: NextPage = () => {
  const { messages } = useI18n();
  const site = useSiteConfig();
  const pageTitle = messages.pages.blogTitle;

  return (
    <>
      <NextSeo title={`${pageTitle} - ${site.name}`} />
      <Container className='xl:!-mt-5' data-aos='fade-up'>
        <BlogListNew />
      </Container>
    </>
  );
};

export default BlogPage;
