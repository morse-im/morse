(() => {
  const workspace = document.querySelector('#workspace');
  if (!workspace) return;

  function enhance() {
    const panel = workspace.querySelector('#conversation');
    const header = panel?.querySelector('#chat-tools-list');
    const token = panel?.querySelector('form[action="/chats/send"] [name="csrf"]');
    if (!header || !token || !panel.dataset.peer || header.querySelector('#dialog-options')) return;

    const query = new URLSearchParams({account: workspace.dataset.account, peer: panel.dataset.peer});
    const options = document.createElement('details');
    options.id = 'dialog-options';
    const summary = document.createElement('summary');
    summary.textContent = 'Chat options';
    const status = document.createElement('span');
    status.setAttribute('role', 'status');
    const pin = document.createElement('button');
    const mute = document.createElement('button');
    pin.type = mute.type = 'button';
    pin.hidden = mute.hidden = true;
    options.append(summary, pin, mute, status);
    header.append(options);

    let busy = false;
    function render(button, active, enable, disable) {
      button.value = active ? disable : enable;
      button.textContent = button.value[0].toUpperCase() + button.value.slice(1) + ' chat';
      button.hidden = false;
    }

    async function request(action) {
      if (busy) return;
      busy = true;
      const loading = action === 'status';
      if (loading) pin.hidden = mute.hidden = true;
      pin.ariaDisabled = mute.ariaDisabled = 'true';
      status.textContent = loading ? 'Loading chat options…' : 'Saving…';
      try {
        const response = await fetch('/chats/options?' + query, {
          method: 'POST', body: new URLSearchParams({csrf: token.value, action})
        });
        if (response.status === 409) {
          status.textContent = 'Account changed. Reopen chats.';
          return;
        }
        if (response.status !== (loading ? 200 : 204)) throw new Error();
        if (loading) {
          const {pinned, muted} = await response.json();
          render(pin, pinned, 'pin', 'unpin');
          render(mute, muted, 'mute', 'unmute');
          status.textContent = '';
        } else if (action === 'pin' || action === 'unpin') {
          render(pin, action === 'pin', 'pin', 'unpin');
          status.textContent = action === 'pin' ? 'Chat pinned.' : 'Chat unpinned.';
        } else {
          render(mute, action === 'mute', 'mute', 'unmute');
          status.textContent = action === 'mute' ? 'Chat muted.' : 'Chat unmuted.';
        }
      } catch {
        status.textContent = loading ? 'Could not load options. Close and reopen to retry.' : 'Could not save. Try again.';
      } finally {
        pin.ariaDisabled = mute.ariaDisabled = 'false';
        busy = false;
      }
    }
    options.ontoggle = () => { if (options.open) request('status'); };
    pin.onclick = mute.onclick = event => request(event.currentTarget.value);
  }

  enhance();
  new MutationObserver(enhance).observe(workspace, {childList: true});
})();
