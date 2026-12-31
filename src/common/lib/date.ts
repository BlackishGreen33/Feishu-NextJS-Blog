import { format, parseISO } from 'date-fns';
import { enUS, zhCN, zhTW } from 'date-fns/locale';
import { toZonedTime } from 'date-fns-tz';

import { normalizeLocale } from '@/i18n/locales';

const DATE_FORMATS = {
  'zh-TW': 'yyyy 年 MM 月 dd 日',
  'zh-CN': 'yyyy 年 MM 月 dd 日',
  en: 'MMM d, yyyy',
} as const;

const MONTH_YEAR_FORMATS = {
  'zh-TW': 'yyyy 年 MM 月',
  'zh-CN': 'yyyy 年 MM 月',
  en: 'MMM yyyy',
} as const;

export const getDateFnsLocale = (locale?: string) => {
  const normalizedLocale = normalizeLocale(locale);

  return {
    'zh-TW': zhTW,
    'zh-CN': zhCN,
    en: enUS,
  }[normalizedLocale];
};

export const formatDate = (date: string, type?: string, locale?: string) => {
  if (!date) {
    return '';
  }

  const normalizedLocale = normalizeLocale(locale);
  const formattedDate = format(
    toZonedTime(parseISO(date), 'Asia/Shanghai'),
    type || DATE_FORMATS[normalizedLocale],
    { locale: getDateFnsLocale(normalizedLocale) },
  );
  return formattedDate;
};

export const formatMonthYear = (date: string, locale?: string) => {
  if (!date) {
    return '';
  }

  const normalizedLocale = normalizeLocale(locale);

  return format(parseISO(date), MONTH_YEAR_FORMATS[normalizedLocale], {
    locale: getDateFnsLocale(normalizedLocale),
  });
};
