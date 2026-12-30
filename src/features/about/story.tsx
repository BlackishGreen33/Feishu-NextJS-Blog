import { useI18n } from '@/i18n';

const Story = () => {
  const { messages } = useI18n();

  return (
    <div className='space-y-4'>
      <section
        className='space-y-4 leading-[1.8] text-neutral-800 md:leading-loose dark:text-neutral-300'
        dangerouslySetInnerHTML={{ __html: messages.about.storyHtml }}
      />
    </div>
  );
};

export default Story;
