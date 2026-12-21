"""Run python scripts/chat-smoke/shortcuts.py with Playwright and Chromium or Edge."""

import os
import subprocess
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

from smoke import ROOT
from accessibility import audit


def shortcuts(page, base):
    page.set_default_timeout(7000)
    page.goto(base + "/chats")
    help_button = page.get_by_role("button", name="Keyboard shortcuts")
    dialog = page.get_by_role("dialog", name="Keyboard shortcuts")
    close = dialog.get_by_role("button", name="Close")
    expect(help_button).to_be_visible()
    help_button.click()
    expect(close).to_be_focused()
    issues = audit(page, "keyboard shortcuts dialog")
    for key in ("F1", "Ctrl+Enter", "Shift+Enter", "Escape", "Home"):
        expect(dialog).to_contain_text(key)
    close.click()
    expect(help_button).to_be_focused()

    page.set_viewport_size({"width": 375, "height": 667})
    page.get_by_role("link", name="Team", exact=True).click()
    editor = page.locator("#message-text")
    expect(editor).to_be_focused()
    expect(help_button).to_be_visible()
    editor.press("Alt+ArrowUp")
    page.keyboard.press("Enter")
    expect(page.locator("#reply-context")).to_be_visible()
    editor.fill("Keep this draft")
    editor.press("F1")
    expect(close).to_be_focused()
    page.keyboard.press("Escape")
    expect(dialog).to_be_hidden()
    expect(editor).to_be_focused()
    expect(editor).to_have_value("Keep this draft")
    expect(page.locator("#reply-context")).to_be_visible()
    page.keyboard.press("Escape")
    expect(page.locator("#reply-context")).to_be_hidden()
    issues.extend(audit(page, "conversation after shortcuts"))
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
                shortcuts(browser.new_page(), base)
            finally:
                browser.close()
    print("Shortcuts smoke passed")


if __name__ == "__main__":
    main()
