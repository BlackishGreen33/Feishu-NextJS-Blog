'use client';

import { ReactNode, useEffect, useState } from 'react';
import dynamic from 'next/dynamic';
import { useTheme } from 'next-themes';
import clsx from 'clsx';

import useHasMounted from '@/common/hooks/use-has-mounted';
import { GuestbookButton } from '@/features/guestbook';
import { useLocalePathname } from '@/i18n';

import HeaderTop from './header-top';
import Sidebar from './sidebar/sidebar';

const NowPlayingDock = dynamic(
  () => import('@/features/now-playing').then((mod) => mod.NowPlayingDock),
  { ssr: false },
);

interface SiteLayoutProps {
  children: ReactNode;
}

const SiteLayout = ({ children }: SiteLayoutProps) => {
  const { resolvedTheme } = useTheme();
  const hasMounted = useHasMounted();
  const [shouldRenderNowPlaying, setShouldRenderNowPlaying] = useState(false);

  const isDarkTheme =
    hasMounted && (resolvedTheme === 'dark' || resolvedTheme === 'system');

  const pathname = useLocalePathname();
  const pageName = pathname.split('/')[1];

  const isFullPageHeader =
    pageName === 'playground' ||
    pageName === 'blog' ||
    pathname.startsWith('/learn/');
  const showGuestbookButton = pageName !== 'guestbook';

  useEffect(() => {
    if (typeof window === 'undefined') {
      return;
    }

    const idleCallback = window.requestIdleCallback?.(
      () => setShouldRenderNowPlaying(true),
      { timeout: 1500 },
    );
    const timeoutId = window.setTimeout(() => {
      setShouldRenderNowPlaying(true);
    }, 1800);

    return () => {
      if (idleCallback) {
        window.cancelIdleCallback?.(idleCallback);
      }

      window.clearTimeout(timeoutId);
    };
  }, []);

  return (
    <>
      <div
        className={clsx(
          'mx-auto max-w-6xl',
          isDarkTheme ? 'dark:text-darkText' : '',
        )}
      >
        {isFullPageHeader ? (
          <div className='flex flex-col xl:pb-8'>
            <HeaderTop />
            <main className='transition-all duration-300'>{children}</main>
          </div>
        ) : (
          <div className='flex flex-col lg:flex-row lg:gap-2 lg:py-4 xl:pb-8'>
            <header className='lg:w-1/5'>
              <Sidebar />
            </header>
            <main className='max-w-228.75 transition-all duration-300 lg:w-4/5'>
              {children}
            </main>
          </div>
        )}
      </div>
      {showGuestbookButton && <GuestbookButton />}
      {shouldRenderNowPlaying ? <NowPlayingDock /> : null}
    </>
  );
};

export default SiteLayout;
