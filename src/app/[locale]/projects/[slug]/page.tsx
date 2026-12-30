import { cache } from 'react';
import { notFound } from 'next/navigation';

import BackButton from '@/common/components/back-button';
import Container from '@/common/components/container';
import PageHeading from '@/common/components/page-heading';
import { getPageMetadata } from '@/common/config/seo';
import { ProjectDetail } from '@/features/projects';
import { getProjectBySlugFromFirebase } from '@/server/firebase-db';

export const dynamic = 'force-dynamic';
type Props = PageProps<'/[locale]/projects/[slug]'>;

const readProject = cache(async (slug: string) => {
  const project = await getProjectBySlugFromFirebase(slug).catch(() => null);
  if (!project) notFound();
  return project;
});

export async function generateMetadata({ params }: Props) {
  const { locale, slug } = await params;
  const project = await readProject(slug);
  return getPageMetadata(locale, `/projects/${project.slug}`, {
    title: project.title,
    description: project.description,
    image: project.image,
    article: {
      publishedTime: project.updated_at,
      modifiedTime: project.updated_at,
    },
  });
}

export default async function ProjectsDetailPage({ params }: Props) {
  const project = await readProject(decodeURIComponent((await params).slug));
  return (
    <Container data-aos='fade-up'>
      <BackButton url='/projects' />
      <PageHeading title={project.title} description={project.description} />
      <ProjectDetail {...project} />
    </Container>
  );
}
