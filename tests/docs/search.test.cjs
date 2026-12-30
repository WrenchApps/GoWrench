const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const read = file => fs.readFileSync(path.join(__dirname, '../../docs', file), 'utf8');
function portal(folder) {
  const context = { window: {}, document: { baseURI: 'https://example.org/GoWrench/' + folder }, URL };
  for (const file of ['config.js', 'search.js']) vm.runInNewContext(read(file), context);
  return context;
}

test('search loads between the shared configuration and Docsify', () => {
  assert.match(read('index.html'), /src="config\.js"[\s\S]*src="search\.js"[\s\S]*docsify\.min\.js/);
  for (const folder of ['', 'versions/1.2-rc/']) {
    const { search } = portal(folder + 'index.html#/pt-br/maps').window.$docsify;
    assert.equal(search.namespace, '/GoWrench/' + folder);
    assert.equal(search.pathNamespaces[0], '/pt-br');
  }
});

test('quick links stay in the selected language and have matching guides', () => {
  for (const pt of [false, true]) {
    const shortcuts = portal('').searchShortcuts(pt);
    assert.equal(shortcuts.length, 4);
    for (const [href, title] of shortcuts) {
      assert.ok(title);
      assert.equal(href.startsWith('#/pt-br/'), pt);
      assert.match(read(href.slice(2) + '.md'), /^#/m);
    }
  }
});

test('slash leaves editing, composition and browser shortcuts alone', () => {
  const { isSearchShortcut } = portal('');
  const key = { key: '/', target: { closest: () => null } };
  assert.ok(isSearchShortcut(key));
  for (const extra of [{key: 'a'}, {isComposing: true}, {ctrlKey: true}, {metaKey: true},
    {altKey: true}, {defaultPrevented: true}, {target: {closest: () => true}}]) {
    assert.equal(isSearchShortcut({...key, ...extra}), false);
  }
});
