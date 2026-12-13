(() => {
  const panel = document.querySelector('#details');
  if (!panel.showModal) return;

  const results = document.querySelector('#results');
  const image = new Image();
  panel.querySelector('.preview').append(image);
  const dimensions = panel.querySelector('#dimensions');
  const download = panel.querySelector('#download');
  const variants = panel.querySelector('#variants');
  const form = panel.querySelector('#metadata');
  const filename = form.elements.filename;
  const tags = form.elements.tags;
  const description = form.elements.description;
  const save = form.querySelector('button');
  const notice = panel.querySelector('#notice');
  const previous = panel.querySelector('#previous');
  const next = panel.querySelector('#next');
  let tile, file, saving = false, changed = false;

  function dirty() {
    return filename.value !== file.textContent || tags.value !== file.dataset.tags || description.value !== file.dataset.description;
  }

  function canLeave() {
    return !saving && (!dirty() || confirm('Discard unsaved changes to ' + file.textContent + '?'));
  }

  function show(selected) {
    file = selected;
    tile = file.closest('.entry').querySelector('.tile');
    const name = file.textContent;
    const path = file.dataset.path;
    const url = '/static/' + path.split('/').map(encodeURIComponent).join('/');
    panel.querySelector('#detail-name').textContent = name;
    panel.querySelector('#detail-path').textContent = path;
    const extension = name.split('.').pop().toUpperCase();
    dimensions.textContent = extension;
    image.onload = () => {
      dimensions.textContent = extension + (extension === 'SVG' ? ' · Vector' :
        ' · ' + image.naturalWidth + ' × ' + image.naturalHeight + ' px');
    };
    image.onerror = () => { dimensions.textContent = extension + ' · Preview unavailable'; };
    image.alt = name;
    image.src = download.href = url;
    download.download = name;
    filename.value = name;
    form.elements.original.value = path;
    tags.value = file.dataset.tags;
    description.value = file.dataset.description;
    notice.textContent = '';
    save.disabled = true;
    const entry = tile.parentElement;
    previous.disabled = !entry.previousElementSibling;
    next.disabled = !entry.nextElementSibling;
    variants.replaceChildren();
    if (file.parentElement.children.length > 1) {
      for (const option of file.parentElement.children) {
        const button = document.createElement('button');
        button.textContent = option.textContent;
        button.setAttribute('aria-pressed', option === file);
        button.onclick = () => {
          if (option !== file && canLeave()) {
            show(option);
            variants.querySelector('[aria-pressed=true]').focus({ preventScroll: true });
          }
        };
        variants.append(button);
      }
    }
    panel.scrollTop = 0;
  }

  results.addEventListener('click', event => {
    const target = event.target.closest('.tile');
    if (!target || event.ctrlKey || event.shiftKey || event.metaKey || event.altKey) return;
    event.preventDefault();
    if (results.hasAttribute('aria-busy')) return;
    show(target.parentElement.querySelector('.files a'));
    panel.showModal();
  });

  function move(direction) {
    const entry = tile.parentElement[direction];
    if (entry && canLeave()) show(entry.querySelector('.files a'));
  }
  previous.onclick = () => move('previousElementSibling');
  next.onclick = () => move('nextElementSibling');
  document.addEventListener('keydown', event => {
    if (!panel.open || event.target.matches('input, textarea') || event.altKey || event.metaKey || event.ctrlKey) return;
    if (event.key === 'ArrowLeft') previous.click();
    if (event.key === 'ArrowRight') next.click();
  });
  panel.oncancel = event => {
    if (!canLeave()) event.preventDefault();
  };
  panel.querySelector('#close').onclick = () => { if (canLeave()) panel.close(); };
  panel.onclick = event => {
    if (event.target === panel && event.clientX < panel.getBoundingClientRect().left && canLeave()) panel.close();
  };
  panel.onclose = () => {
    tile.focus({ preventScroll: true });
    if (changed) results.dispatchEvent(new Event('metadata-saved'));
    changed = false;
  };
  window.addEventListener('beforeunload', event => {
    if (panel.open && dirty()) {
      event.preventDefault();
      event.returnValue = true;
    }
  });

  async function copy(value, message) {
    try {
      if (navigator.clipboard) await navigator.clipboard.writeText(value);
      else {
        // Browsers may disable the Clipboard API on HTTP LAN hosts.
        const field = document.createElement('textarea');
        field.value = value;
        panel.append(field);
        field.select();
        const copied = document.execCommand('copy');
        field.remove();
        if (!copied) throw new Error();
      }
      notice.textContent = message;
    } catch {
      window.prompt('Copy this value', value);
    }
  }
  panel.querySelector('#copy-url').onclick = () => copy(download.href, 'URL copied.');
  panel.querySelector('#copy-path').onclick = () => copy(file.dataset.path, 'Path copied.');

  form.oninput = () => {
    notice.textContent = '';
    save.disabled = !dirty();
  };
  form.onsubmit = async event => {
    event.preventDefault();
    if (saving || !dirty()) return;
    saving = filename.readOnly = tags.readOnly = description.readOnly = save.disabled = true;
    notice.textContent = 'Saving…';
    try {
      const response = await fetch(file.href, {
        method: 'POST', headers: { 'X-Gallery': 'save' },
        body: new URLSearchParams(new FormData(form))
      });
      if (response.status !== 204) {
        notice.textContent = await response.text() || 'Could not save changes.';
        return;
      }
      filename.value = filename.value.trim();
      const renamed = filename.value !== file.textContent;
      if (renamed) {
        const path = file.dataset.path;
        file.dataset.path = path.slice(0, path.lastIndexOf('/') + 1) + filename.value;
        file.textContent = filename.value;
      }
      file.dataset.tags = tags.value = tags.value.trim();
      file.dataset.description = description.value = description.value.trim();
      if (tile.href === file.href) {
        tile.title = [file.textContent, tags.value, description.value].filter(Boolean).join(' · ');
      }
      if (renamed) {
        show(file);
        if (tile.href === file.href) {
          tile.querySelector('img').src = image.src;
          tile.querySelector('img').alt = file.textContent;
          tile.querySelector('.filename').textContent = file.textContent;
        }
      }
      changed = true;
      notice.textContent = 'Changes saved.';
    } catch {
      notice.textContent = 'Could not save changes. Please try again.';
    } finally {
      saving = filename.readOnly = tags.readOnly = description.readOnly = false;
      save.disabled = !dirty();
    }
  };
})();
