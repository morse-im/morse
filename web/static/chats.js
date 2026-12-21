(() => {
  const workspace = document.querySelector('#workspace');
  if (!workspace) return;
  workspace.classList.add('enhanced');
  const account = workspace.dataset.account;
  const dialogs = document.querySelector('#dialogs');
  const filter = document.querySelector('#filter');
  const status = document.querySelector('#list-status');
  const links = [...dialogs.querySelectorAll('.chat-list a')];
  document.querySelector('#send-option').hidden = false;
  const drafts = new Map();
  // Retain a small number of reading positions without background streams.
  const positions = new Map();
  let remember = () => {};
  const peerOf = link => new URL(link.href).searchParams.get('peer');
  const parse = html => new DOMParser().parseFromString(html, 'text/html');
  let panel = document.querySelector('#conversation');
  let stream, opening;

  async function conversation(peer, before, signal, topic) {
    const query = new URLSearchParams({account, peer});
    if (before) query.set('before', before);
    if (topic) query.set('topic', topic);
    const response = await fetch('/chats/conversation?' + query, {signal});
    if (!response.ok) throw new Error('Conversation unavailable');
    const result = parse(await response.text()).querySelector('#conversation');
    if (result?.dataset.peer !== peer) throw new Error('Unexpected conversation');
    return result;
  }

  function showList() {
    opening?.abort();
    status.textContent = '';
    remember();
    workspace.classList.remove('reading');
    const selected = dialogs.querySelector('[aria-current]');
    (selected && !selected.parentElement.hidden ? selected : filter)?.focus();
  }

  async function openChat(link) {
    opening?.abort();
    opening = new AbortController();
    const {signal} = opening;
    const peer = peerOf(link);
    if (panel.dataset.peer === peer) {
      status.textContent = '';
      workspace.classList.add('reading');
      panel.querySelector('#message-text').focus();
      return;
    }
    status.textContent = 'Opening chat…';
    try {
      const next = await conversation(peer, null, signal);
      if (signal.aborted) return;
      next.querySelector('#chat-title').textContent = link.querySelector('strong').textContent;
      remember();
      stream?.close();
      panel.replaceWith(next);
      panel = next;
      status.textContent = '';
      activate(next);
      next.querySelector('#message-text').focus();
    } catch {
      if (!signal.aborted) status.textContent = 'Could not open chat. Check your connection and account.';
    }
  }

  if (filter) {
    const list = dialogs.querySelector('.chat-list');
    const peers = new Set(links.map(peerOf));
    const visible = () => links.filter(link => !link.parentElement.hidden);
    let pending;

    list.onclick = event => {
      const link = event.target.closest('a');
      if (!link || event.ctrlKey || event.shiftKey || event.metaKey || event.altKey) return;
      event.preventDefault();
      openChat(link);
    };
    filter.hidden = false;
    filter.labels[0].hidden = false;
    filter.oninput = () => {
      const query = filter.value.trim().toLocaleLowerCase();
      for (const row of list.children) {
        row.hidden = !row.textContent.toLocaleLowerCase().includes(query);
      }
      status.textContent = list.querySelector('li:not([hidden])') ? '' : 'No matching chats';
    };

    async function appendDialogs(after) {
      try {
        const query = new URLSearchParams({account, after});
        const response = await fetch('/chats/dialogs?' + query);
        if (!response.ok) throw new Error('Chats unavailable');
        const batch = parse(await response.text()).querySelector('.chat-list');
        if (!batch || batch.dataset.cursor === after) throw new Error('Unexpected chat batch');
        for (const row of [...batch.children]) {
          const link = row.querySelector('a');
          if (link) {
            const peer = peerOf(link);
            if (peers.has(peer)) continue;
            peers.add(peer);
            links.push(link);
            if (peer === panel.dataset.peer) link.setAttribute('aria-current', 'true');
          }
          list.append(row);
        }
        list.dataset.cursor = batch.dataset.cursor;
        filter.oninput();
      } catch {
        status.textContent = 'Could not load more chats. Scroll or press Down at the end to retry.';
      } finally {
        pending = null;
      }
    }

    function moreDialogs() {
      if (list.dataset.cursor) pending ??= appendDialogs(list.dataset.cursor);
      return pending;
    }

    dialogs.onscroll = () => {
      if (dialogs.scrollTop > 0 && dialogs.scrollHeight - dialogs.clientHeight - dialogs.scrollTop < 100) {
        moreDialogs();
      }
    };
    dialogs.onkeydown = async event => {
      if (!['ArrowUp', 'ArrowDown'].includes(event.key)) return;
      const rows = visible();
      const index = rows.indexOf(event.target);
      if (index < 0 && event.target !== filter) return;
      event.preventDefault();
      if (event.key === 'ArrowUp') {
        (rows[index - 1] || filter).focus();
      } else if (rows[index + 1]) {
        rows[index + 1].focus();
      } else {
        const query = filter.value;
        await moreDialogs();
        if (document.activeElement === event.target && filter.value === query) visible()[index + 1]?.focus();
      }
    };
  }

  function activate(view) {
    const peer = view.dataset.peer;
    if (!peer) return;
    workspace.classList.add('reading');
    for (const link of links) {
      if (peerOf(link) === peer) link.setAttribute('aria-current', 'true');
      else link.removeAttribute('aria-current');
    }
    const find = selector => view.querySelector(selector);
    const history = find('#history');
    const list = find('#chat-messages');
    const live = find('#chat-live');
    let older = find('#older');
    const form = find('form[action="/chats/send"]');
    const topicField = form?.elements.namedItem('topic');
    const topic = topicField ? topicField.value : '';
    const positionKey = peer + (topic ? '|' + topic : '');
    const saved = positions.get(positionKey);
    positions.delete(positionKey);
    if (saved && list.firstElementChild) {
      const first = list.firstElementChild.dataset.id;
      const overlap = saved.rows.findIndex(row => row.dataset.id === first);
      if (overlap > 0) {
        list.prepend(...saved.rows.slice(0, overlap));
        older?.remove();
        older = saved.older;
        if (older) list.before(older);
      }
    }
    const latest = find('#latest');
    const field = find('#message-text');
    const reply = form.elements.namedItem('reply-to');
    const notice = find('#chat-status');
    const ids = new Set([...list.children].map(row => row.dataset.id));
    const nearEnd = () => history.scrollHeight - history.clientHeight - history.scrollTop < 32;
    const bottom = () => { history.scrollTop = history.scrollHeight; latest.hidden = true; };
    remember = () => {
      if (!history.clientHeight) return;
      positions.delete(positionKey);
      if (nearEnd()) return;
      const top = history.getBoundingClientRect().top;
      const rows = [...list.children];
      const anchor = rows.find(row => row.getBoundingClientRect().bottom > top);
      if (!anchor) return;
      positions.set(positionKey, {
        id: anchor.dataset.id, offset: anchor.getBoundingClientRect().top - top,
        rows: rows.map(row => row.cloneNode(true)), older: older?.isConnected ? older.cloneNode(true) : null
      });
      if (positions.size > 4) positions.delete(positions.keys().next().value);
    };
    const focusRow = row => {
      if (!row) return;
      row.focus({preventScroll: true});
      row.scrollIntoView({block: 'nearest'});
    };
    // Keep history as one Tab stop. Arrow keys move between rows and Enter replies.
    const prepareRow = row => { row.querySelector('.reply').tabIndex = -1; };
    [...list.children].forEach(prepareRow);
    if (older) older.tabIndex = -1;
    history.setAttribute('aria-description', 'Up arrow moves to the latest message. Use arrows to read and Enter to reply. Home loads earlier messages.');
    const draft = drafts.get(peer) || {text: '', id: reply.value, label: find('#reply-label').textContent};
    drafts.set(peer, draft);
    field.value = draft.text;
    field.oninput = () => { draft.text = field.value; };
    function setReply(id, label) {
      reply.value = draft.id = id;
      find('#reply-context').hidden = !id;
      find('#reply-label').textContent = draft.label = label;
      field.setAttribute('aria-describedby', id ? 'reply-label keys' : 'keys');
    }
    setReply(draft.id, draft.label);
    window.morseDrafts.attach(draft,form,setReply,notice);
    find('#keys').hidden = false;
    find('#back').onclick = event => { event.preventDefault(); showList(); };
    find('#cancel').onclick = event => { event.preventDefault(); setReply('', ''); window.morseDrafts.save(draft); field.focus(); };
    list.onclick = event => {
      const link = event.target.closest('.reply');
      if (!link) return;
      event.preventDefault();
      const row = link.closest('li');
      setReply(row.dataset.id, 'Replying to: ' + row.querySelector('.message-text').textContent.slice(0, 100));
      window.morseDrafts.save(draft);
      field.focus();
    };

    // Preserve a visible message as the anchor, including when the last cursor disappears.
    let loading = false;
    async function earlier(moveFrom) {
      if (!older?.isConnected || loading) return;
      loading = true;
      notice.textContent = 'Loading earlier messages…';
      try {
        const before = new URL(older.href).searchParams.get('before');
        const batch = await conversation(peer, before, undefined, topic);
        if (!view.isConnected) return;
        const rows = [...batch.querySelectorAll('#chat-messages li')].filter(row => !ids.has(row.dataset.id));
        const anchor = list.firstElementChild;
        const offset = anchor.getBoundingClientRect().top;
        const next = batch.querySelector('#older');
        rows.forEach(row => { prepareRow(row); ids.add(row.dataset.id); });
        list.prepend(...rows);
        const shouldMove = moveFrom && document.activeElement === moveFrom;
        if (next && rows.length) older.href = next.href;
        else older.remove();
        history.scrollTop += anchor.getBoundingClientRect().top - offset;
        if (shouldMove) focusRow(rows.at(-1) || anchor);
        notice.textContent = older.isConnected ? 'Earlier messages loaded' : 'Start of available history';
      } catch {
        notice.textContent = 'Could not load history. Use Earlier messages to retry.';
      } finally {
        loading = false;
      }
    }
    if (older) older.onclick = event => { event.preventDefault(); earlier(older); };
    history.onscroll = () => {
      latest.hidden = nearEnd();
      if (history.scrollTop < 100) earlier();
    };
    latest.onclick = () => { bottom(); focusRow(list.lastElementChild); };
    view.onkeydown = event => {
      if (event.isComposing || event.defaultPrevented || event.target.closest('dialog')) return;
      if (event.key === 'Escape' && find('#chat-tools')?.open) {
        find('#chat-tools').open = false;
        find('#chat-tools summary').focus();
        event.preventDefault();
        return;
      }
      const row = event.target.closest('li');
      if (event.key === 'Escape') {
        if (reply.value) find('#cancel').click();
        else showList();
      } else if (event.target === field && !event.shiftKey && !event.altKey && event.key === 'Enter' &&
                 (event.ctrlKey || document.querySelector('#enter-send').checked)) {
        if (!event.repeat) form.requestSubmit();
      } else if ((event.altKey || event.target === history) && event.key === 'ArrowUp') {
        focusRow(list.lastElementChild);
       } else if (event.target === history && event.key === 'Home') {
        if (older?.isConnected) earlier(history);
        else focusRow(list.firstElementChild);
      } else if (row && event.key === 'ArrowUp') {
        if (row.previousElementSibling) focusRow(row.previousElementSibling);
        else earlier(event.target);
      } else if (row && event.key === 'ArrowDown') {
        if (row.nextElementSibling) focusRow(row.nextElementSibling);
        else field.focus();
      } else if (row && event.key === 'Enter' && event.target === row) {
        row.querySelector('.reply').click();
      } else return;
      event.preventDefault();
    };

    function append(row, announce = true) {
      if (!view.isConnected || !row || ids.has(row.dataset.id)) return;
      prepareRow(row);
      const follow = announce && nearEnd();
      ids.add(row.dataset.id);
      let previous = list.lastElementChild;
      while (previous && +previous.dataset.id > +row.dataset.id) previous = previous.previousElementSibling;
      if (previous) previous.after(row);
      else list.prepend(row);
      if (announce && row.dataset.out === 'false') {
        const entry = document.createElement('p');
        entry.textContent = find('#chat-title').textContent + ', ' + [...row.querySelectorAll('.message-author,.attachment,.message-text,.message-time')].map(node => node.textContent).join(' ');
        live.append(entry);
        if (live.childElementCount > 10) live.firstElementChild.remove();
      }
      if (follow) bottom();
      else latest.hidden = false;
    }
    // Only a complete refresh can close a gap, even if live updates resume first.
    let boundary;
    let refreshRequest;
    function markGap() {
      boundary ??= Number(list.lastElementChild?.dataset.id || 0);
      refreshRequest?.abort();
    }
    async function refresh() {
      markGap();
      const since = boundary;
      refreshRequest = new AbortController();
      const {signal} = refreshRequest;
      const groups = [];
      let before;
      try {
        do {
          const batch = await conversation(peer, before, signal, topic);
          if (signal.aborted || !view.isConnected) return;
          const rows = [...batch.querySelectorAll('#chat-messages li')];
          groups.push(rows.filter(row => +row.dataset.id > since));
          const first = rows[0]?.dataset.id;
          if (!first || +first <= since || !batch.querySelector('#older')) break;
          if (before && +first >= +before) throw new Error('Repeated history cursor');
          before = first;
        } while (true);
        const additions = groups.reverse().flat().filter(row => !ids.has(row.dataset.id));
        const follow = nearEnd();
        for (const row of additions) append(row, false);
        if (follow) bottom();
        const incoming = additions.filter(row => row.dataset.out === 'false');
        if (incoming.length) notice.textContent = incoming.length + ' incoming messages recovered';
        boundary = undefined;
      } catch {
        if (signal.aborted) return;
        notice.textContent = 'Could not refresh recent messages.';
      }
    }
    form.onsubmit = async event => {
      event.preventDefault();
      if (draft.sending || !field.value.trim()) return;
      const data = new URLSearchParams(new FormData(form));
      draft.sending = true;
      notice.textContent = 'Sending…';
      try {
        const response = await fetch(form.action, {method:'POST', body:data, headers:{'X-Morse-Chat':'inline'}});
        if (response.status !== 204) throw new Error('Send failed');
        if (draft.text === data.get('text')) draft.text = '';
        if (draft.id === data.get('reply-to')) { draft.id = ''; draft.label = ''; }
        window.morseDrafts.save(draft);
        if (panel.dataset.peer === peer) {
          panel.querySelector('#message-text').value = draft.text;
          panel.dispatchEvent(new CustomEvent('sent'));
        }
      } catch {
        notice.textContent = 'Send not confirmed. Check your chat before retrying.';
      } finally {
        draft.sending = false;
        if (view.isConnected && form.contains(document.activeElement)) field.focus();
      }
    };
    view.addEventListener('sent', () => {
      setReply(draft.id, draft.label);
      notice.textContent = 'Message sent';
      if (form.contains(document.activeElement)) bottom();
      refresh();
    });
    window.bindChatSearch?.(view, account, async id => {
      const origin = document.activeElement;
      while (view.isConnected && older?.isConnected && +list.firstElementChild?.dataset.id > id) {
        const first = list.firstElementChild;
        await earlier();
        if (document.activeElement !== origin || first === list.firstElementChild) return;
      }
      const row = list.querySelector('[data-id="' + id + '"]');
      if (row) focusRow(row);
      else notice.textContent = 'Message no longer available.';
    });
    const anchor = saved && [...list.children].find(row => row.dataset.id === saved.id);
    if (anchor) {
      history.scrollTop += anchor.getBoundingClientRect().top - history.getBoundingClientRect().top - saved.offset;
      latest.hidden = nearEnd();
    } else {
      bottom();
      // Deferred composer controls can shrink the history before its first paint.
      requestAnimationFrame(() => { if (view.isConnected && !history.contains(document.activeElement)) bottom(); });
    }
    if (live.dataset.stream) {
      stream = new EventSource(live.dataset.stream);
      stream.onmessage = event => {
        append(parse(event.data).querySelector('li[data-id]'));
      };
      stream.onerror = () => {
        markGap();
        find('#connection').textContent = 'Reconnecting…';
      };
      stream.onopen = () => {
        if (find('#connection').textContent) refresh();
        find('#connection').textContent = '';
      };
    }
  }
  activate(panel);
  window.addEventListener('pagehide', () => stream?.close());
})();