// Reconcile synchronously before chats.js measures its scroll anchor after insertion.
customElements.define('message-day', class extends HTMLElement {
  connectedCallback() {
    const row = this.closest('li');
    this.update(row);
    // An earlier message can take the following row's place as first of the day.
    this.update(row.nextElementSibling);
  }

  update(row) {
    const heading = row?.querySelector('.date-separator');
    if (heading) heading.hidden = row.dataset.day === row.previousElementSibling?.dataset.day;
  }
});
