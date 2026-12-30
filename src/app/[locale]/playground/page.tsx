import Container from '@/common/components/container';
import { getPageMetadata } from '@/common/config/seo';
import { Playground } from '@/features/playground';
import { getMessages } from '@/i18n/messages';

export async function generateMetadata({
  params,
}: PageProps<'/[locale]/playground'>) {
  const { locale } = await params;
  const messages = getMessages(locale);
  return getPageMetadata(locale, '/playground', {
    title: messages.pages.playgroundTitle,
  });
}

export default function PlaygroundPage() {
  return (
    <Container className='!mt-0 pt-20 md:pt-0' data-aos='fade-up'>
      <Playground id='playground' isHeading />
    </Container>
  );
}
