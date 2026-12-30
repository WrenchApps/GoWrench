// Pages shares config.js across releases. Scope this portal's index to its published directory.
window.$docsify.search.namespace = new URL('./', document.baseURI).pathname;
window.$docsify.search.noData = {
  '/pt-br/': 'Nenhum resultado. Tente um campo como actionId.',
  '/': 'No results. Try a field such as actionId.',
};
// Move the existing Docsify control so both entry points share its index and links.
function searchShortcuts(pt) {
  return [
    ['examples', pt ? 'Exemplos YAML' : 'YAML examples'],
    ['fields', pt ? 'Índice de campos' : 'Field index'],
    ['maps', pt ? 'Expressões e mapas' : 'Expressions and maps'],
    ['actions', pt ? 'Catálogo de actions' : 'Action catalog'],
  ].map(([path, title]) => [(pt ? '#/pt-br/' : '#/') + path, title]);
}

function isSearchShortcut(e) {
  return e.key === '/' && !e.defaultPrevented && !e.isComposing &&
    !e.ctrlKey && !e.metaKey && !e.altKey &&
    !e.target.closest('input, textarea, select, [contenteditable], [role="textbox"]');
}

window.$docsify.plugins.push(function searchDialog(hook, vm) {
  let trigger;
  let dismiss;
  let lastLanguage;

  function open() {
    const search = document.querySelector('.sidebar .search');
    if (!search || dismiss) return;
    const pt = vm.route.path.startsWith('/pt-br/');
    const input = search.querySelector('input');
    const label = input.getAttribute('aria-label');
    const placeholder = document.createComment('sidebar search');
    search.replaceWith(placeholder);
    const dialog = document.createElement('dialog');
    dialog.className = 'gw-search';
    dialog.setAttribute('aria-label', input.placeholder);
    const top = document.createElement('header');
    const close = document.createElement('button');
    close.type = 'button';
    close.textContent = pt ? 'Fechar' : 'Close';
    top.append(input.placeholder, close);
    const links = document.createElement('nav');
    for (const [href, title] of searchShortcuts(pt)) {
      const a = document.createElement('a');
      a.href = href;
      a.textContent = title;
      links.append(a);
    }
    dialog.append(top, search, links);
    document.body.append(dialog);
    dismiss = () => {
      input.placeholder = label;
      dialog.close();
      placeholder.replaceWith(search);
      dialog.remove();
      dismiss = null;
    };
    close.onclick = dialog.oncancel = dismiss;
    dialog.onkeydown = e => {
      if (e.key === 'Escape' && !e.isComposing) {
        e.preventDefault();
        dismiss();
      }
    };
    dialog.onclick = e => {
      if (e.target.closest('a')) {
        input.value = '';
        input.dispatchEvent(new Event('input'));
        dismiss();
      }
    };
    input.placeholder = pt ? 'Ex.: responseSchemaId, Helm, JWT' : 'Try responseSchemaId, Helm, JWT';
    dialog.showModal();
    input.focus();
    input.select();
  }

  document.addEventListener('keydown', e => {
    if (!dismiss && trigger?.isConnected && isSearchShortcut(e)) {
      e.preventDefault();
      open();
    }
  });

  hook.doneEach(() => {
    dismiss?.();
    const bar = document.querySelector('.gw-switches');
    const input = document.querySelector('.search input');
    if (!bar || !input || bar.querySelector('.gw-find')) return;
    if (lastLanguage && lastLanguage !== document.documentElement.lang) {
      input.value = '';
      input.dispatchEvent(new Event('input'));
    }
    lastLanguage = document.documentElement.lang;
    input.setAttribute('aria-label', input.placeholder);
    document.querySelector('.search .results-panel').setAttribute('aria-live', 'polite');
    trigger = document.createElement('button');
    trigger.type = 'button';
    trigger.className = 'gw-find';
    trigger.setAttribute('aria-haspopup', 'dialog');
    trigger.setAttribute('aria-keyshortcuts', '/');
    const key = document.createElement('kbd');
    key.textContent = '/';
    trigger.append(vm.route.path.startsWith('/pt-br/') ? 'Buscar' : 'Search', key);
    trigger.onclick = open;
    bar.prepend(trigger);
  });
});
