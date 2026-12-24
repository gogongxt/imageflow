import { fileURLToPath } from 'node:url';

const local = path => fileURLToPath(new URL(path, import.meta.url));
const repoUrl = 'https://github.com/gogongxt/imageflow';

export default {
  siteName: 'ImageFlow',
  siteIcon: local('web/logo.svg'),
  description: 'Self-hosted image publishing: setup, account security, stable links and backups',
  url: 'https://gogongxt.github.io/imageflow',
  lang: 'en',
  repoUrl,
  edit: { repoUrl, provider: 'github', branch: 'main', root: 'docs' },
  footer: { copyrightUrl: repoUrl, author: 'gogongxt', authorUrl: 'https://github.com/gogongxt' },
  contentDir: local('docs'),
  outDir: local('dist/docs'),
  manifestFile: local('dist/docs-manifest.json'),
  cacheDir: local('dist/docs-cache'),
  themeDir: 'themes/default',
  publicOnly: true,
  cspMeta: true,
};
