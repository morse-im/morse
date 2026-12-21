"""Run python scripts/chat-smoke/drafts.py with Playwright and Chromium or Edge."""

import os
import subprocess
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

from accessibility import audit

ROOT = Path(__file__).resolve().parents[2]


def drafts(page, base):
    page.set_default_timeout(5000)
    page.set_default_navigation_timeout(30000)
    editor = page.locator("#message-text")
    reply = page.locator('[name="reply-to"]')
    issues = []
    url = base + "/chats?peer=%40team"
    page.goto(url)
    editor.press("Alt+ArrowUp")
    with page.expect_response(lambda r: r.url.endswith("/chats/draft") and r.status == 204):
        page.keyboard.press("Enter")
    expect(reply).to_have_value("123")
    text = "  first line\nsecond & + line  "
    with page.expect_response(lambda r: r.url.endswith("/chats/draft") and r.status == 204):
        editor.fill(text)
    with page.expect_response("**/chats/draft?*") as other:
        page.goto(base + "/chats?peer=%40other")
    assert other.value.json() == {"text": "", "replyTo": 0}
    expect(editor).to_have_value("")
    page.goto(url)
    expect(editor).to_have_value(text)
    expect(reply).to_have_value("123")
    expect(page.locator("#reply-context")).to_be_visible()
    issues.extend(audit(page, "draft with reply target"))
    page.route("**/chats/send", lambda route: route.fulfill(status=502), times=1)
    editor.press("Control+Enter")
    expect(page.locator("#chat-status")).to_contain_text("Send not confirmed")
    page.reload()
    expect(editor).to_have_value(text)
    expect(reply).to_have_value("123")
    with page.expect_response(lambda r: r.url.endswith("/chats/draft") and r.status == 204):
        editor.press("Control+Enter")
    with page.expect_response("**/chats/draft?*") as loaded:
        page.reload()
    assert loaded.value.json() == {"text": "", "replyTo": 0}
    expect(editor).to_have_value("")
    expect(reply).to_have_value("")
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
                drafts(browser.new_page(), base)
            finally:
                browser.close()
    print("Draft smoke passed")


if __name__ == "__main__":
    main()
