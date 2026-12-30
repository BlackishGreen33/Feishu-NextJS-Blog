'use client';

import Link from 'next/link';
import type { ComponentProps } from 'react';

import { useI18n } from './index';
import { getLocalePath } from './locales';

export default function LocaleLink({
  href,
  ...props
}: ComponentProps<typeof Link>) {
  const { locale } = useI18n();
  const pathname = typeof href === 'string' ? href : href.pathname;
  if (!pathname?.startsWith('/') || pathname.startsWith('//'))
    return <Link href={href} {...props} />;
  const localized = getLocalePath(pathname, locale);
  return (
    <Link
      href={
        typeof href === 'string' ? localized : { ...href, pathname: localized }
      }
      {...props}
    />
  );
}
