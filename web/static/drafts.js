(() => {
  const endpoint = '/chats/draft';
  const states = new WeakMap();
  const pending = new Set();
  let active;

  // Only one write per composer may be in flight. Coalesce edits behind it.
  async function flush(draft) {
    const state = states.get(draft);
    clearTimeout(state.timer);
    if (state.writing || !pending.delete(draft)) return;
    state.writing = true;
    const body = new URLSearchParams({
      ...state.target, csrf: state.csrf, text: draft.text, 'reply-to': draft.id
    });
    try {
      const response = await fetch(endpoint, {method: 'POST', body, keepalive: true});
      if (response.status !== 204) throw new Error('Draft save failed');
    } catch {
      if (active.draft === draft) active.notice.textContent = 'Could not save this draft.';
    } finally {
      state.writing = false;
      if (pending.has(draft)) flush(draft);
    }
  }

  function save(draft, delay = 0) {
    const state = states.get(draft);
    state.edited = true;
    pending.add(draft);
    clearTimeout(state.timer);
    if (delay) state.timer = setTimeout(() => flush(draft), delay);
    else flush(draft);
  }

  async function restore(draft, state) {
    try {
      const response = await fetch(endpoint + '?' + new URLSearchParams(state.target), {cache: 'no-store'});
      if (!response.ok) throw new Error('Draft load failed');
      const saved = await response.json();
      // A slow read must never replace new input, a cancelled reply or a sent draft.
      if (state.edited) return;
      draft.text = saved.text;
      if (!draft.id && saved.replyTo) {
        draft.id = String(saved.replyTo);
        draft.label = 'Replying to message ' + draft.id;
      }
      if (active.draft === draft) active.render();
    } catch {
      if (!state.edited && active.draft === draft) active.notice.textContent = 'Could not load this draft.';
    }
  }

  function attach(draft, form, setReply, notice) {
    const field = form.elements.namedItem('text');
    field.oninput = () => {
      draft.text = field.value;
      save(draft, 250);
    };
    const render = () => {
      field.value = draft.text;
      setReply(draft.id, draft.label);
    };
    // Only the visible composer should retain references to its conversation DOM.
    active = {draft, render, notice};
    if (states.has(draft)) return;
    const value = name => form.elements.namedItem(name).value;
    const target = {account: value('account'), peer: value('peer')};
    const state = {target, csrf: value('csrf')};
    states.set(draft, state);
    restore(draft, state);
  }

  window.addEventListener('pagehide', () => pending.forEach(draft => flush(draft)));
  window.morseDrafts = {attach, save};
})();
