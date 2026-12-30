import Container from '@/common/components/container';
import PageHeading from '@/common/components/page-heading';
import { getPageMetadata } from '@/common/config/seo';
import { About } from '@/features/about';
import { getMessages } from '@/i18n/messages';

export async function generateMetadata({
  params,
}: PageProps<'/[locale]/about'>) {
  const { locale } = await params;
  const messages = getMessages(locale);
  return getPageMetadata(locale, '/about', {
    title: messages.pages.aboutTitle,
    description: messages.site.aboutPageDescription,
  });
}

export default async function AboutPage({
  params,
}: PageProps<'/[locale]/about'>) {
  const messages = getMessages((await params).locale);

  return (
    <Container data-aos='fade-up'>
      <PageHeading
        title={messages.pages.aboutTitle}
        description={messages.site.aboutPageDescription}
      />
      <About />
    </Container>
  );
}
