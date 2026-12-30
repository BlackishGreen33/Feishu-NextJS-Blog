import Container from '@/common/components/container';
import { getPageMetadata } from '@/common/config/seo';
import { BlogList } from '@/features/blog';
import { getMessages } from '@/i18n/messages';

export async function generateMetadata({
  params,
}: PageProps<'/[locale]/blog'>) {
  const { locale } = await params;
  const messages = getMessages(locale);
  return getPageMetadata(locale, '/blog', { title: messages.pages.blogTitle });
}

export default function BlogPage() {
  return (
    <Container className='xl:!-mt-5' data-aos='fade-up'>
      <BlogList />
    </Container>
  );
}
