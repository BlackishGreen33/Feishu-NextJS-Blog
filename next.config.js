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
  // Keep /zh-TW/ as a home alias and drop the default prefix on slash redirects.
  skipTrailingSlashRedirect: true,
  async redirects() {
    return [
      { source: '/zh-TW/:path+/', destination: '/:path+', permanent: true },
      {
        source: '/:path((?!zh-TW/$).+)/',
        destination: '/:path',
        permanent: true,
      },
    ];
  },
  experimental: { goRoutes: true },
  transpilePackages: ['eventsource-parser', 'react-syntax-highlighter'],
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
