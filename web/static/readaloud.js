(() => {
  // Keep a quick Stop behind any in-flight Read, even across chat switches.
  let pending = Promise.resolve();
  function button(label, shortcut, onClick) {
    const control = document.createElement('button');
    control.type = 'button';
    control.textContent = label + ' (' + shortcut + ')';
    control.setAttribute('aria-keyshortcuts', shortcut);
    control.onclick = onClick;
    return control;
  }

  customElements.define('morse-read-aloud', class extends HTMLElement {
    connectedCallback() {
      const view = this.closest('#conversation');
      const status = document.createElement('span');
      status.setAttribute('role', 'status');
      let focused;
      function send(action) {
        status.textContent = '';
        const body = new URLSearchParams({action, csrf: view.querySelector('[name="csrf"]').value});
        if (action === 'read') {
          const text = focused && view.contains(focused) && focused.querySelector('.message-text')?.textContent.trim();
          if (!text) {
            status.textContent = 'Focus a message with text first. Alt+Up moves to the latest message.';
            return;
          }
          body.set('text', text);
        }
        pending = pending.then(async () => {
          const response = await fetch('/chats/read-aloud', {method: 'POST', body});
          if (response.status !== 204) throw new Error('Speech unavailable');
        }).catch(() => {
          status.textContent = action === 'read' ? 'Could not read this message with Prism.' : 'Could not stop Prism speech.';
        });
      }
      this.replaceChildren(
        button('Read focused message aloud', 'Alt+R', () => send('read')),
        button('Stop speech', 'Alt+Shift+R', () => send('stop')),
        status
      );
      this.events = new AbortController();
      const options = {signal: this.events.signal};
      view.addEventListener('focusin', event => {
        const row = event.target.closest('#chat-messages > li');
        if (row) focused = row;
      }, options);
      view.addEventListener('keydown', event => {
        if (event.defaultPrevented || event.isComposing || !event.altKey || event.ctrlKey || event.metaKey || event.code !== 'KeyR') return;
        if (!event.shiftKey && !event.target.closest('#chat-messages > li')) return;
        event.preventDefault();
        if (!event.repeat) send(event.shiftKey ? 'stop' : 'read');
      }, options);
    }

    disconnectedCallback() {
      this.events.abort();
    }
  });
})();
