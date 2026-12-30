// The Pages builder prepends the published catalog to each portal.
const docVersions = window.gowrenchVersions || [{ name: 'latest', root: './' }];

function versionTarget(version, route, hash) {
  const home = route.startsWith('/pt-br/') ? '/pt-br/' : '/';
  const target = new URL(version.root, document.baseURI);
  target.hash = !version.paths || version.paths.includes(route) ? hash : '#' + home;
  return target.href;
}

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
    function documentationSwitches(hook, vm) {
      hook.doneEach(function () {
        const path = vm.route.path;
        const pt = path.startsWith('/pt-br/');
        document.documentElement.lang = pt ? 'pt-BR' : 'en';
        const target = pt ? path.slice('/pt-br'.length) : '/pt-br' + path;
        const language = pt ? 'English' : 'Português (Brasil)';
        const article = document.querySelector('.markdown-section');
        if (!article || article.querySelector('.gw-switches')) return;

        const bar = document.createElement('nav');
        bar.className = 'gw-switches';
        bar.setAttribute('aria-label', pt ? 'Versão e idioma' : 'Version and language');
        const label = document.createElement('label');
        label.textContent = pt ? 'Versão' : 'Version';
        const select = document.createElement('select');
        for (const version of docVersions) {
          const current = version.root === './';
          select.add(new Option(version.name, version.name, current, current));
        }
        select.addEventListener('change', function () {
          const version = docVersions[select.selectedIndex];
          location.assign(versionTarget(version, vm.route.path, location.hash));
        });
        const link = document.createElement('a');
        link.href = '#' + target;
        link.lang = pt ? 'en' : 'pt-BR';
        link.textContent = language;
        label.append(select);
        bar.append(label, link);
        article.prepend(bar);
      });
    },
  ],
};
