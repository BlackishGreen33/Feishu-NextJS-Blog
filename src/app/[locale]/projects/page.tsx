import Container from '@/common/components/container';
import PageHeading from '@/common/components/page-heading';
import { getPageMetadata } from '@/common/config/seo';
import { Projects } from '@/features/projects';
import { getMessages } from '@/i18n/messages';
import { getProjectsFromFirebase } from '@/server/firebase-db';

export const revalidate = 60;
export const dynamic = 'force-static';

export async function generateMetadata({
  params,
}: PageProps<'/[locale]/projects'>) {
  const { locale } = await params;
  const messages = getMessages(locale);
  return getPageMetadata(locale, '/projects', {
    title: messages.pages.projectsTitle,
    description: messages.pages.projectsDescription,
  });
}

export default async function ProjectsPage({
  params,
}: PageProps<'/[locale]/projects'>) {
  const messages = getMessages((await params).locale);
  const projects = await getProjectsFromFirebase().catch(() => []);
  return (
    <Container data-aos='fade-up'>
      <PageHeading
        title={messages.pages.projectsTitle}
        description={messages.pages.projectsDescription}
      />
      <Projects projects={projects} />
    </Container>
  );
}
