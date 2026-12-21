'use strict';

// A native form lets the browser stream the attachment to disk.
document.addEventListener('click', event => {
  const button = event.target.closest('#conversation button[data-download]');
  if (!button) return;
  event.preventDefault();
  const view = button.closest('#conversation');
  const fields = {
    account: view.closest('#workspace').dataset.account,
    peer: view.dataset.peer,
    id: button.closest('li[data-id]').dataset.id,
    csrf: view.querySelector('input[name="csrf"]').value,
  };
  const form = document.createElement('form');
  form.method = 'post';
  form.action = '/chats/download';
  for (const [name, value] of Object.entries(fields)) {
    const input = document.createElement('input');
    input.type = 'hidden';
    input.name = name;
    input.value = value;
    form.append(input);
  }
  document.body.append(form);
  form.submit();
  form.remove();
});
