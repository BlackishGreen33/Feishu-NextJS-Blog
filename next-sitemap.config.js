module.exports = {
  siteUrl:
    process.env.NEXT_PUBLIC_SITE_URL ||
    process.env.SITE_URL ||
    'http://localhost:3000',
  generateRobotsTxt: true,
  transform: async (config, path) => ({
    loc: path.replace(/^\/zh-TW(?=\/|$)/, '') || '/',
    changefreq: config.changefreq,
    priority: config.priority,
    lastmod: new Date().toISOString(),
  }),
};
