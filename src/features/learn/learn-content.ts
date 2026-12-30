import type {
  ChapterGroupProps,
  ContentProps,
  MdxFileContentProps,
} from '@/common/contracts/learn';

export const LEARN_CONTENTS: ContentProps[] = [];

export const groupContentByChapter = (
  contents: MdxFileContentProps[],
): Record<string, ChapterGroupProps> => {
  return contents.reduce(
    (acc, content) => {
      const { frontMatter } = content;

      const chapter_id = frontMatter.chapter_id ?? 0;
      const chapter_title = frontMatter.chapter_title || 'ungrouped';

      if (!acc[chapter_id]) {
        acc[chapter_id] = {
          chapter_id,
          chapter_title,
          contents: [],
        };
      }

      acc[chapter_id].contents.push(content);

      return acc;
    },
    {} as Record<string, ChapterGroupProps>,
  );
};
