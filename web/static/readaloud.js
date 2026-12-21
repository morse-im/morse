(() => {
  // Keep a quick Stop behind any in-flight Read, even across chat switches.
  let pending = Promise.resolve();
  function button(label, shortcut, onClick) {
    const control = document.createElement('button');
    control.type = 'button';
    control.textContent = shortcut ? label + ' (' + shortcut + ')' : label;
    if (shortcut) control.setAttribute('aria-keyshortcuts', shortcut);
    control.onclick = onClick;
    return control;
  }
  function shown(value) {
    return Number.isFinite(value) ? String(Math.round(value * 100) / 100) : '';
  }

  customElements.define('morse-read-aloud', class extends HTMLElement {
    connectedCallback() {
      const view = this.closest('#conversation');
      const status = document.createElement('span');
      status.setAttribute('role', 'status');
      const settings = document.createElement('div');
      settings.className = 'speech-settings';
      let focused;
      const events = this.events = new AbortController();
      const csrf = () => view.querySelector('[name="csrf"]').value;
      function request(body, failure, success = '') {
        status.textContent = '';
        pending = pending.then(async () => {
          const response = await fetch('/chats/read-aloud', {method: 'POST', body});
          if (response.status !== 204) throw new Error('Speech unavailable');
          if (success) status.textContent = success;
        }).catch(() => {
          status.textContent = failure;
        });
      }
      function send(action) {
        const body = new URLSearchParams({action, csrf: csrf()});
        if (action === 'read') {
          const text = focused && view.contains(focused) && focused.querySelector('.message-text')?.textContent.trim();
          if (!text) {
            status.textContent = 'Focus a message with text first. Alt+Up moves to the latest message.';
            return;
          }
          body.set('text', text);
          request(body, 'Could not read this message with Prism.');
          return;
        }
        request(body, 'Could not stop Prism speech.');
      }
      function postSetting(action, value, success) {
        request(new URLSearchParams({action, value, csrf: csrf()}), 'Could not update speech settings.', success);
      }
      function labelled(text, control) {
        const label = document.createElement('label');
        label.append(text + ' ', control);
        settings.append(label);
      }
      function renderControls(data) {
        settings.replaceChildren();
        if (data.canPause) settings.append(button('Pause speech', '', () => postSetting('pause', '', 'Speech paused.')));
        if (data.canResume) settings.append(button('Resume speech', '', () => postSetting('resume', '', 'Speech resumed.')));
        if (data.canRate) {
          const input = document.createElement('input');
          input.type = 'number'; input.step = '0.1'; input.value = shown(data.rate);
          input.onchange = () => postSetting('rate', input.value, 'Speech rate updated.');
          labelled('Speech rate', input);
        }
        if (data.canVolume) {
          const input = document.createElement('input');
          input.type = 'range'; input.min = '0'; input.max = '1'; input.step = '0.05'; input.value = shown(data.volume);
          input.onchange = () => postSetting('volume', input.value, 'Speech volume updated.');
          labelled('Volume', input);
        }
        if (data.canVoice && Array.isArray(data.voices) && data.voices.length) {
          const select = document.createElement('select');
          for (const voice of data.voices) {
            const option = document.createElement('option');
            option.value = String(voice.id);
            option.textContent = voice.language ? voice.name + ' (' + voice.language + ')' : voice.name;
            option.selected = voice.id === data.voice;
            select.append(option);
          }
          select.onchange = () => postSetting('voice', select.value, 'Speech voice updated.');
          labelled('Voice', select);
        }
        if (data.screenReader && !data.canRate && !data.canVolume && !data.canVoice) {
          const note = document.createElement('span');
          note.textContent = 'The screen reader controls speech rate, volume and voice.';
          settings.append(note);
        }
      }
      this.replaceChildren(
        button('Read focused message aloud', 'Alt+R', () => send('read')),
        button('Stop speech', 'Alt+Shift+R', () => send('stop')),
        settings,
        status
      );
      fetch('/chats/read-aloud', {headers: {Accept: 'application/json'}, signal: events.signal})
        .then(response => response.ok ? response.json() : null)
        .then(data => { if (data) renderControls(data); })
        .catch(() => {});
      const options = {signal: events.signal};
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
