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
  results.addEventListener('metadata-saved', () => {
    if (results.hasAttribute('aria-busy') || (!query.value && !form.elements.metadata.value)) return;
    results.setAttribute('aria-busy', 'true');
    load(new URL(location.href), false, false, true);
  });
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
    if (document.querySelector('#details').open || event.altKey || event.ctrlKey || event.metaKey) return;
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
