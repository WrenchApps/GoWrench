const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { validatePromotion, requireReview } = require('../../scripts/release/publish.cjs');
const { escapeTitle, rcChartImage } = require('../../scripts/release/common.cjs');
const { render } = require('../../scripts/release/site.cjs');

test('manual chart publication requires the matching RC image', () => {
  const ref = 'refs/heads/rc/1.2';
  const lookup = branch => {
    assert.equal(branch, 'rc/1.2');
    return { head_sha: 'current', run_number: 124 };
  };
  assert.equal(rcChartImage(ref, 'current', lookup), '1.2-rc.124');
  for (const invalid of ['refs/heads/main', 'refs/tags/rc/1.2', 'refs/heads/rc/1.2.3']) {
    assert.throws(() => rcChartImage(invalid, 'current', lookup), /Select an rc/);
  }
  assert.throws(() => rcChartImage(ref, 'other', lookup), /Wait for/);
  assert.throws(() => rcChartImage(ref, 'current', () => undefined), /Wait for/);
});

test('approval requires a protected environment and the exact promotion', () => {
  const sha = 'a'.repeat(40);
  const repo = 'owner/project';
  const pr = { merged_at: 'date', base: { ref: 'main' }, merge_commit_sha: sha,
    head: { ref: 'rc/1.2', repo: { full_name: repo } } };
  assert.throws(() => requireReview({ protection_rules: [] }));
  requireReview({ protection_rules: [{ type: 'required_reviewers', reviewers: [{}] }] });
  validatePromotion('v1.2', sha, pr, repo);
  for (const tag of ['1.2', 'v1.2.0', 'v1.3', 'v1.2-rc']) {
    assert.throws(() => validatePromotion(tag, sha, pr, repo));
  }
  assert.throws(() => validatePromotion('v1.2', 'b'.repeat(40), pr, repo));
  assert.throws(() => validatePromotion('v1.2', sha, pr, 'fork/project'));
  assert.throws(() => validatePromotion('v1.2', sha, { ...pr, merged_at: null }, repo));
});

test('PR titles cannot inject HTML or Markdown links', () => {
  assert.doesNotMatch(escapeTitle('<b> [click](url)\n#'), /[<>[\]\n#](?!\d)/);
});

test('build isolates RC images and notes while preserving stable history', t => {
  const target = fs.mkdtempSync(path.join(os.tmpdir(), 'gowrench-site-'));
  t.after(() => fs.rmSync(target, { recursive: true, force: true }));
  render([
    { name: 'latest', sha: 'HEAD', image: 'latest' },
    { name: '1.2-rc', sha: 'HEAD', image: '1.2-rc.123', notes: 'RC-only PR' },
    { name: '1.1', sha: 'HEAD', image: '1.1', notes: 'Frozen PR', date: '2026-01-01' },
  ], target);
  const read = file => fs.readFileSync(path.join(target, file), 'utf8');
  for (const lang of ['', 'pt-br/']) {
    const home = read(lang + 'releases.md');
    assert.ok(home.includes('versions/1.2-rc/#/' + lang + 'releases'));
    assert.doesNotMatch(home, /RC-only PR|version-index|Publish approved release/);
    assert.match(read(lang + 'examples.md'), /blob\/HEAD\/configAppMath\.yaml/);
    assert.match(read(lang + 'quick-start.md'), /wrenchapps\/wrench:latest/);
    assert.match(read('versions/1.2-rc/' + lang + 'quick-start.md'), /wrenchapps\/wrench:1\.2-rc\.123/);
    assert.match(read('versions/1.2-rc/' + lang + 'releases.md'), /RC-only PR/);
    assert.match(read('versions/1.2-rc/' + lang + 'kubernetes.md'), /gowrench --version "\$CHART_VERSION"/);
    assert.match(read('versions/1.1/' + lang + 'kubernetes.md'), /gowrench --version 1\.1\.0\b/);
    const official = read('versions/1.1/' + lang + 'releases.md');
    assert.match(official, /Frozen PR/);
    assert.doesNotMatch(official, /RC-only PR/);
  }
  const catalog = JSON.parse(read('versions/1.1/config.js').split('\n')[0].split(' = ')[1].slice(0, -1));
  assert.deepEqual(catalog.map(v => v.root), ['../../', '../1.2-rc/', './']);
  assert.ok(catalog[1].paths.includes('/pt-br/actions'));
  assert.match(read('versions/1.1/llms.txt'), /versions\/1\.1\/quick-start\.md/);
});
