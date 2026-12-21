(() => {
  const workspace = document.querySelector('#workspace');
  if (!workspace) return;
  const ghost = workspace.dataset.ghost === 'true';
  let current;

  function attach() {
    const view = workspace.querySelector('#conversation');
    const form = view?.querySelector('form[action="/chats/send"]');
    if (current?.view === view) return;
    current?.cancel();
    current = null;
    if (!form) return;

    const controls = document.createElement('div');
    controls.innerHTML =       '<label>Document <input type="file" aria-describedby="document-error"></label> ' +
      '<button type="button" disabled>Send document</button> ' +
      '<button type="button" hidden>Cancel upload</button> ' +
      '<progress aria-label="Document upload" hidden></progress>' +
      '<div role="status"></div><div role="alert" id="document-error"></div>';
    view.querySelector('#chat-tools-list').append(controls);
    const input = controls.querySelector('input');
    const [send, cancel] = controls.querySelectorAll('button');
    const progress = controls.querySelector('progress');
    const status = controls.querySelector('[role=status]');
    const error = controls.querySelector('[role=alert]');
    const csrf = {'X-Morse-CSRF': form.elements.csrf.value};
    let active;

    input.onchange = () => {
      const file = input.files[0];
      status.textContent = '';
      error.textContent = file && (!file.size || file.size > 2000 * 1024 * 1024)
        ? 'Choose a document between 1 byte and 2000 MiB.' : '';
      send.disabled = !file || !!error.textContent;
    };
    cancel.onclick = () => {
      if (!active) return;
      active.controller.abort();
      fetch(active.url, {method: 'DELETE', headers: csrf, keepalive: true}).catch(() => {});
    };
    current = {view, cancel: cancel.onclick};

    send.onclick = async () => {
      const file = input.files[0];
      if (active || !file || send.disabled) return;
      const controller = new AbortController();
      const {signal} = controller;
      const url = '/chats/upload/' + crypto.randomUUID();
      active = {controller, url};
      error.textContent = '';
      status.textContent = ghost ? 'Uploading document. Progress is hidden in Ghost Mode.' : 'Uploading ' + file.name;
      input.disabled = send.disabled = true;
      progress.max = file.size;
      progress.value = 0;
      cancel.hidden = false;
      progress.hidden = ghost;
      cancel.focus();
      let announced = 0;
      async function poll() {
        try {
          const response = await fetch(url, {signal, cache: 'no-store'});
          if (!response.ok) return;
          const bytes = Number(await response.text());
          if (signal.aborted || ghost) return;
          progress.value = bytes;
          const percent = Math.floor(bytes * 100 / file.size);
          if (percent === 100) status.textContent = 'Sending document…';
          else if (percent >= announced + 10) status.textContent = 'Uploaded ' + percent + '%';
          announced = Math.max(announced, Math.floor(percent / 10) * 10);
        } catch {
          // The POST determines delivery even if a progress check fails.
        } finally {
          if (!signal.aborted) timer = setTimeout(poll, 750);
        }
      }
      let timer = setTimeout(poll, 500);
      try {
        const response = await fetch(url, {method: 'POST', body: file, signal, headers: {
          ...csrf, 'Content-Type': 'application/octet-stream',
          'X-Morse-Account': encodeURIComponent(workspace.dataset.account),
          'X-Morse-Peer': encodeURIComponent(view.dataset.peer),
          'X-Morse-Name': encodeURIComponent(file.name)
        }});
        if (response.status !== 204) throw new Error('Upload failed');
        input.value = '';
        status.textContent = 'Document sent: ' + file.name;
        if (view.isConnected) view.dispatchEvent(new CustomEvent('sent'));
      } catch {
        status.textContent = signal.aborted ? 'Upload cancelled. Check the chat before retrying.' : '';
        if (!signal.aborted) error.textContent = 'Document delivery not confirmed. Check the chat before retrying.';
      } finally {
        clearTimeout(timer);
        controller.abort();
        active = null;
        input.disabled = false;
        send.disabled = !input.files.length;
        if (document.activeElement === cancel) (send.disabled ? form.querySelector('textarea') : send).focus();
        cancel.hidden = progress.hidden = true;
      }
    };
  }
  new MutationObserver(attach).observe(workspace, {childList: true});
  attach();
})();
