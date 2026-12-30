import enMessages from './en';
import { normalizeLocale } from './locales';
import type { AppLocale, Messages } from './message-types';
import zhCNMessages from './zh-cn';
import zhTWMessages from './zh-tw';

export { DEFAULT_LOCALE, LOCALES } from './locales';

export const MESSAGES: Record<AppLocale, Messages> = {
  'zh-TW': zhTWMessages,
  'zh-CN': zhCNMessages,
  en: enMessages,
};

export const getMessages = (locale?: string): Messages =>
  MESSAGES[normalizeLocale(locale)];
