window.$docsify = {
  name: 'GoWrench',
  repo: 'https://github.com/WrenchApps/GoWrench',
  loadSidebar: true,
  relativePath: true,
  auto2top: true,
  subMaxLevel: 2,
  search: {
    paths: 'auto',
    placeholder: { '/pt-br/': 'Buscar na documentação', '/': 'Search documentation' },
    noData: { '/pt-br/': 'Nenhum resultado', '/': 'No results' },
    pathNamespaces: ['/pt-br'],
    depth: 3,
  },
  plugins: [
    function languageSwitch(hook, vm) {
      hook.beforeEach(function (markdown) {
        const path = vm.route.path;
        const pt = path.startsWith('/pt-br/');
        document.documentElement.lang = pt ? 'pt-BR' : 'en';
        const target = pt ? path.slice('/pt-br'.length) : '/pt-br' + path;
        const language = pt ? 'English' : 'Português (Brasil)';
        return '[' + language + '](' + target + ')\n\n' + markdown;
      });
    },
  ],
};
