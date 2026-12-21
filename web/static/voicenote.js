(() => {
  const workspace = document.querySelector('#workspace');
  if (!workspace) return;
  const rate = 48000;
  const seconds = 60;
  let current;

  // Preview exactly the signed mono samples that will be sent to the encoder.
  function previewURL(pcm) {
    const header = new DataView(new ArrayBuffer(44));
    const tag = (offset, text) => [...text].forEach((c, i) => header.setUint8(offset + i, c.charCodeAt(0)));
    tag(0, 'RIFF');
    header.setUint32(4, 36 + pcm.byteLength, true);
    tag(8, 'WAVEfmt ');
    header.setUint32(16, 16, true);
    header.setUint16(20, 1, true);
    header.setUint16(22, 1, true);
    header.setUint32(24, rate, true);
    header.setUint32(28, rate * 2, true);
    header.setUint16(32, 2, true);
    header.setUint16(34, 16, true);
    tag(36, 'data');
    header.setUint32(40, pcm.byteLength, true);
    return URL.createObjectURL(new Blob([header, pcm], {type: 'audio/wav'}));
  }

  function attach(form) {
    const controls = document.createElement('div');
    controls.innerHTML = '<label hidden>Microphone <select></select></label> ' +
      '<button type="button">Record voice note</button> ' +
      '<button type="button" hidden>Stop recording</button> ' +
      '<audio controls hidden aria-label="Voice note preview"></audio> ' +
      '<button type="button" hidden>Send voice note</button> ' +
      '<button type="button" hidden>Cancel voice note</button>' +
      '<div role="status"></div><div role="alert"></div>';
    form.append(controls);
    const [record, stop, send, cancel] = controls.querySelectorAll('button');
    const audio = controls.querySelector('audio');
    const status = controls.querySelector('[role=status]');
    const error = controls.querySelector('[role=alert]');
    const micLabel = controls.querySelector('label');
    const mic = controls.querySelector('select');
    let active;

    function savedMicrophone() {
      try { return localStorage.getItem('morse.microphone') || ''; } catch { return ''; }
    }

    async function refreshMicrophones() {
      if (!navigator.mediaDevices?.enumerateDevices) return;
      try {
        const devices = (await navigator.mediaDevices.enumerateDevices()).filter(device => device.kind === 'audioinput');
        if (!devices.length) {
          micLabel.hidden = true;
          return;
        }
        const selected = mic.value || savedMicrophone();
        mic.replaceChildren();
        devices.forEach((device, index) => {
          const option = document.createElement('option');
          option.value = device.deviceId;
          option.textContent = device.label || 'Microphone ' + (index + 1);
          option.selected = device.deviceId === selected;
          mic.append(option);
        });
        if (!devices.some(device => device.deviceId === selected)) mic.selectedIndex = 0;
        micLabel.hidden = false;
      } catch {
        micLabel.hidden = true;
      }
    }

    mic.onchange = () => {
      try { localStorage.setItem('morse.microphone', mic.value); } catch {}
      status.textContent = 'Microphone selection updated.';
    };
    void refreshMicrophones();

    function release(note) {
      clearTimeout(note.timer);
      note.stream?.getTracks().forEach(track => track.stop());
      if (note.node) note.node.port.onmessage = null;
      if (note.context) note.context.close();
      note.stream = note.context = note.node = null;
    }

    function reset(message = '') {
      if (!active) return;
      release(active);
      active = null;
      audio.pause();
      if (audio.src) URL.revokeObjectURL(audio.src);
      audio.removeAttribute('src');
      audio.load();
      stop.hidden = send.hidden = cancel.hidden = audio.hidden = true;
      record.hidden = send.disabled = cancel.disabled = mic.disabled = false;
      status.textContent = message;
      error.textContent = '';
    }

    function fail(message) {
      reset();
      error.textContent = message;
      record.focus();
    }

    function finish() {
      const note = active;
      release(note);
      if (!note.length) return fail('No audio captured. Please record again.');
      note.pcm = note.pcm.subarray(0, note.length);
      audio.src = previewURL(note.pcm);
      stop.hidden = true;
      audio.hidden = send.hidden = false;
      status.textContent = 'Recording stopped. Preview, send or cancel. Duration ' + (note.length / rate).toFixed(1) + ' seconds.';
      audio.focus();
    }

    record.onclick = async () => {
      const note = active = {};
      error.textContent = '';
      record.hidden = true;
      mic.disabled = true;
      cancel.hidden = false;
      cancel.focus();
      status.textContent = 'Waiting for microphone permission.';
      try {
        const audio = {channelCount: 1};
        const selected = mic.value || savedMicrophone();
        if (selected) audio.deviceId = {exact: selected};
        const stream = await navigator.mediaDevices.getUserMedia({audio});
        if (active !== note) return stream.getTracks().forEach(track => track.stop());
        note.stream = stream;
        stream.getAudioTracks()[0].onended = () => {
          if (active === note && note.stream) fail('Microphone disconnected. Please record again.');
        };
        const context = note.context = new AudioContext({sampleRate: rate});
        await context.audioWorklet.addModule('/static/voicenote-worklet.js');
        if (active !== note) return;
        await context.resume();
        if (active !== note) return;
        const node = note.node = new AudioWorkletNode(context, 'voice-note', {
          channelCount: 1, channelCountMode: 'explicit', numberOfOutputs: 0
        });
        note.pcm = new Int16Array(rate * seconds);
        note.length = 0;
        node.port.onmessage = ({data}) => {
          const chunk = data.subarray(0, note.pcm.length - note.length);
          note.pcm.set(chunk, note.length);
          note.length += chunk.length;
          if (note.length === note.pcm.length) finish();
        };
        context.createMediaStreamSource(stream).connect(node);
        note.timer = setTimeout(finish, seconds * 1000);
        stop.hidden = false;
        stop.focus();
        status.textContent = 'Recording voice note. Stops after one minute. Escape cancels.';
        void refreshMicrophones();
      } catch (err) {
        if (active !== note) return;
        if (err.name === 'NotAllowedError') fail('Microphone permission denied. Allow microphone access and try again.');
        else if (err.name === 'OverconstrainedError') fail('Selected microphone is unavailable. Choose another device.');
        else fail('Microphone unavailable. Check your device and browser settings.');
      }
    };
    stop.onclick = finish;
    cancel.onclick = () => {
      reset('Voice note cancelled.');
      record.focus();
    };
    controls.onkeydown = event => {
      if (event.key === 'Escape' && active) {
        event.stopPropagation();
        event.preventDefault();
        cancel.click();
      }
    };
    send.onclick = async () => {
      const note = active;
      send.disabled = cancel.disabled = true;
      audio.pause();
      error.textContent = '';
      status.textContent = 'Sending voice note.';
      try {
        const response = await fetch('/chats/voice', {method: 'POST', body: note.pcm, headers: {
          'Content-Type': 'application/octet-stream',
          'X-Morse-CSRF': form.elements.csrf.value,
          'X-Morse-Account': encodeURIComponent(form.elements.account.value),
          'X-Morse-Peer': encodeURIComponent(form.elements.peer.value)
        }});
        if (response.status !== 204) throw new Error();
        if (active !== note) return;
        reset('Voice note sent.');
        form.querySelector('textarea').focus();
        form.dispatchEvent(new CustomEvent('sent', {bubbles: true}));
      } catch {
        if (active !== note) return;
        status.textContent = '';
        error.textContent = 'Voice note delivery not confirmed. Check the chat before retrying.';
        send.disabled = cancel.disabled = false;
        send.focus();
      }
    };
    return {form, reset};
  }

  function update() {
    const form = workspace.querySelector('#conversation form[action="/chats/send"]');
    if (current?.form !== form) {
      current?.reset();
      current = form && attach(form);
    }
    if (!workspace.classList.contains('reading')) current?.reset();
  }
  new MutationObserver(update).observe(workspace, {childList: true, attributeFilter: ['class']});
  window.addEventListener('pagehide', () => current?.reset());
  update();
})();
