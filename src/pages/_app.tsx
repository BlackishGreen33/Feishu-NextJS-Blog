import type { AppProps } from 'next/app';
import Head from 'next/head';
import { useRouter } from 'next/router';
import { generateDefaultSeo } from 'next-seo/pages';
import { ThemeProvider } from 'next-themes';

import 'aos/dist/aos.css';
import '@/common/styles/globals.css';

import ProgressBar from '@/common/components/elements/ProgressBar';
import Layout from '@/common/components/layouts';
import AosRuntime from '@/common/components/runtime/AosRuntime';
import { getDefaultSeo } from '@/common/config/seo';
import { CommandPaletteProvider } from '@/common/context/CommandPaletteContext';

const App = ({ Component, pageProps }: AppProps) => {
  const router = useRouter();

  const defaultSeo = getDefaultSeo(router.locale, router.asPath);

  return (
    <>
      <Head>{generateDefaultSeo(defaultSeo)}</Head>
      <ThemeProvider attribute='class' defaultTheme='dark'>
        <CommandPaletteProvider>
          <Layout>
            <AosRuntime />
            <ProgressBar />
            <Component {...pageProps} />
          </Layout>
        </CommandPaletteProvider>
      </ThemeProvider>
    </>
  );
};

export default App;
