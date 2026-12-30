const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const portal = { window: {}, document: { baseURI: 'https://example.org/GoWrench/' }, URL };
vm.runInNewContext(fs.readFileSync(path.join(__dirname, '../../docs/config.js'), 'utf8'), portal);
const snapshot = { root: './versions/example/', paths: ['/pt-br/actions', '/actions'] };

test('preserves language, page and section when available', () => {
  for (const route of snapshot.paths) {
    const hash = '#' + route + '?id=upload';
    assert.equal(portal.versionTarget(snapshot, route, hash),
      'https://example.org/GoWrench/versions/example/' + hash);
  }
});

test('missing pages return to the same language home', () => {
  for (const home of ['/', '/pt-br/']) {
    const route = home + 'missing';
    assert.equal(portal.versionTarget(snapshot, route, '#' + route),
      'https://example.org/GoWrench/versions/example/#' + home);
  }
});
