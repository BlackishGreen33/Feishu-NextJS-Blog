import type { AppLocale } from './message-types';

export const LOCALES: AppLocale[] = ['zh-TW', 'zh-CN', 'en'];
export const DEFAULT_LOCALE: AppLocale = 'zh-TW';

export const isAppLocale = (value?: string): value is AppLocale =>
  LOCALES.some((locale) => locale === value);

export const normalizeLocale = (value?: string) =>
  isAppLocale(value) ? value : DEFAULT_LOCALE;

export const pathLocale = (pathname: string) => {
  const prefix = pathname.split('/', 2)[1]?.toLowerCase();
  return LOCALES.find((locale) => locale.toLowerCase() === prefix);
};

export const stripLocale = (pathname: string) => {
  const locale = pathLocale(pathname);
  return locale ? pathname.slice(locale.length + 1) || '/' : pathname;
};

export const getLocalePath = (path: string, language: string) => {
  const locale = normalizeLocale(language);
  const pathname = stripLocale(path);
  if (locale === DEFAULT_LOCALE) return pathname;
  return pathname === '/' ? `/${locale}` : `/${locale}${pathname}`;
};
