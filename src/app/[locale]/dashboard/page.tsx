import { SWRConfig } from 'swr';

import Container from '@/common/components/container';
import PageHeading from '@/common/components/page-heading';
import { getPageMetadata } from '@/common/config/seo';
import { Dashboard } from '@/features/dashboard';
import { getMessages } from '@/i18n/messages';
import { getGithubUser } from '@/server/github';

export const revalidate = 60;

export async function generateMetadata({
  params,
}: PageProps<'/[locale]/dashboard'>) {
  const { locale } = await params;
  const messages = getMessages(locale);
  return getPageMetadata(locale, '/dashboard', {
    title: messages.pages.dashboardTitle,
    description: messages.dashboard.pageDescription,
  });
}

export default async function DashboardPage({
  params,
}: PageProps<'/[locale]/dashboard'>) {
  const messages = getMessages((await params).locale);
  const fallback = await getGithubUser('personal')
    .then(({ data }) => ({ '/api/github?type=personal': data ?? null }))
    .catch(() => ({}));
  return (
    <SWRConfig value={{ fallback }}>
      <Container data-aos='fade-up'>
        <PageHeading
          title={messages.pages.dashboardTitle}
          description={messages.dashboard.pageDescription}
        />
        <Dashboard />
      </Container>
    </SWRConfig>
  );
}
