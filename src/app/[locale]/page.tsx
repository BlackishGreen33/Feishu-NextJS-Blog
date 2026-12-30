import Container from '@/common/components/container';
import { getPageMetadata } from '@/common/config/seo';
import { Home } from '@/features/home';
import { getMessages } from '@/i18n/messages';

export async function generateMetadata({ params }: PageProps<'/[locale]'>) {
  const { locale } = await params;
  const messages = getMessages(locale);
  return getPageMetadata(locale, '/', { title: messages.site.title });
}

export default function HomePage() {
  return (
    <Container data-aos='fade-up'>
      <Home />
    </Container>
  );
}
