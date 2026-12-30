import Container from '@/common/components/container';
import PageHeading from '@/common/components/page-heading';
import { getPageMetadata } from '@/common/config/seo';
import { Learn, LEARN_CONTENTS } from '@/features/learn';
import { getMessages } from '@/i18n/messages';

export async function generateMetadata({
  params,
}: PageProps<'/[locale]/learn'>) {
  const { locale } = await params;
  const messages = getMessages(locale);
  return getPageMetadata(locale, '/learn', {
    title: messages.pages.learnTitle,
    description: messages.pages.learnDescription,
  });
}

export default async function LearnPage({
  params,
}: PageProps<'/[locale]/learn'>) {
  const messages = getMessages((await params).locale);

  return (
    <Container data-aos='fade-up'>
      <PageHeading
        title={messages.pages.learnTitle}
        description={messages.pages.learnDescription}
      />
      <Learn contents={LEARN_CONTENTS.filter((content) => content.is_show)} />
    </Container>
  );
}
