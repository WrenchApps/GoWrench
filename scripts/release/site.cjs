const fs = require('node:fs');
const path = require('node:path');
const { bytes, run, pages, mergedNotes, successfulBuild } = require('./common.cjs');

const publicRoot = 'https://wrenchapps.github.io/GoWrench/';
const output = '_site';

function versions() {
  const catalog = [{ name: 'latest', image: 'latest', sha: run('git', 'rev-parse', 'origin/main') }];
  const branches = run('git', 'branch', '-r', '--format=%(refname:short)').split('\n');
  for (const branch of branches) {
    const match = /^origin\/rc\/(\d+\.\d+)$/.exec(branch);
    if (!match) continue;
    const ref = 'rc/' + match[1];
    const build = successfulBuild(ref);
    if (!build) continue;
    const name = match[1] + '-rc';
    catalog.push({ name, sha: build.head_sha, image: name + '.' + build.run_number,
      notes: mergedNotes(ref, build.head_sha) });
  }
  for (const release of pages('releases?per_page=100')) {
    if (release.draft || release.prerelease || !/^v\d+\.\d+$/.test(release.tag_name)) continue;
    const name = release.tag_name.slice(1);
    catalog.push({ name, image: name, sha: run('git', 'rev-parse', release.tag_name + '^{commit}'),
      date: release.published_at.slice(0, 10), notes: release.body || '' });
  }
  return catalog;
}

function copyDocs(sha, dir) {
  const files = run('git', 'ls-tree', '-r', '--name-only', sha, 'docs/').split('\n');
  for (const file of files) {
    if (!/^docs\/[a-zA-Z0-9_./-]+$/.test(file) || file.includes('..')) throw new Error('Unexpected docs path');
    const dest = path.join(dir, file.slice(5));
    fs.mkdirSync(path.dirname(dest), { recursive: true });
    fs.writeFileSync(dest, bytes('git', 'show', sha + ':' + file));
  }
  return files.map(f => f.slice(5));
}

function routes(files) {
  return files.filter(f => f.endsWith('.md') && !f.endsWith('_sidebar.md'))
    .map(f => '/' + f.replace(/(README)?\.md$/, ''));
}

function menu(current, catalog) {
  return catalog.map(({ name, paths }) => ({
    name, paths, root: (path.posix.relative(current, name === 'latest' ? '' : 'versions/' + name) || '.') + '/',
  }));
}

function rewrite(text, version) {
  if (version.name === 'latest') return text;
  return text.replaceAll(publicRoot, publicRoot + 'versions/' + version.name + '/')
    .replaceAll('oci://ghcr.io/wrenchapps/charts/gowrench --version "$CHART_VERSION"',
      version.date ? 'oci://ghcr.io/wrenchapps/charts/gowrench --version ' + version.name + '.0' : '$&')
    .replaceAll('wrenchapps/wrench:latest', 'wrenchapps/wrench:' + version.image)
    .replaceAll('GoWrench latest', 'GoWrench ' + version.name)
    .replaceAll('**Main documentation · latest**', '**Documentation · ' + version.name + '**')
    .replaceAll('**Documentação da main · latest**', '**Documentação · ' + version.name + '**')
    .replaceAll('[latest ·', '[' + version.name + ' ·');
}

function notesPage(text, version, catalog, pt) {
  const marker = pt ? '## Notas de versão' : '## Release notes';
  const history = catalog.filter(v => v.date).map(v =>
    '- [' + v.name + '](' + publicRoot + 'versions/' + v.name + '/#/' + (pt ? 'pt-br/' : '') + 'releases) · ' + v.date);
  const heading = pt ? '### Histórico oficial' : '### Official history';
  const links = catalog.map(v => {
    const folder = v.name === 'latest' ? '' : 'versions/' + v.name + '/';
    const url = publicRoot + folder + '#/' + (pt ? 'pt-br/' : '') + 'releases';
    return v.name === version.name ? '**' + v.name + '**' : '[' + v.name + '](' + url + ')';
  });
  text = text.replace('<!-- version-index -->', links.join(' · '));
  const intro = text.split(marker)[0];
  const details = text.split(marker)[1]?.split(heading)[0]?.replace(/^\s*### latest[^\n]*\n/, '') || '';
  const notes = version.notes || (pt ? 'Nenhum PR incorporado.' : 'No merged PRs.');
  const current = version.name === 'latest' ? text.split(heading)[0] :
    intro + marker + '\n\n### ' + version.name + ' · ' + version.image + '\n\n' + notes + '\n\n' + details;
  return current.trimEnd() + '\n\n' + heading + '\n\n' + (history.join('\n') || '—') + '\n';
}

function render(catalog, root = output) {
  for (const v of catalog) {
    v.folder = v.name === 'latest' ? '' : 'versions/' + v.name;
    v.files = copyDocs(v.sha, path.join(root, v.folder));
    v.paths = routes(v.files);
  }
  for (const v of catalog) {
    const dir = path.join(root, v.folder);
    const config = 'window.gowrenchVersions = ' + JSON.stringify(menu(v.folder, catalog)) + ';\n';
    fs.writeFileSync(path.join(dir, 'config.js'), config + fs.readFileSync('docs/config.js', 'utf8'));
    for (const file of v.files.filter(f => f.endsWith('.md') || f === 'llms.txt')) {
      const dest = path.join(dir, file);
      let text = rewrite(fs.readFileSync(dest, 'utf8'), v);
      if (file.endsWith('examples.md')) {
        // Keep repository examples pinned even after the RC branch is retired.
        text = text.replace(/https:\/\/github\.com\/WrenchApps\/GoWrench\/blob\/rc\/\d+\.\d+\/configApp/g,
          'https://github.com/WrenchApps/GoWrench/blob/' + v.sha + '/configApp');
      }
      if (file.endsWith('releases.md')) text = notesPage(text, v, catalog, file.startsWith('pt-br/'));
      fs.writeFileSync(dest, text);
    }
  }
}

function preview() {
  const { GITHUB_REF_NAME: ref, GITHUB_SHA: sha, GITHUB_RUN_NUMBER: number } = process.env;
  if (!/^rc\/\d+\.\d+$/.test(ref)) throw new Error('Expected rc/X.Y');
  const name = ref.slice(3) + '-rc';
  return [
    { name: 'latest', image: 'latest', sha: run('git', 'rev-parse', 'origin/main') },
    { name, sha, image: name + '.' + number, notes: mergedNotes(ref, sha) },
  ];
}

if (require.main === module) render(process.argv.includes('--preview') ? preview() : versions());
module.exports = { render, routes, rewrite, menu, notesPage };
