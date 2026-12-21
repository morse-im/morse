'use strict';

window.bindChatSearch = function (view, account, jump) {
  const opener = document.createElement('button');
  opener.type = 'button';
  opener.textContent = 'Search chat';
  opener.setAttribute('aria-haspopup', 'dialog');
  view.querySelector('header').append(opener);

  const dialog = document.createElement('dialog');
  dialog.setAttribute('aria-labelledby', 'search-title');
  dialog.innerHTML = `
    <h3 id="search-title">Search this chat</h3>
    <form method="dialog" role="search" autocomplete="off">
      <label for="search-text">Find messages</label>
      <input id="search-text" type="search" required maxlength="256" autofocus aria-describedby="search-help search-error">
      <button type="submit">Search</button>
    </form>
    <p id="search-help">Use Up and Down to read results, Enter to jump and Escape to close.</p>
    <div role="status"></div>
    <div role="alert" id="search-error"></div>
    <ol aria-label="Search results"></ol>
    <button type="button" hidden>More results</button>
    <button type="button">Close search</button>`;
  view.append(dialog);
  const field = dialog.querySelector('input');
  const [submit, more, close] = dialog.querySelectorAll('button');
  const status = dialog.querySelector('[role=status]');
  const error = dialog.querySelector('[role=alert]');
  const list = dialog.querySelector('ol');
  const target = new URLSearchParams({account, peer: view.dataset.peer});
  const csrf = view.querySelector('[name=csrf]').value;
  let before = 0;
  let pending;

  opener.onclick = () => { dialog.showModal(); field.select(); };
  close.onclick = () => dialog.close();
  dialog.onkeydown = event => {
    event.stopPropagation();
    if (event.key === 'Escape' && !event.isComposing) {
      event.preventDefault();
      dialog.close();
    }
  };
  dialog.onclose = () => {
    if (pending) reset();
  };
  field.oninput = reset;
  field.form.onsubmit = event => {
    event.preventDefault();
    if (pending) return;
    reset();
    if (field.value.trim()) load();
    else {
      error.textContent = 'Enter text to search for.';
      field.focus();
    }
  };
  more.onclick = () => load();

  function reset() {
    pending?.abort();
    pending = null;
    before = 0;
    list.replaceChildren();
    more.hidden = true;
    status.textContent = error.textContent = '';
    submit.removeAttribute('aria-disabled');
    more.removeAttribute('aria-disabled');
  }

  function focusResult(button) {
    if (!button) return;
    list.querySelector('[tabindex="0"]')?.setAttribute('tabindex', '-1');
    button.tabIndex = 0;
    button.focus();
  }

  list.onkeydown = event => {
    const row = event.target.closest('li');
    if (!row) return;
    switch (event.key) {
      case 'Home': focusResult(list.firstElementChild.firstElementChild); break;
      case 'End': focusResult(list.lastElementChild.firstElementChild); break;
      case 'ArrowUp': focusResult(row.previousElementSibling?.firstElementChild); break;
      case 'ArrowDown': focusResult(row.nextElementSibling?.firstElementChild); break;
      default: return;
    }
    event.preventDefault();
  };

  function addResult(message) {
    const row = document.createElement('li');
    const button = document.createElement('button');
    button.type = 'button';
    button.tabIndex = list.childElementCount ? -1 : 0;
    button.textContent = [message.Day, message.Date, message.Out ? 'You' : 'Incoming', message.Text].join(' ');
    button.onclick = () => {
      dialog.close();
      jump(message.ID);
    };
    row.append(button);
    list.append(row);
    return button;
  }

  async function load() {
    if (pending) return;
    pending = new AbortController();
    const {signal} = pending;
    const origin = document.activeElement;
    submit.setAttribute('aria-disabled', 'true');
    more.setAttribute('aria-disabled', 'true');
    status.textContent = 'Searching…';
    error.textContent = '';
    const body = new URLSearchParams({csrf, q: field.value.trim()});
    if (before) body.set('before', before);
    try {
      const response = await fetch('/chats/search?' + target, {method: 'POST', body, signal});
      if (!response.ok) throw new Error('Search failed');
      const page = await response.json();
      if (signal.aborted || !dialog.open || !view.isConnected) return;
      const [first] = page.results.map(addResult);
      const keepFocus = document.activeElement === origin;
      before = page.before;
      more.hidden = !before;
      const count = list.childElementCount;
      status.textContent = count ? count + ' results loaded' : 'No matching messages.';
      if (keepFocus) {
        focusResult(first || list.lastElementChild?.firstElementChild);
      }
    } catch {
      if (!signal.aborted) {
        status.textContent = '';
        error.textContent = 'Could not search this chat. Try again.';
      }
    } finally {
      if (!signal.aborted) {
        pending = null;
        submit.removeAttribute('aria-disabled');
        more.removeAttribute('aria-disabled');
      }
    }
  }
};
