import { execFileSync } from 'node:child_process';
import { existsSync, readdirSync, writeFileSync } from 'node:fs';
import { z } from 'zod';

import {
  articleIndexSchema,
  articleSchema,
  articleSearchIndexSchema,
} from '../src/common/contracts/blog';
import { blogSyncStateSchema } from '../src/common/contracts/blog-sync';
import { DEFAULT_LOCALE, LOCALES, MESSAGES } from '../src/i18n/messages';
import { loadMdxFiles } from '../src/server/mdx';

const locales = Object.fromEntries(
  LOCALES.map((locale) => {
    const {
      site,
      pages,
      nav,
      blog,
      dashboard,
      locale: language,
    } = MESSAGES[locale];
    return [
      locale,
      {
        name: site.name,
        title: site.title,
        description: site.description,
        language: language.options[locale].label,
        pages: {
          '/': [nav.home, site.description],
          '/about': [pages.aboutTitle, site.aboutPageDescription],
          '/contact': [pages.contactTitle, site.contactPageDescription],
          '/blog': [pages.blogTitle, blog.latestArticles],
          '/dashboard': [pages.dashboardTitle, dashboard.pageDescription],
          '/guestbook': [pages.guestbookTitle, pages.guestbookDescription],
          '/learn': [pages.learnTitle, pages.learnDescription],
          '/projects': [pages.projectsTitle, pages.projectsDescription],
          '/playground': [pages.playgroundTitle, site.navGroupLabels.apps],
        },
      },
    ];
  }),
);

writeFileSync(
  'internal/ai/site.json',
  JSON.stringify({ defaultLocale: DEFAULT_LOCALE, locales }),
);

const directory = 'src/contents/learn';
const lessons = Object.fromEntries(
  (existsSync(directory) ? readdirSync(directory, { withFileTypes: true }) : [])
    .filter((entry) => entry.isDirectory())
    .map(({ name }) => [
      name,
      loadMdxFiles(name).map(({ frontMatter, slug }) => ({
        id: frontMatter.id,
        parent_slug: name,
        slug,
        title: frontMatter.title,
      })),
    ]),
);
writeFileSync('internal/learn/lessons.json', JSON.stringify(lessons));

// Both runtimes validate persisted data against the same schemas.
writeFileSync(
  'internal/blog/schemas.json',
  JSON.stringify({
    'index.json': z.toJSONSchema(articleIndexSchema),
    'article.json': z.toJSONSchema(articleSchema),
    'search-index.json': z.toJSONSchema(articleSearchIndexSchema),
    'sync-state.json': z.toJSONSchema(blogSyncStateSchema),
  }),
);

// Turbopack compiles Go handlers with dependency downloads disabled.
execFileSync('go', ['mod', 'download'], { stdio: 'inherit' });
