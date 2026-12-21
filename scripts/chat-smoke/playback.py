"""Exercise native voice controls with synthetic audio in Chromium or Edge."""

import base64
import io
import wave
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

from accessibility import audit

SCRIPT = Path(__file__).resolve().parents[2] / 'web/static/playback.js'


def smoke(page):
    buffer = io.BytesIO()
    with wave.open(buffer, 'wb') as audio:
        audio.setparams((1, 2, 48000, 0, 'NONE', 'NONE'))
        audio.writeframes(bytes(48000 * 2 * 12))
    url = 'data:audio/wav;base64,' + base64.b64encode(buffer.getvalue()).decode()
    page.set_default_timeout(4000)
    page.set_content('<html lang="en"><head><title>Voice playback</title></head><body><main aria-label="Voice playback"><h1>Voice playback</h1><ol id="chat-messages"><li>Text</li><li data-audio-url="' + url + '"></li></ol></main></body></html>')
    page.evaluate('''() => {
        document.querySelector('ol').onkeydown = event => {
            if (event.key === 'ArrowDown') event.preventDefault();
        };
    }''')
    page.add_script_tag(path=SCRIPT)
    player = page.get_by_label('Voice message', exact=True)
    expect(player).to_have_js_property('paused', True)
    expect(player).to_have_js_property('autoplay', False)
    page.keyboard.press('Tab')
    expect(player).to_be_focused()
    page.keyboard.press('Space')
    page.wait_for_function("document.querySelector('audio').currentTime > 0")
    page.keyboard.press('Space')
    expect(player).to_have_js_property('paused', True)
    position = player.evaluate('audio => audio.currentTime')
    page.keyboard.press('ArrowRight')
    assert player.evaluate('audio => audio.currentTime') > position
    page.keyboard.press('ArrowLeft')
    assert player.evaluate('audio => audio.currentTime') <= position + 0.01
    speed = page.get_by_role('combobox', name='Playback speed')
    speed.press('ArrowDown')
    assert player.evaluate('audio => audio.playbackRate') > 1
    expect(player).to_have_js_property('paused', True)
    page.locator('ol').evaluate('list => list.append(list.lastElementChild.cloneNode(false))')
    expect(player).to_have_count(2)
    expect(player.last).to_have_js_property('paused', True)
    issues = audit(page, "voice playback")
    if issues:
        raise SystemExit("\n".join(issues))


if __name__ == '__main__':
    with sync_playwright() as pw:
        channel = 'chromium' if Path(pw.chromium.executable_path).exists() else 'msedge'
        browser = pw.chromium.launch(channel=channel)
        try:
            smoke(browser.new_page())
        finally:
            browser.close()
    print('Playback smoke passed')
