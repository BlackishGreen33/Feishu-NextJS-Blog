const DEFAULT_REMOTE_IMAGE_HOSTS = [
  '**.public.blob.vercel-storage.com',
  'avatars.githubusercontent.com',
  'i.scdn.co',
  'image-cdn-ak.spotifycdn.com',
  'lh3.googleusercontent.com',
  'mosaic.scdn.co',
];

const parseRemoteImageHosts = (value) =>
  (value || '')
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean);

const remoteImageHosts = [
  ...new Set([
    ...DEFAULT_REMOTE_IMAGE_HOSTS,
    ...parseRemoteImageHosts(process.env.IMAGE_REMOTE_HOSTS),
  ]),
];

const nextConfig = {
  reactStrictMode: true,
  experimental: { goRoutes: true },
  transpilePackages: ['eventsource-parser', 'react-syntax-highlighter'],
  i18n: {
    locales: ['zh-TW', 'zh-CN', 'en'],
    defaultLocale: 'zh-TW',
    localeDetection: false,
  },
  images: {
    localPatterns: [
      {
        pathname: '/feishu-assets/**',
      },
      {
        pathname: '/images/**',
      },
      {
        pathname: '/api/logo',
        search: '?key=xyzq',
      },
      {
        pathname: '/api/logo',
        search: '?key=ccnu',
      },
    ],
    remotePatterns: remoteImageHosts.map((hostname) => ({
      hostname,
      protocol: 'https',
    })),
  },
};

module.exports = nextConfig;
