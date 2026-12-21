(() => {
  const workspace = document.querySelector('#workspace');
  const template = document.querySelector('#message-actions');
  if (!workspace || !template) return;
  workspace.classList.add('has-actions');

  workspace.addEventListener('keydown', event => {
    const row = event.target.closest('#chat-messages li[data-id]');
    if (!row || row.dataset.deleted === 'true' || event.isComposing || event.defaultPrevented) return;
    if (event.key !== 'ContextMenu' && !(event.key === 'F10' && event.shiftKey)) return;
    event.preventDefault();
    openActions(row);
  });
  workspace.addEventListener('click', event => {
    const button = event.target.closest('.message-actions');
    if (button) openActions(button.closest('li'));
  });

  function preserveDeleted(row) {
    if (row.dataset.deleted === 'true') return;
    row.dataset.deleted = 'true';
    const note = document.createElement('p');
    note.className = 'deleted-note';
    note.setAttribute('role', 'note');
    note.textContent = 'Deleted message preserved locally';
    row.querySelector('.message-text')?.before(note);
    for (const node of row.querySelectorAll('.attachment, .reply, .message-actions, .my-reaction, [data-download], [data-audio-url]')) node.remove();
  }

  function openActions(row) {
    if (row.dataset.deleted === 'true') return;
    const view = row.closest('#conversation');
    const text = row.querySelector('.message-text');
    const dialog = template.content.querySelector('dialog').cloneNode(true);
    const find = selector => dialog.querySelector(selector);
    const form = find('form');
    const submit = find('[type=submit]');
    const cancel = find('#cancel-action');
    const editsButton = find('#show-edits');
    const readFromButton = find('#read-from-here');
    const historySection = find('#edit-history');
    const editList = find('#edit-list');
    const error = find('[role=alert]');
    const status = find('[role=status]');
    const choices = find('#choices');
    const fields = form.elements;
    const actions = {
      edit: [fields.text, 'Save changes', 'Message edited'],
      forward: [fields.target, 'Forward message', 'Message forwarded'],
      react: [fields.emoji, 'Send reaction', 'Reaction updated'],
      delete: [fields.revoke, 'Confirm deletion', 'Message deleted for everyone; preserved locally']
    };
    let action;
    find('#action-preview').textContent = text.textContent;
    find('[data-action=edit]').hidden = row.dataset.out !== 'true';
    cancel.onclick = () => dialog.close();
    readFromButton.onclick = async () => {
      error.textContent = '';
      const rows = [...row.parentElement.children].filter(item => item.matches('#chat-messages li[data-id]'));
      const text = rows.slice(rows.indexOf(row))
        .filter(item => item.dataset.deleted !== 'true')
        .map(item => item.querySelector('.message-text')?.textContent.trim() || '')
        .filter(Boolean)
        .join('\n');
      if (!text) {
        error.textContent = 'No readable messages from here.';
        return;
      }
      const composer = view.querySelector('#message-text').form;
      const body = new URLSearchParams({action: 'read', text, csrf: composer.elements.csrf.value});
      status.textContent = 'Preparing read from here…';
      try {
        const response = await fetch('/chats/read-aloud', {method: 'POST', body});
        if (response.status !== 204) throw new Error('Speech unavailable');
        dialog.close();
        view.querySelector('#chat-status').textContent = 'Reading aloud from the selected message.';
      } catch {
        status.textContent = 'Could not read from here with Prism.';
      }
    };
    editsButton.onclick = async () => {
      error.textContent = '';
      status.textContent = 'Loading edit history...';
      historySection.hidden = true;
      editList.replaceChildren();
      const composer = view.querySelector('#message-text').form;
      const query = new URLSearchParams({
        account: composer.elements.namedItem('account').value,
        peer: composer.elements.namedItem('peer').value,
        id: row.dataset.id
      });
      try {
        const response = await fetch('/chats/edits?' + query);
        if (!response.ok) throw new Error('Edit history unavailable');
        const edits = await response.json();
        if (!row.isConnected) return;
        if (!Array.isArray(edits) || edits.length === 0) {
          status.textContent = 'No earlier versions are saved locally for this message.';
          return;
        }
        for (const [index, edit] of edits.entries()) {
          const item = document.createElement('li');
          const prefix = document.createElement('span');
          prefix.className = 'visually-hidden';
          prefix.textContent = 'Earlier version ' + (index + 1) + ' of ' + edits.length + ': ';
          const when = document.createElement('time');
          when.textContent = edit.date;
          item.append(prefix, edit.text, ' ', when);
          editList.append(item);
        }
        historySection.hidden = false;
        status.textContent = edits.length + (edits.length === 1 ? ' earlier version loaded.' : ' earlier versions loaded.');
      } catch {
        status.textContent = 'Could not load edit history.';
      }
    };
    dialog.onclose = () => dialog.remove();
    choices.onclick = event => {
      action = event.target.dataset.action;
      if (!action) return;
      const [field, label] = actions[action];
      if (action === 'edit') field.value = text.textContent;
      if (action === 'forward') {
        for (const link of workspace.querySelectorAll('.chat-list a')) {
          const peer = new URL(link.href).searchParams.get('peer');
          if (peer && peer !== view.dataset.peer) field.add(new Option(link.querySelector('strong').textContent, peer));
        }
      }
      for (const input of form.querySelectorAll('[name]')) input.disabled = input !== field;
      field.labels[0].hidden = false;
      find('#action-heading').textContent = action === 'delete' ? 'Delete this message?' : event.target.textContent + ' message';
      submit.textContent = label;
      choices.hidden = true;
      form.hidden = false;
      (action === 'delete' ? cancel : field).focus();
    };
    form.onsubmit = async event => {
      event.preventDefault();
      if (submit.disabled) return;
      const data = new URLSearchParams(new FormData(form));
      const composer = view.querySelector('#message-text').form;
      for (const key of ['csrf', 'account', 'peer']) data.set(key, composer.elements.namedItem(key).value);
      data.set('id', row.dataset.id);
      data.set('action', action);
      const [field, , success] = actions[action];
      error.textContent = '';
      status.textContent = 'Working…';
      field.disabled = submit.disabled = true;
      try {
        const response = await fetch(form.action, {method: 'POST', body: data});
        if (response.status !== 204) throw new Error('Action failed');
      } catch {
        field.disabled = submit.disabled = false;
        status.textContent = '';
        error.textContent = 'Action failed. Check the chat before retrying.';
        if (dialog.open) field.focus();
        else view.querySelector('#chat-status').textContent = error.textContent;
        return;
      }
      if (!row.isConnected) return;
      const restore = dialog.open || row.contains(document.activeElement);
      dialog.close();
      if (action === 'edit') text.textContent = data.get('text');
      if (action === 'react') {
        const emoji = data.get('emoji');
        row.querySelector('.my-reaction').textContent = emoji ? 'Your reaction: ' + emoji : '';
      }
      if (action === 'delete') {
        if (composer.elements.namedItem('reply-to').value === row.dataset.id) view.querySelector('#cancel').click();
        preserveDeleted(row);
        if (restore) row.focus();
      }
      view.querySelector('#chat-status').textContent = success;
    };
    workspace.append(dialog);
    dialog.showModal();
  }
})();
