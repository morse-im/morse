(() => {
  const selector = '[data-audio-url]';

  function addPlayer(row) {
    if (!row.dataset.audioUrl || row.querySelector('audio')) return;
    const audio = document.createElement('audio');
    audio.controls = true;
    audio.preload = 'none';
    audio.setAttribute('aria-label', 'Voice message');
    audio.src = row.dataset.audioUrl;

    const speed = document.createElement('select');
    speed.setAttribute('aria-label', 'Playback speed');
    for (const rate of [0.5, 0.75, 1, 1.25, 1.5, 1.75, 2]) {
      speed.add(new Option(rate + '×', rate, rate === 1, rate === 1));
    }
    speed.onchange = () => { audio.playbackRate = Number(speed.value); };
    audio.onratechange = () => { speed.value = String(audio.playbackRate); };

    // Keep chat navigation from consuming the native controls' arrow keys.
    for (const control of [audio, speed]) {
      control.onkeydown = event => {
        if (event.key === 'ArrowUp' || event.key === 'ArrowDown') event.stopPropagation();
      };
    }
    row.append(audio, speed);
  }

  document.querySelectorAll(selector).forEach(addPlayer);
  new MutationObserver(records => {
    for (const record of records) {
      for (const node of record.addedNodes) {
        if (node.nodeType !== Node.ELEMENT_NODE) continue;
        if (node.matches(selector)) addPlayer(node);
        node.querySelectorAll(selector).forEach(addPlayer);
      }
    }
  }).observe(document, {childList: true, subtree: true});
})();
