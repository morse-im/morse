"""Run python scripts/chat-smoke/actions.py with Playwright and Chromium or Edge."""

import os
import re
import subprocess
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

from accessibility import audit

ROOT = Path(__file__).resolve().parents[2]
ROWS = "#chat-messages li[data-id]"


def smoke(page, base):
    page.set_default_timeout(4000)
    page.goto(base + '/chats', wait_until='domcontentloaded', timeout=30000)
    documents = []
    issues = []
    page.on('framenavigated', lambda frame: documents.append(frame.url))
    page.get_by_role('link', name='Team', exact=True).press('Enter')
    editor = page.locator('#message-text')
    editor.fill('Original')
    editor.press('Control+Enter')
    row = page.locator(ROWS).last
    expect(row).to_contain_text('Original')
    editor.fill('Keep this draft')
    editor.press('Alt+ArrowUp')
    dialog = page.get_by_role('dialog')

    def choose(action):
        page.keyboard.press('Shift+F10')
        dialog.get_by_role('button', name=action, exact=True).press('Enter')

    choose('Edit')
    issues.extend(audit(page, 'edit dialog'))
    field = dialog.get_by_label('Message text')
    expect(field).to_be_focused()
    expect(field).to_have_value('Original')
    field.fill('Revised')
    page.route('**/chats/action', lambda route: route.fulfill(status=502), times=1)
    save = dialog.get_by_role('button', name='Save changes')
    save.press('Enter')
    expect(dialog.get_by_role('alert')).to_contain_text('failed')
    expect(field).to_have_value('Revised')
    expect(row).to_contain_text('Original')
    save.press('Enter')
    expect(row).to_contain_text('Revised')
    expect(row).to_be_focused()
    page.keyboard.press('Shift+F10')
    dialog.get_by_role('button', name='Show edit history').click()
    expect(dialog.locator('#edit-history')).to_be_visible()
    expect(dialog.locator('#edit-list li')).to_have_count(1)
    expect(dialog.locator('#edit-list')).to_contain_text('Original')
    expect(dialog.get_by_role('status')).to_contain_text('1 earlier version loaded.')
    issues.extend(audit(page, 'edit history dialog'))
    page.keyboard.press('Escape')
    expect(row).to_be_focused()
    choose('React')
    dialog.get_by_label('Reaction').select_option('👍')
    dialog.get_by_role('button', name='Send reaction').press('Enter')
    expect(row).to_contain_text('👍')
    expect(row).to_be_focused()
    choose('React')
    dialog.get_by_label('Reaction').select_option('')
    dialog.get_by_role('button', name='Send reaction').press('Enter')
    expect(row).not_to_contain_text('👍')
    expect(row).to_be_focused()
    choose('Forward')
    dialog.get_by_label('Destination chat').select_option(label='Other')
    dialog.get_by_role('button', name='Forward message').press('Enter')
    expect(row).to_be_focused()
    page.keyboard.press('Shift+F10')
    dialog.get_by_role('button', name='Read aloud from here').click()
    expect(dialog).to_have_count(0)
    expect(page.locator('#chat-status')).to_contain_text('Reading aloud from the selected message.')
    expect(row).to_be_focused()
    choose('Delete')
    expect(dialog.get_by_role('button', name='Cancel')).to_be_focused()
    page.keyboard.press('Escape')
    expect(row).to_be_focused()
    expect(row).to_contain_text('Revised')
    choose('Delete')
    dialog.get_by_role('button', name='Confirm deletion').press('Enter')
    expect(row).to_contain_text('Deleted message preserved locally')
    expect(row).to_contain_text('Revised')
    expect(row).to_be_focused()
    expect(editor).to_have_value('Keep this draft')
    issues.extend(audit(page, 'preserved deleted message'))
    expect(row.get_by_role('button', name=re.compile('Actions for message'))).to_have_count(0)
    incoming = page.locator(ROWS).filter(has_text='Team message 123')
    incoming.get_by_role('button', name='Actions for message 123').click()
    expect(dialog.get_by_role('button', name='Edit', exact=True)).to_have_count(0)
    page.keyboard.press('Escape')
    page.get_by_role('link', name='Other', exact=True).press('Enter')
    expect(row).to_contain_text('Revised')
    assert not documents, documents
    if issues:
        raise SystemExit("\n".join(issues))


def main():
    with subprocess.Popen(
        ["go", "run", "./scripts/chat-smoke"], cwd=ROOT, env=dict(os.environ, CGO_ENABLED="0"),
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
    ) as fixture:
        base = fixture.stdout.readline().strip()
        if not base:
            raise RuntimeError("Chat fixture failed to start")
        with sync_playwright() as pw:
            channel = "chromium" if Path(pw.chromium.executable_path).exists() else "msedge"
            browser = pw.chromium.launch(channel=channel)
            try:
                smoke(browser.new_page(), base)
            finally:
                browser.close()
    print("Message actions passed")


if __name__ == "__main__":
    main()
