(() => {
  const draft = $('textInput');
  const link = $('urlInput');
  const letters = ['qwertyuiop', 'asdfghjkl', 'zxcvbnm'];
  const numbers = ['1234567890', '@#$_&-+()', '!?.,:/%'];
  let shift = false, numeric = false, busy = false;
  const ascii = text => !/[^ -~]/.test(text);
  const plain = text => text.normalize('NFD').replace(/[\u0300-\u036f]/g, '')
    .replace(/đ/g, 'd').replace(/Đ/g, 'D');

  function refresh() {
    $('latinize').hidden = ascii(draft.value) || !ascii(plain(draft.value));
  }

  function edit(value) {
    const end = draft.selectionEnd;
    let start = draft.selectionStart;
    if (!value && start === end && start) {
      start -= Array.from(draft.value.slice(0, start)).pop().length;
    }
    if (draft.value.length - (end - start) + value.length > draft.maxLength) return;
    draft.setRangeText(value, start, end, 'end');
    draft.scrollLeft = draft.scrollWidth;
    refresh();
    haptic(5);
    if (shift && value) { shift = false; render(); }
  }

  function render() {
    const rows = $('keyRows');
    rows.textContent = '';
    (numeric ? numbers : letters).forEach((chars, index) => {
      const row = document.createElement('div');
      row.className = 'key-row';
      rows.append(row);
      function key(label, action, wide = false) {
        const button = document.createElement('button');
        button.textContent = label;
        if (wide) button.className = 'wide';
        button.onclick = action;
        row.append(button);
        return button;
      }
      if (index === 2) {
        if (numeric) key('=', () => edit('='), true);
        else key('⇧', () => { shift = !shift; render(); }, true)
          .setAttribute('aria-pressed', String(shift));
      }
      for (const c of shift ? chars.toUpperCase() : chars) key(c, () => edit(c));
      if (index === 2) key('⌫', () => edit(''), true);
    });
    $('symbols').textContent = numeric ? 'ABC' : '123';
  }

  async function send(path, body, input) {
    if (busy) return;
    busy = true;
    const controls = document.querySelectorAll('#tab-keys button');
    controls.forEach(button => button.disabled = true);
    if (input) input.readOnly = true;
    const original = input?.value;
    haptic(10);
    try {
      const response = await fetch('/api/' + path, {
        method: 'POST', headers: {'Content-Type': 'application/json'},
        body: JSON.stringify(body)
      });
      if (!response.ok || !(await response.json()).ok) throw new Error();
      if (input && input.value === original) input.value = '';
      refresh();
      if (input) showToast(t('sent'));
    } catch {
      showToast(t('error'));
    } finally {
      controls.forEach(button => button.disabled = false);
      if (input) input.readOnly = false;
      busy = false;
    }
  }

  function sendDraft(submit) {
    const text = draft.value;
    if (!text && !submit) return;
    if (!ascii(text)) return showToast(t('ascii'));
    return send('text', {text, submit}, draft);
  }

  function openLink() {
    const url = link.value.trim();
    if (url) return send('url', {url}, link);
  }

  for (const input of [draft, link]) {
    input.addEventListener('keydown', event => {
      if (event.key !== 'Enter' || event.isComposing || event.keyCode === 229) return;
      event.preventDefault();
      if (!event.repeat) input === link ? openLink() : sendDraft(true);
    });
  }
  draft.oninput = refresh;
  $('latinize').onclick = () => { draft.value = plain(draft.value); refresh(); };
  $('symbols').onclick = () => { numeric = !numeric; shift = false; render(); };
  $('space').onclick = () => edit(' ');
  $('sendText').onclick = () => sendDraft(false);
  $('submitText').onclick = () => sendDraft(true);
  $('sendURL').onclick = openLink;
  document.querySelectorAll('[data-edit]').forEach(button => {
    button.onclick = () => send('key', {key: button.dataset.edit});
  });

  const preview = $('keyPreview');
  $('previewBtn').onclick = () => {
    preview.hidden = !preview.hidden;
    if (!preview.hidden) preview.src = '/api/screen.jpg?ts=' + Date.now();
  };
  preview.onerror = () => { preview.hidden = true; showToast(t('error')); };
  preview.onload = () => preview.scrollIntoView({block: 'nearest'});
  preview.onclick = () => { preview.src = '/api/screen.jpg?ts=' + Date.now(); };
  render();
})();
