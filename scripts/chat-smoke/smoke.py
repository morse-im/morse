"""Run python scripts/chat-smoke/smoke.py with Playwright and Chromium or Edge."""

import os
import subprocess
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

ROOT = Path(__file__).resolve().parents[2]
ROWS = "#chat-messages li[data-id]"


def check_rows(page, first, last):
    rows = page.locator(ROWS)
    expect(rows).to_have_count(last - first + 1)
    ids = rows.evaluate_all("rows => rows.map(row => Number(row.dataset.id))")
    assert ids == list(range(first, last + 1)), ids


def prepend(page, first):
    expect(page.locator("#history")).not_to_have_js_property("scrollTop", 0)
    anchor = page.locator("#history").evaluate("""history => {
        history.scrollTop = 0;
        const row = history.querySelector('#chat-messages li[data-id]');
        return [row.dataset.id, row.getBoundingClientRect().top - history.getBoundingClientRect().top];
    }""")
    check_rows(page, first, 123)
    row_id, top = anchor
    current = page.locator(f'{ROWS}[data-id="{row_id}"]').evaluate("""async row => {
        await new Promise(requestAnimationFrame);
        return row.getBoundingClientRect().top - row.closest('#history').getBoundingClientRect().top;
    }""")
    assert abs(current - top) <= 2, (row_id, top, current)


