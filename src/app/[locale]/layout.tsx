import type { Metadata, Viewport } from 'next';
import { notFound } from 'next/navigation';
import { ThemeProvider } from 'next-themes';

import 'aos/dist/aos.css';
import '@/common/styles/globals.css';

import { SITE_URL } from '@/common/config/site';
import { CommandPaletteProvider } from '@/features/command-palette';
import { isAppLocale, LOCALES } from '@/i18n/locales';
import { getMessages } from '@/i18n/messages';
import AosRuntime from '@/layouts/aos-runtime';
import ProgressBar from '@/layouts/progress-bar';
import SiteLayout from '@/layouts/site-layout';

const HTML_LANG = { 'zh-TW': 'zh-Hant', 'zh-CN': 'zh-Hans', en: 'en' };

export async function generateMetadata({
  params,
}: LayoutProps<'/[locale]'>): Promise<Metadata> {
  const { site } = getMessages((await params).locale);
  return {
    title: site.title,
    description: site.description,
    metadataBase: new URL(SITE_URL),
    icons: {
      apple: [{ url: '/favicon/apple-touch-icon.png', sizes: '180x180' }],
      icon: [
        {
          url: '/favicon/favicon-32x32.png',
          type: 'image/png',
          sizes: '32x32',
        },
        {
          url: '/favicon/favicon-16x16.png',
          type: 'image/png',
          sizes: '16x16',
        },
        { url: '/favicon/favicon.svg', type: 'image/svg+xml', sizes: 'any' },
      ],
    },
    manifest: '/favicon/site.webmanifest',
  };
}

export const viewport: Viewport = { themeColor: '#121212' };

export const generateStaticParams = () => LOCALES.map((locale) => ({ locale }));

export default async function RootLayout({
  children,
  params,
}: LayoutProps<'/[locale]'>) {
  const { locale } = await params;
  if (!isAppLocale(locale)) notFound();
  return (
    <html
      lang={HTML_LANG[locale]}
      data-scroll-behavior='smooth'
      suppressHydrationWarning
    >
      <body>
        <ThemeProvider attribute='class' defaultTheme='dark'>
          <CommandPaletteProvider>
            <SiteLayout>
              <AosRuntime />
              <ProgressBar />
              {children}
            </SiteLayout>
          </CommandPaletteProvider>
        </ThemeProvider>
      </body>
    </html>
  );
}
