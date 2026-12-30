'use client';

import Breakline from '@/common/components/breakline';

import BlogPreview from './blog-preview';
import Introduction from './introduction';
import Services from './services';
import SkillsSection from './skills-section';

const Home = () => {
  return (
    <>
      <Introduction />
      <Breakline className='mt-8 mb-7' />
      <BlogPreview />
      <Breakline className='my-8' />
      <SkillsSection />
      <Breakline className='my-8' />
      <Services />
    </>
  );
};

export default Home;
