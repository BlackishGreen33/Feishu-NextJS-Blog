import Head from 'next/head';
import { generateNextSeo, type NextSeoProps } from 'next-seo/pages';

export const NextSeo = (props: NextSeoProps) => (
  <Head>{generateNextSeo(props)}</Head>
);
