"""Keyboard checks in headless Edge. Set AXE_CORE to a local axe.min.js for audits."""

import os
import subprocess
from pathlib import Path
from statistics import median

from playwright.sync_api import expect, sync_playwright
from smoke import ROOT, ROWS, check_rows


def press(page, key, target):
    page.keyboard.press(key)
    expect(target).to_be_focused()
    expect(target).to_be_in_viewport()


def audit(page, state):
    if not os.getenv("AXE_CORE"):
        return []
    if not page.evaluate("!!window.axe"):
        page.evaluate(Path(os.environ["AXE_CORE"]).read_text("utf-8") + "\n;void 0")
    violations = page.evaluate("async () => (await axe.run()).violations")
    return [f"{state}: {v['id']} on {v['nodes'][0]['target']}" for v in violations]


def navigate(page):
    for selector in (
        ".skip-link",
        '#dialogs a[href="/accounts"]',
        '#dialogs button[aria-haspopup="dialog"]',
        "#enter-send",
        "#filter",
    ):
        press(page, "Tab", page.locator(selector))
    team = page.get_by_role("link", name="Team", exact=True)
    other = page.locator(".chat-list a").filter(has_text="Other")
    editor = page.get_by_role("textbox", name="Message", exact=True)
    press(page, "ArrowDown", team)
    # Measure in the renderer to exclude Playwright round trips.
    page.evaluate("""() => {
        window.openTimes = [];
        let start;
        document.addEventListener('keydown', event => {
            if (event.key === 'Enter' && event.target.matches('.chat-list a')) {
                start = performance.now();
            }
        }, true);
        document.addEventListener('focusin', event => {
            if (event.target.id === 'message-text' && start !== undefined) {
                openTimes.push(performance.now() - start);
                start = undefined;
            }
        });
    }""")
    for _ in range(5):
        press(page, "Enter", editor)
        check_rows(page, 74, 123)
        press(page, "Escape", team)
        press(page, "ArrowDown", other)
        press(page, "Enter", editor)
        expect(page.locator(ROWS)).to_have_count(1)
        press(page, "Escape", other)
        press(page, "ArrowUp", team)
    times = page.evaluate("openTimes")
    assert len(times) == 10, times
    for name, values in (("Team", times[::2]), ("Other", times[1::2])):
        print(
            f"{name} open (n=5): median {median(values):.1f} ms, max {max(values):.1f} ms"
        )
    press(page, "Enter", editor)


def conversation(page):
    editor = page.locator("#message-text")
    press(page, "Shift+Tab", page.locator("#history"))
    press(page, "Home", page.locator(f'{ROWS}[data-id="73"]'))
    check_rows(page, 24, 123)
    expect(page.get_by_role("log")).to_be_empty()
    press(page, "ArrowUp", page.locator(f'{ROWS}[data-id="72"]'))
    press(page, "Enter", editor)
    expect(page.locator("#reply-context")).to_be_visible()
    press(page, "Escape", editor)
    expect(page.locator("#reply-context")).to_be_hidden()
    page.keyboard.type("Keyboard draft")
    page.keyboard.press("Shift+Enter")
    expect(editor).to_have_value("Keyboard draft\n")
    page.keyboard.press("Control+Enter")
    expect(page.locator(ROWS).last).to_contain_text("Keyboard draft")
    expect(editor).to_have_value("")
    expect(editor).to_be_focused()
    press(page, "Alt+ArrowUp", page.locator(ROWS).last)
    press(page, "ArrowDown", editor)


def main():
    with subprocess.Popen(
        ["go", "run", "./scripts/chat-smoke"],
        cwd=ROOT,
        env=dict(os.environ, CGO_ENABLED="0"),
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        text=True,
    ) as fixture:
        base = fixture.stdout.readline().strip()
        if not base:
            raise RuntimeError("Chat fixture failed to start")
        with sync_playwright() as pw:
            browser = pw.chromium.launch(channel="msedge", headless=True)
            page = browser.new_page()
            errors = []
            page.on("pageerror", lambda error: errors.append(str(error)))
            page.goto(base + "/chats")
            issues = audit(page, "chat list")
            navigate(page)
            issues.extend(audit(page, "desktop conversation"))
            conversation(page)
            page.set_viewport_size({"width": 320, "height": 640})
            expect(page.locator("#message-text")).to_be_in_viewport()
            issues.extend(audit(page, "narrow conversation"))
            press(page, "Escape", page.locator('.chat-list a[aria-current="true"]'))
            issues.extend(audit(page, "narrow chat list"))
            browser.close()
    if not os.getenv("AXE_CORE"):
        print("axe-core skipped (AXE_CORE unset)")
    if issues or errors:
        raise SystemExit("\n".join(issues + errors))
    print("Chat accessibility smoke passed")


if __name__ == "__main__":
    main()
