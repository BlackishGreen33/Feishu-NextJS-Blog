'use client';

import { useEffect, useRef } from 'react';
import { usePathname } from 'next/navigation';

type AosModule = {
  init: (options: { delay: number; duration: number }) => void;
  refreshHard: () => void;
};

const AosRuntime = () => {
  const pathname = usePathname();
  const aosRef = useRef<AosModule | null>(null);

  useEffect(() => {
    const syncAos = async () => {
      if (typeof document === 'undefined') {
        return;
      }

      const hasAosTarget = Boolean(document.querySelector('[data-aos]'));

      if (!hasAosTarget) {
        return;
      }

      if (!aosRef.current) {
        const aosImport = await import('aos');
        const aosModule = (
          'default' in aosImport ? aosImport.default : aosImport
        ) as AosModule;

        aosModule.init({
          delay: 50,
          duration: 800,
        });

        aosRef.current = aosModule;
        return;
      }

      aosRef.current.refreshHard();
    };

    const frame = window.requestAnimationFrame(() => {
      void syncAos();
    });

    return () => window.cancelAnimationFrame(frame);
  }, [pathname]);

  return null;
};

export default AosRuntime;
