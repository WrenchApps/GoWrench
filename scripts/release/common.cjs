const { execFileSync } = require('node:child_process');

function run(command, ...args) {
  return execFileSync(command, args, { encoding: 'utf8', maxBuffer: 32 * 1024 * 1024 }).trim();
}

function api(path) {
  return JSON.parse(run('gh', 'api', 'repos/{owner}/{repo}/' + path));
}

function pages(path) {
  const url = 'repos/{owner}/{repo}/' + path;
  return JSON.parse(run('gh', 'api', '--paginate', '--slurp', url)).flat();
}

function mergedNotes(branch, sha) {
  const history = new Set(run('git', 'rev-list', sha).split('\n'));
  const prs = pages('pulls?state=closed&per_page=100&base=' + encodeURIComponent(branch));
  return prs.filter(pr => pr.merged_at && history.has(pr.merge_commit_sha))
    .sort((a, b) => b.number - a.number)
    .map(pr => '- [#' + pr.number + '](' + pr.html_url + ') ' + escapeTitle(pr.title))
    .join('\n');
}

function escapeTitle(title) {
  return title.replace(/[^\p{L}\p{N} .,:-]/gu, c => '&#' + c.codePointAt(0) + ';');
}

function successfulBuild(branch) {
  const query = 'actions/workflows/build-and-deploy.yaml/runs?event=push&status=success&per_page=1&branch=';
  return api(query + encodeURIComponent(branch)).workflow_runs[0];
}

module.exports = { run, api, pages, mergedNotes, successfulBuild, escapeTitle };
