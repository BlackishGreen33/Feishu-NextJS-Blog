import type { NextRequest } from 'next/server';
import { NextResponse } from 'next/server';

import { DEFAULT_LOCALE, pathLocale, stripLocale } from '@/i18n/locales';

const normalizePreferredLocale = (value?: string | null) => {
  const normalized = value?.toLowerCase();
  if (normalized?.startsWith('zh-cn') || normalized?.startsWith('zh-hans'))
    return 'zh-CN';
  if (normalized?.startsWith('en')) return 'en';
  return DEFAULT_LOCALE;
};

const getPreferredLocale = (request: NextRequest) => {
  const localeCookie = request.cookies.get('NEXT_LOCALE')?.value;

  if (localeCookie) {
    return normalizePreferredLocale(localeCookie);
  }

  const acceptLanguage = request.headers.get('accept-language');
  const firstLanguage = acceptLanguage?.split(',')[0];

  return normalizePreferredLocale(firstLanguage);
};

export function proxy(request: NextRequest) {
  const url = request.nextUrl.clone();
  const { pathname } = url;
  const api = pathname.startsWith('/api/');
  const content =
    /^\/(?:(?:blog|projects)\/[^/]+|learn\/[^/]+(?:\/[^/]+)?)$/.test(
      stripLocale(pathname),
    );
  const file = /\.[^/]+$/.test(pathname);

  // Reject malformed escapes before Next.js decodes dynamic route parameters.
  try {
    decodeURI(pathname);
  } catch {
    return api || content
      ? new NextResponse('Bad Request', { status: 400 })
      : new NextResponse('Not Found', { status: 404 });
  }
  if (api || (file && !content)) return NextResponse.next();

  const locale = pathLocale(pathname);
  if (locale) {
    const canonical = '/' + locale + pathname.slice(locale.length + 1);
    if (canonical === pathname) return NextResponse.next();
    url.pathname = canonical;
    return NextResponse.rewrite(url);
  }

  const preferred = file ? DEFAULT_LOCALE : getPreferredLocale(request);
  url.pathname = '/' + preferred + (pathname === '/' ? '' : pathname);
  return preferred === DEFAULT_LOCALE
    ? NextResponse.rewrite(url)
    : NextResponse.redirect(url);
}

export const config = {
  matcher: [
    '/((?!api(?:/|$)|_next(?:/|$)|.*\\.[^/]+$).*)',
    '/((?!_next(?:/|$)).*%.*)',
    '/:section(blog|projects|learn)/:path+',
  ],
};
