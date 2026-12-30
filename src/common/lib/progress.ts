let loading: Promise<typeof import('nprogress')> | undefined;

export function startProgress() {
  loading ??= import('nprogress').then((mod) => mod.default);
  void loading.then((bar) => {
    bar.configure({
      easing: 'ease',
      minimum: 0.3,
      showSpinner: false,
      speed: 500,
    });
    bar.start();
  });
}

export function finishProgress() {
  void loading?.then((bar) => bar.done());
}
