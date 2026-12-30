import Container from '@/common/components/container';
import PageHeading from '@/common/components/page-heading';
import { getPageMetadata } from '@/common/config/seo';
import { Contact } from '@/features/contact';
import { getMessages } from '@/i18n/messages';

export async function generateMetadata({
  params,
}: PageProps<'/[locale]/contact'>) {
  const { locale } = await params;
  const messages = getMessages(locale);
  return getPageMetadata(locale, '/contact', {
    title: messages.pages.contactTitle,
    description: messages.site.contactPageDescription,
  });
}

export default async function ContactPage({
  params,
}: PageProps<'/[locale]/contact'>) {
  const messages = getMessages((await params).locale);

  return (
    <Container data-aos='fade-up'>
      <PageHeading
        title={messages.pages.contactTitle}
        description={messages.site.contactPageDescription}
      />
      <Contact />
    </Container>
  );
}
