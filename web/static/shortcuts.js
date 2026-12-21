(() => {
  const workspace = document.querySelector('#workspace');
  if (!workspace) return;

  const dialog = document.createElement('dialog');
  dialog.setAttribute('aria-labelledby', 'shortcuts-title');
  dialog.innerHTML = `
    <h2 id="shortcuts-title">Keyboard shortcuts</h2>
    <button type="button" autofocus>Close</button>
    <p>F1 opens this help. Escape closes it.</p>
    <h3>Chats</h3>
    <ul>
      <li>Up and Down arrows move through chats.</li>
      <li>Enter opens the focused chat.</li>
    </ul>
    <h3>Conversation</h3>
    <ul>
      <li>Alt+Up Arrow moves to the latest message.</li>
      <li>Home on message history loads earlier messages or focuses the first message.</li>
      <li>Up and Down arrows move between messages. Down after the last returns to the editor.</li>
      <li>Enter on a message starts a reply.</li>
      <li>Escape cancels a reply or returns to chats.</li>
    </ul>
    <h3>Message editor</h3>
    <ul>
      <li>Ctrl+Enter sends the message.</li>
      <li>Enter sends when “Send with Enter” is checked.</li>
      <li>Shift+Enter starts a new line.</li>
    </ul>`;
  dialog.querySelector('button').onclick = () => dialog.close();
  workspace.append(dialog);

  const help = document.createElement('button');
  help.type = 'button';
  help.setAttribute('aria-haspopup', 'dialog');
  help.setAttribute('aria-keyshortcuts', 'F1');
  help.onclick = () => dialog.showModal();

  // The chat list disappears on narrow screens and chat navigation swaps the conversation.
  const list = workspace.querySelector('#dialogs');
  function placeHelp() {
    const header = workspace.querySelector('#conversation header');
    if (header && !list.getClientRects().length) {
      if (help.parentElement === header) return;
      help.textContent = 'Help';
      help.setAttribute('aria-label', 'Help: Keyboard shortcuts (F1)');
      header.append(help);
    } else {
      if (help.parentElement === list) return;
      help.textContent = 'Keyboard shortcuts (F1)';
      help.removeAttribute('aria-label');
      list.querySelector('header').after(help);
    }
  }
  new ResizeObserver(placeHelp).observe(list);
  new MutationObserver(placeHelp).observe(workspace, {childList: true});
  placeHelp();

  document.addEventListener('keydown', event => {
    if (event.key !== 'F1' || event.ctrlKey || event.altKey || event.metaKey || event.shiftKey ||
        event.isComposing || event.defaultPrevented) return;
    event.preventDefault();
    if (!event.repeat && !dialog.open) dialog.showModal();
  });
})();
