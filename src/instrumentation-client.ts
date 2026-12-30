import { startProgress } from '@/common/lib/progress';

export function onRouterTransitionStart(url: string) {
  if (new URL(url, window.location.href).pathname !== window.location.pathname)
    startProgress();
}
