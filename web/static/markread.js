(() => {
  const workspace = document.querySelector('#workspace');
  if (!workspace) return;

  function attach() {
    const panel = workspace.querySelector('#conversation');
    const peer = panel?.dataset.peer;
    if (!peer || panel.querySelector('#mark-read')) return;
    const button = document.createElement('button');
    button.id = 'mark-read';
    button.type = 'button';
    button.textContent = 'Mark chat as read';
    panel.querySelector('#chat-tools-list').append(button);
    const status = panel.querySelector('#chat-status');
    button.addEventListener('click', async () => {
      if (button.getAttribute('aria-disabled') === 'true') return;
      button.setAttribute('aria-disabled', 'true');
      status.textContent = 'Marking chat as read…';
      try {
        const query = new URLSearchParams({account: workspace.dataset.account, peer});
        const csrf = panel.querySelector('[name="csrf"]').value;
        const response = await fetch('/chats/mark-read?' + query, {
          method: 'POST', body: new URLSearchParams({csrf}),
        });
        if (response.status === 409) {
          status.textContent = 'Ghost Mode is on. Turn it off for this account on the Accounts page to send read receipts.';
          return;
        }
        if (response.status !== 204) throw new Error();
        for (const link of workspace.querySelectorAll('.chat-list a')) {
          if (new URL(link.href).searchParams.get('peer') === peer) {
            link.querySelector('.badge')?.remove();
          }
        }
        status.textContent = 'Chat marked as read.';
      } catch {
        status.textContent = 'Could not mark chat as read. Try again.';
      } finally {
        button.removeAttribute('aria-disabled');
      }
    });
  }

  attach();
  new MutationObserver(attach).observe(workspace, {childList: true});
})();
