import Container from '@/common/components/container';
import PageHeading from '@/common/components/page-heading';
import { getPageMetadata } from '@/common/config/seo';
import { Guestbook } from '@/features/guestbook';
import { getMessages } from '@/i18n/messages';

export async function generateMetadata({
  params,
}: PageProps<'/[locale]/guestbook'>) {
  const { locale } = await params;
  const messages = getMessages(locale);
  return getPageMetadata(locale, '/guestbook', {
    title: messages.pages.guestbookTitle,
    description: messages.pages.guestbookDescription,
  });
}

export default async function GuestbookPage({
  params,
}: PageProps<'/[locale]/guestbook'>) {
  const messages = getMessages((await params).locale);

  return (
    <Container data-aos='fade-up'>
      <PageHeading
        title={messages.pages.guestbookTitle}
        description={messages.pages.guestbookDescription}
      />
      <Guestbook />
    </Container>
  );
}
