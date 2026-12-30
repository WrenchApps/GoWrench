const fs = require('node:fs');
const { run, api, mergedNotes, successfulBuild } = require('./common.cjs');

function validatePromotion(tag, sha, pr, repo) {
  if (!/^v\d+\.\d+$/.test(tag) || !/^[a-f0-9]{40}$/.test(sha)) {
    throw new Error('Expected vX.Y and full commit SHA');
  }
  if (!pr.merged_at || pr.base.ref !== 'main' || pr.head.ref !== 'rc/' + tag.slice(1) ||
      pr.head.repo?.full_name !== repo || pr.merge_commit_sha !== sha) {
    throw new Error('Expected the matching merged RC promotion');
  }
}

function requireReview(environment) {
  const protectedRelease = environment.protection_rules?.some(rule =>
    rule.type === 'required_reviewers' && rule.reviewers?.length > 0);
  if (!protectedRelease) throw new Error('Configure required reviewers for production');
}

function prepare() {
  requireReview(api('environments/production'));
  const { TAG, GITHUB_SHA: sha, GITHUB_REPOSITORY: repo, PROMOTION, CONFIRM_SHA } = process.env;
  if (!/^\d+$/.test(PROMOTION) || CONFIRM_SHA !== sha || api('commits/main').sha !== sha) {
    throw new Error('Confirm the current main SHA and promotion PR number');
  }
  const pr = api('pulls/' + PROMOTION);
  validatePromotion(TAG, sha, pr, repo);
  if (run('git', 'ls-remote', '--tags', 'origin', 'refs/tags/' + TAG)) {
    throw new Error('Tag already exists');
  }
  for (const workflow of ['ci.yaml', 'regression.yaml']) {
    const result = api('actions/workflows/' + workflow + '/runs?event=push&branch=main&head_sha=' + sha);
    if (result.workflow_runs[0]?.conclusion !== 'success') throw new Error('Check ' + workflow);
  }
  const build = successfulBuild('main');
  if (build?.head_sha !== sha) throw new Error('Wait for the main image');
  run('git', 'fetch', 'origin', 'refs/pull/' + PROMOTION + '/head');
  const notes = mergedNotes(pr.head.ref, pr.head.sha);
  const version = TAG.slice(1);
  const url = 'https://wrenchapps.github.io/GoWrench/versions/' + version + '/#/';
  fs.writeFileSync('release.md', [
    'Docker · wrenchapps/wrench:' + version,
    'Helm · `helm pull oci://ghcr.io/wrenchapps/charts/gowrench --version ' + version + '.0`',
    '[PT-BR](' + url + 'pt-br/releases) · [EN](' + url + 'releases) · [PR #' + PROMOTION + '](' + pr.html_url + ')',
    '## Alterações / Changes', notes || '—',
  ].join('\n\n'));
  fs.appendFileSync(process.env.GITHUB_OUTPUT, 'build=' + build.run_number + '\n');
}

if (require.main === module) prepare();
module.exports = { validatePromotion, requireReview };
