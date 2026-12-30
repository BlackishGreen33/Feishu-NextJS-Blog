'use client';

import { useState } from 'react';
import { motion } from 'framer-motion';
import InfiniteScroll from 'react-infinite-scroll-component';

import EmptyState from '@/common/components/empty-state';
import type { ProjectItemProps } from '@/common/contracts/projects';
import { useI18n } from '@/i18n';

import ProjectCard from './project-card';

interface ProjectsComponentProps {
  projects: ProjectItemProps[];
}

const Projects = ({ projects }: ProjectsComponentProps) => {
  const { messages } = useI18n();
  const [visibleProjects, setVisibleProjects] = useState(6);
  const filteredProjects = projects
    .slice(0, visibleProjects)
    .filter((project) => project?.is_show);

  if (filteredProjects.length === 0) {
    return <EmptyState message={messages.projects.noData} />;
  }

  return (
    <InfiniteScroll
      dataLength={filteredProjects.length}
      next={() => setVisibleProjects((count) => count + 2)}
      hasMore={visibleProjects < projects.length}
      loader={<h4>{messages.common.loadingEllipsis}</h4>}
      style={{ overflow: 'hidden' }}
    >
      <div className='grid gap-5 px-1 pt-2 sm:grid-cols-2'>
        {filteredProjects.map((project, index) => (
          <motion.div
            key={index}
            initial={{ opacity: 0, scale: 0.8 }}
            animate={{ opacity: 1, scale: 1 }}
            transition={{ duration: 0.3, delay: index * 0.1 }}
          >
            <ProjectCard {...project} />
          </motion.div>
        ))}
      </div>
    </InfiniteScroll>
  );
};

export default Projects;
