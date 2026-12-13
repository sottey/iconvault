(() => {
  const root = document.documentElement;
  const form = document.querySelector('#search');
  const query = form.elements.q;
  const formats = [...form.querySelectorAll('[name=type]')];
  const all = document.querySelector('#all');
  const results = document.querySelector('#results');
  const error = document.querySelector('#error');
  const scale = document.querySelector('#scale');
  const background = document.querySelector('#background');

  const selectLoaded = document.querySelector('#select-loaded');
  const remove = document.querySelector('#delete-selected');
  const dialog = document.querySelector('#confirm-delete');
  const cancel = dialog.querySelector('#cancel-delete');
  const commit = dialog.querySelector('#commit-delete');
  const failure = dialog.querySelector('[role=alert]');

  function selectedFiles() {
    return results.querySelectorAll('.pick:checked ~ .files a');
  }

  function updateSelection() {
    const total = results.querySelectorAll('.pick').length;
    const checked = results.querySelectorAll('.pick:checked').length;
    const count = selectedFiles().length;
    selectLoaded.checked = total > 0 && total === checked;
    selectLoaded.indeterminate = checked > 0 && checked < total;
    selectLoaded.disabled = !total;
    remove.disabled = !count;
    document.querySelector('#selected-count').textContent = count ? count + (count === 1 ? ' file selected' : ' files selected') : '';
  }

  selectLoaded.onchange = () => {
    results.querySelectorAll('.pick').forEach(box => { box.checked = selectLoaded.checked; });
    updateSelection();
  };
  results.addEventListener('change', updateSelection);
  cancel.onclick = () => dialog.close();
  dialog.oncancel = event => { if (cancel.disabled) event.preventDefault(); };
  remove.onclick = () => {
    if (results.hasAttribute('aria-busy')) return;
    const files = selectedFiles();
    if (!files.length) return;
    const body = new URLSearchParams();
    const list = dialog.querySelector('ul');
    list.replaceChildren();
    for (const file of files) {
      body.append('id', file.dataset.id);
      body.append('path', file.dataset.path);
      const item = document.createElement('li');
      item.textContent = file.dataset.path;
      list.append(item);
    }
    dialog.querySelector('h2').textContent = 'Delete ' + files.length + (files.length === 1 ? ' file?' : ' files?');
    failure.textContent = '';
    dialog.showModal();
    commit.onclick = async () => {
      commit.disabled = cancel.disabled = true;
      try {
        const response = await fetch('/delete', { method: 'POST', headers: { 'X-Gallery': 'delete' }, body });
        if (response.status !== 204) {
          failure.textContent = await response.text() || 'Could not delete files.';
          return;
        }
        dialog.close();
        refresh();
      } catch {
        failure.textContent = 'Could not verify deletion. Refresh to check the catalog.';
      } finally {
        commit.disabled = cancel.disabled = false;
      }
    };
  };
  updateSelection();

  function display() {
    root.style.setProperty('--size', scale.value + 'px');
    root.dataset.canvas = background.value;
    scale.setAttribute('aria-valuetext', scale.value + ' pixels');
  }

  try {
    scale.value = localStorage.getItem('iconvault.size') || scale.value;
    background.value = localStorage.getItem('iconvault.canvas') || 'white';
  } catch { /* Storage can be disabled. */ }
  display();
  scale.oninput = background.onchange = () => {
    display();
    try {
      localStorage.setItem('iconvault.size', scale.value);
      localStorage.setItem('iconvault.canvas', background.value);
    } catch { /* Keep preferences for this page. */ }
  };

  let timer, pending;
  let typing = false;
  let pages = 1;

  async function load(url, append, replace, refresh = false) {
    const controller = new AbortController();
    pending = controller;
    try {
      const response = await fetch(url, {
        signal: controller.signal, headers: { 'X-Gallery': 'results', 'X-Gallery-Pages': refresh ? pages : 1 }
      });
      if (!response.ok) throw new Error();
      const template = document.createElement('template');
      template.innerHTML = await response.text();
      if (controller.signal.aborted) return;
      const fragment = template.content;
      if (!fragment.querySelector('#grid')) throw new Error();

      if (refresh) {
        const selected = results.querySelector('.tile:focus')?.href;
        // Regrouping after a rename must never select an additional file.
        const checkedIDs = new Set(Array.from(selectedFiles(), file => file.dataset.id));
        if (checkedIDs.size) {
          for (const box of fragment.querySelectorAll('.pick')) {
            const files = box.parentElement.querySelectorAll('.files a');
            box.checked = [...files].every(file => checkedIDs.has(file.dataset.id));
          }
        }
        results.replaceChildren(fragment);
        if (selected) {
          const tile = [...results.querySelectorAll('.tile')].find(item => item.href === selected);
          (tile || query).focus({ preventScroll: true });
        }
      } else if (append) {
        pages++;
        const more = results.querySelector('#more');
        const first = fragment.querySelector('.tile');
        const next = fragment.querySelector('#more');
        results.querySelector('#grid').append(...fragment.querySelector('#grid').children);
        if (document.activeElement === more) first?.focus({ preventScroll: true });
        if (next) more.href = next.href;
        else more.remove();
      } else {
        if (url.href !== location.href) {
          if (replace) history.replaceState(null, '', url);
          else history.pushState(null, '', url);
        }
        results.replaceChildren(fragment);
        pages = 1;
        window.scrollTo(0, 0);
      }
      updateSelection();
    } catch {
      if (!controller.signal.aborted) {
        error.textContent = 'Could not update icons. Showing previous results. Press Enter in search to retry.';
      }
    } finally {
      if (pending === controller) {
        pending = null;
        results.removeAttribute('aria-busy');
      }
    }
  }

  function search(delay = 0) {
    clearTimeout(timer);
    pending?.abort();
    pending = null;
    error.textContent = '';
    results.setAttribute('aria-busy', 'true');
    all.setAttribute('aria-pressed', !formats.some(input => input.checked));
    const url = new URL(form.action);
    const params = new URLSearchParams(new FormData(form));
    for (const key of [...params.keys()]) {
      if (!params.get(key)) params.delete(key);
    }
    url.search = params;
    timer = setTimeout(() => {
      load(url, false, typing);
      typing = delay > 0;
    }, delay);
  }

  query.oninput = () => search(200);
  query.onblur = () => { typing = false; };
  form.onsubmit = event => {
    event.preventDefault();
    search();
  };
  form.onchange = event => {
    if (event.target.name && event.target !== query) search();
  };
  results.addEventListener('metadata-saved', refresh);
  function refresh() {
    if (results.hasAttribute('aria-busy')) return;
    results.setAttribute('aria-busy', 'true');
    load(new URL(location.href), false, false, true);
  }
  document.querySelector('#reset-filters').onclick = () => {
    formats.forEach(input => { input.checked = false; });
    form.querySelectorAll('.facets select').forEach(select => { select.value = ''; });
    search();
  };
  all.onclick = () => {
    formats.forEach(input => { input.checked = false; });
    search();
  };
  document.querySelector('#clear').onclick = () => {
    query.value = '';
    query.focus();
    search();
  };
  document.addEventListener('keydown', event => {
    if (dialog.open || document.querySelector('#details').open || event.altKey || event.ctrlKey || event.metaKey) return;
    if (event.key === '/' && event.target !== query) {
      event.preventDefault();
      query.focus();
      query.select();
    } else if (event.key === 'Escape' && query.value) {
      document.querySelector('#clear').click();
    }
  });
  results.onclick = event => {
    if (!event.target.matches('#more') || event.metaKey || event.ctrlKey || event.shiftKey) return;
    event.preventDefault();
    if (results.hasAttribute('aria-busy') || error.textContent) return;
    results.setAttribute('aria-busy', 'true');
    error.textContent = '';
    load(event.target.href, true);
  };
  window.addEventListener('popstate', () => location.reload());
  all.setAttribute('aria-pressed', !formats.some(input => input.checked));
  root.classList.add('enhanced');
})();
