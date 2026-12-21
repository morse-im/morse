"""Record a synthetic microphone, send to the fixture and decode the resulting Ogg."""
import subprocess
from pathlib import Path

from playwright.sync_api import expect, sync_playwright
from smoke import ROOT
from accessibility import audit


def verify(page, base):
    page.goto(base + '/chats?peer=%40team')
    editor = page.locator('#message-text')
    editor.fill('Preserve this text')
    page.get_by_text('Record voice note', exact=True).click()
    stop = page.get_by_text('Stop recording', exact=True)
    expect(stop).to_be_focused()
    page.evaluate('''async () => {
        const ctx = new AudioContext();
        await ctx.resume();
        const start = ctx.currentTime;
        while (ctx.currentTime - start < 0.4) await new Promise(requestAnimationFrame);
        await ctx.close();
    }''')
    stop.press('Enter')
    expect(page.locator('audio[aria-label="Voice note preview"]')).to_be_visible()
    issues = audit(page, "voice note preview")
    with page.expect_response('**/chats/voice') as sent:
        page.get_by_text('Send voice note', exact=True).click()
    assert sent.value.status == 204, sent.value.status
    player = page.locator('#chat-messages audio').last
    expect(player).to_be_visible()
    player.evaluate('async audio => { audio.muted = true; await audio.play(); }')
    page.wait_for_function('document.querySelector("#chat-messages audio").currentTime > 0')
    expect(editor).to_have_value('Preserve this text')
    expect(editor).to_be_focused()
    microphone = page.get_by_label('Microphone')
    expect(microphone).to_be_visible()
    expect(microphone).to_be_enabled()
    expect(microphone.locator('option')).not_to_have_count(0)
    issues.extend(audit(page, "voice note sent"))
    if issues:
        raise SystemExit("\n".join(issues))


if __name__ == '__main__':
    with subprocess.Popen(['go', 'run', './scripts/chat-smoke'], cwd=ROOT, stdin=subprocess.PIPE,
                          stdout=subprocess.PIPE, text=True) as fixture, sync_playwright() as pw:
        channel = 'chromium' if Path(pw.chromium.executable_path).exists() else 'msedge'
        browser = pw.chromium.launch(channel=channel, args=['--use-fake-device-for-media-stream',
                                                           '--use-fake-ui-for-media-stream'])
        try:
            verify(browser.new_page(), fixture.stdout.readline().strip())
        finally:
            browser.close()
    print('Voice note round trip passed')