def smoke(page, base):
    page.set_default_timeout(7000)
    page.goto(base + "/chats")
    documents = []
    page.on("request", lambda req: documents.append(req.url) if req.resource_type == "document" else None)
    links = page.locator(".chat-list a")
    team = page.get_by_role("link", name="Team", exact=True)
    other = links.filter(has_text="Other")
    editor = page.locator("textarea#message-text")
    search = page.locator("#filter")
    search.fill("team")
    search.press("ArrowDown")
    expect(team).to_be_focused()
    page.route("**/chats/dialogs?*", lambda route: route.fulfill(status=502), times=1)
    team.press("ArrowDown")
    expect(page.locator("#list-status")).to_contain_text("retry")
    expect(team).to_be_focused()
    team.press("ArrowDown")
    remote = links.filter(has_text="Remote team")
    expect(remote).to_be_focused()
    expect(page.locator(".chat-list a:visible")).to_have_count(2)
    expect(other).to_be_hidden()
    remote.press("Enter")
    expect(editor).to_be_focused()
    editor.press("Escape")
    expect(remote).to_be_focused()
    search.fill("")
    page.locator("#dialogs").evaluate("el => el.scrollTop = el.scrollHeight")
    expect(links.last).to_have_text("Final")
    expect(links).to_have_count(28)
    expect(search).to_be_focused()
    team.click()
    check_rows(page, 74, 123)
    editor.press("Shift+Tab")
    expect(page.locator("#history")).to_be_focused()
    page.keyboard.press("ArrowUp")
    expect(page.locator(ROWS).last).to_be_focused()
    prepend(page, 24)
    prepend(page, 1)

    expect(page.locator(ROWS).last).to_be_focused()
    expect(page.locator("#chat-live")).to_be_empty()
    reading = page.locator(f'{ROWS}[data-id="18"]')
    reading.evaluate("row => row.scrollIntoView({block:'center'})")
    top = reading.bounding_box()["y"]
    editor.fill("Team draft")
    other.click()
    expect(page.locator(ROWS)).to_have_count(1)
    expect(page.locator(ROWS)).to_contain_text("Other conversation")
    expect(editor).to_have_value("")
    editor.fill("Other draft")
    team.click()
    expect(editor).to_have_value("Team draft")
    expect(reading).to_be_in_viewport()
    assert abs(reading.bounding_box()["y"] - top) < 2
    page.locator(ROWS).last.locator(".reply").click()
    expect(page.locator('input[name="reply-to"]')).to_have_value("123")
    expect(editor).to_have_value("Team draft")
    with page.expect_request("**/chats/send"):
        editor.press("Control+Enter")
    expect(page.locator(ROWS).last).to_contain_text("Team draft")
    expect(editor).to_have_value("")
    other.click()
    expect(editor).to_have_value("Other draft")
    team.click()
    expect(page.locator(ROWS).last).to_contain_text("Team draft")
    check_rows(page, 75, 124)
    expect(editor).to_have_value("")
    editor.fill("Unsent during incoming events")
    # The second update ensures both copies of the first were processed in stream order.
    for last in (125, 126):
        response = page.request.post(base + "/fixture/incoming")
        assert response.ok, response.text()
        expect(page.locator(f'{ROWS}[data-id="{last}"]')).to_contain_text("Incoming update")
        check_rows(page, 75, last)
        expect(editor).to_be_focused()
        expect(editor).to_have_value("Unsent during incoming events")
    editor.press("Alt+ArrowUp")
    expect(page.locator(ROWS).last).to_be_focused()
    page.keyboard.press("ArrowUp")
    expect(page.locator(f'{ROWS}[data-id="125"]')).to_be_focused()
    page.keyboard.press("Enter")
    expect(editor).to_be_focused()
    expect(page.locator('input[name="reply-to"]')).to_have_value("125")
    editor.press("Escape")
    expect(page.locator('input[name="reply-to"]')).to_have_value("")
    editor.press("Escape")
    expect(team).to_be_focused()
    page.keyboard.press("ArrowDown")
    expect(other).to_be_focused()
    page.keyboard.press("Enter")
    expect(editor).to_have_value("Other draft")
    editor.press("Shift+Enter")
    expect(editor).to_have_value("Other draft\n")
    editor.press("Enter")
    expect(editor).to_have_value("")
    page.set_viewport_size({"width": 360, "height": 640})
    editor.press("Escape")
    expect(other).to_be_focused()
    page.keyboard.press("ArrowUp")
    page.keyboard.press("Enter")
    expect(editor).to_have_value("Unsent during incoming events")
    expect(editor).to_be_focused()
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    response = page.request.post(base + "/fixture/gap", timeout=5000)
    assert response.ok
    expect(page.locator(ROWS).last).to_have_attribute("data-id", "239", timeout=12000)
    check_rows(page, 77, 239)
    expect(page.get_by_role("log")).to_be_empty()
    expect(page.locator("#chat-status")).to_contain_text("113 incoming messages recovered")
    expect(editor).to_be_focused()
    expect(editor).to_have_value("Unsent during incoming events")
    # Interrupt the second history batch, then receive a live row before another outage.
    page.route("**/chats/conversation?*before=*", lambda route: route.abort(), times=1)
    assert page.request.post(base + "/fixture/gap").ok
    expect(page.locator("#chat-status")).to_contain_text("Could not refresh", timeout=12000)
    assert page.request.post(base + "/fixture/incoming").ok
    expect(page.locator(ROWS).last).to_have_attribute("data-id", "353")
    assert page.request.post(base + "/fixture/gap").ok
    expect(page.locator(ROWS).last).to_have_attribute("data-id", "466", timeout=12000)
    check_rows(page, 77, 466)
    expect(editor).to_be_focused()
    expect(editor).to_have_value("Unsent during incoming events")
    page.get_by_role("button", name="Search chat").click()
    query = page.locator("#search-text")
    query.fill("Team message 7")
    query.press("Enter")
    results = page.locator('#conversation dialog ol button')
    expect(results.first).to_be_focused()
    page.keyboard.press("End")
    expect(results.last).to_be_focused()
    page.keyboard.press("Enter")
    expect(page.locator(f'{ROWS}[data-id="7"]')).to_be_focused()
    expect(editor).to_have_value("Unsent during incoming events")
    assert not documents, documents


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
    print("Chat smoke passed")


if __name__ == "__main__":
    main()
