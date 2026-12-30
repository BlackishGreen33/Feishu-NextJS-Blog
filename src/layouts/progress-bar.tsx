'use client';

import { useEffect } from 'react';
import { usePathname } from 'next/navigation';

import { finishProgress } from '@/common/lib/progress';

export default function ProgressBar() {
  const pathname = usePathname();
  useEffect(() => {
    finishProgress();
  }, [pathname]);
  return null;
}
