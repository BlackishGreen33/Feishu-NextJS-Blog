'use client';

import { useParams, usePathname } from 'next/navigation';

import {
  DEFAULT_LOCALE,
  LOCALES,
  normalizeLocale,
  stripLocale,
} from './locales';
import { getMessages } from './messages';

export { normalizeLocale } from './locales';
export type { AppLocale, Messages } from './message-types';
export { getMessages } from './messages';

export const useI18n = () => {
  const locale = normalizeLocale(useParams<{ locale: string }>().locale);
  return {
    locale,
    defaultLocale: DEFAULT_LOCALE,
    locales: LOCALES,
    messages: getMessages(locale),
  };
};

export const useLocalePathname = () => stripLocale(usePathname());
