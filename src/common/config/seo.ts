import type { Metadata } from 'next';

import { getLocalePath, LOCALES, normalizeLocale } from '@/i18n/locales';
import type { AppLocale } from '@/i18n/message-types';
import { getMessages } from '@/i18n/messages';

import { SITE_PROFILE_HANDLE, SITE_PROFILE_IMAGE, SITE_URL } from './site';

const OG_LOCALE: Record<AppLocale, string> = {
  'zh-TW': 'zh_TW',
  'zh-CN': 'zh_CN',
  en: 'en_US',
};

export const getCanonicalUrl = (path: string, locale: AppLocale) =>
  SITE_URL + getLocalePath(path, locale);

export const getLanguageAlternates = (path: string) =>
  Object.fromEntries(
    LOCALES.map((locale) => [locale, getCanonicalUrl(path, locale)]),
  );

interface PageInfo {
  title: string;
  description?: string;
  image?: string;
  article?: { publishedTime: string; modifiedTime: string };
}

export function getPageMetadata(
  language: string,
  path: string,
  info: PageInfo,
): Metadata {
  const locale = normalizeLocale(language);
  const { site } = getMessages(locale);
  const title = `${info.title} - ${site.name}`;
  const description = info.description ?? site.description;
  const canonical = getCanonicalUrl(path, locale);
  const images = info.image
    ? [info.image]
    : [
        { url: SITE_PROFILE_IMAGE, alt: site.name, width: 800, height: 600 },
        { url: SITE_PROFILE_IMAGE, alt: site.name, width: 1200, height: 630 },
      ];
  return {
    title,
    description,
    robots: 'index,follow',
    alternates: { canonical, languages: getLanguageAlternates(path) },
    openGraph: {
      title,
      description,
      url: canonical,
      images,
      locale: OG_LOCALE[locale],
      siteName: site.name,
      ...(info.article
        ? { type: 'article', ...info.article, authors: [site.name] }
        : { type: 'website' }),
    },
    twitter: {
      card: 'summary_large_image',
      creator: SITE_PROFILE_HANDLE,
      site: SITE_PROFILE_HANDLE,
    },
  };
}
