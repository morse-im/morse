(() => {
  const workspace = document.querySelector('#workspace');
  if (!workspace) return;

  function button(label) {
    const node = document.createElement('button');
    node.type = 'button';
    node.textContent = label;
    return node;
  }

  function install() {
    const view = workspace.querySelector('#conversation');
    const field = view?.querySelector('#message-text');
    if (!field || view.querySelector('#bot-commands')) return;
    const peer = view.dataset.peer;
    if (!peer || /^(me|self|chat:.*|channel:.*)$/.test(peer)) return;

    const open = button('Bot commands');
    open.id = 'bot-commands';
    open.setAttribute('aria-haspopup', 'dialog');
    const dialog = document.createElement('dialog');
    dialog.setAttribute('aria-label', 'Insert a bot command');
    const status = document.createElement('p');
    status.setAttribute('role', 'status');
    const choices = document.createElement('div');
    const close = button('Cancel');
    close.onclick = () => dialog.close();
    dialog.onkeydown = event => event.stopPropagation();
    dialog.append(status, choices, close);
    view.querySelector('#chat-tools-list').append(open);
    view.append(dialog);

    function choice({command, description}) {
      const item = button(`/${command} — ${description}`);
      item.onclick = () => {
        if (field.disabled || field.readOnly) return;
        field.setRangeText(`/${command} `, 0, 0, 'end');
        field.dispatchEvent(new Event('input', { bubbles: true }));
        dialog.close();
        field.focus();
      };
      return item;
    }

    open.onclick = async () => {
      const request = new AbortController();
      dialog.onclose = () => request.abort();
      choices.replaceChildren();
      status.textContent = 'Loading bot commands…';
      dialog.showModal();
      const query = new URLSearchParams({ account: workspace.dataset.account, peer });
      try {
        const response = await fetch(`/chats/bot-commands?${query}`, { signal: request.signal });
        if (!response.ok) throw new Error();
        const rows = await response.json();
        if (!dialog.isConnected || !dialog.open || request.signal.aborted) return;
        choices.replaceChildren(...rows.map(choice));
        status.textContent = rows.length ? 'Choose a command to insert into your draft.' : 'No bot commands available.';
        choices.firstElementChild?.focus();
      } catch {
        if (!request.signal.aborted) status.textContent = 'Could not load bot commands.';
      }
    };
  }

  new MutationObserver(install).observe(workspace, { childList: true });
  install();
})();
