"""Exercise the synthetic account in Edge. Set AXE_CORE to a local axe.min.js."""

import os
import re
import subprocess
from urllib.parse import parse_qs

from playwright.sync_api import expect, sync_playwright

from accessibility import audit, press
from smoke import ROOT


def switcher(page):
    press(page, "Tab", page.get_by_role("link", name="Skip to main content"))
    press(page, "Enter", page.get_by_role("main"))
    account = page.get_by_role("combobox", name="Account")
    press(page, "Tab", account)
    expect(account).to_have_value("smoke")
    press(page, "Tab", page.get_by_role("button", name="Use this account"))


def removal(page, base):
    # The fixture has no removal backend. Capture the native form submission.
    target = base + "/accounts/remove"
    page.route(target, lambda route: route.fulfill(status=204))
    confirm = page.get_by_role("checkbox")
    forget = page.get_by_role("button", name=re.compile("Forget"))
    press(page, "Tab", confirm)
    expect(confirm).not_to_be_checked()
    expect(confirm).to_have_accessible_description(re.compile("smoke.*does not revoke"))
    press(page, "Tab", forget)
    expect(forget).to_have_accessible_name(re.compile("Forget.*smoke"))
    press(page, "Enter", confirm)
    expect(confirm).not_to_be_checked()
    press(page, "Space", confirm)
    expect(confirm).to_be_checked()
    press(page, "Tab", forget)
    issues = audit(page, "confirmed removal")
    with page.expect_request(target) as submitted:
        page.keyboard.press("Enter")
    assert submitted.value.method == "POST"
    data = parse_qs(submitted.value.post_data)
    assert data["account"] == ["smoke"] and data["confirm"] == ["yes"]
    return issues


def main():
    with subprocess.Popen(
        ["go", "run", "./scripts/chat-smoke"], cwd=ROOT, env=dict(os.environ, CGO_ENABLED="0"),
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
    ) as fixture:
        base = fixture.stdout.readline().strip()
        if not base:
            raise RuntimeError("Chat fixture failed to start")
        with sync_playwright() as pw:
            browser = pw.chromium.launch(channel="msedge", headless=True)
            page = browser.new_page()
            page.goto(base + "/accounts")
            issues = audit(page, "accounts")
            switcher(page)
            page.keyboard.press("Enter")
            expect(page).to_have_url(base + "/chats")
            page.set_viewport_size({"width": 320, "height": 640})
            page.goto(base + "/accounts")
            switcher(page)
            issues.extend(removal(page, base))
            browser.close()
    if not os.getenv("AXE_CORE"):
        print("axe-core skipped (AXE_CORE unset)")
    if issues:
        raise SystemExit("\n".join(issues))
    print("Account accessibility smoke passed")


if __name__ == "__main__":
    main()
