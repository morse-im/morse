# Accessibility contract

Accessibility is the product requirement. A feature that cannot be used with a screen reader and
a keyboard is not finished, regardless of how it looks.

The target is WCAG 2.2 AA as a floor, plus the practical behavior described below.

## Keyboard

- Every interactive element is reachable with Tab and operable with standard keys.
- The tab order follows the visual and reading order.
- Focus is always visible; `:focus-visible` is never removed.
- No focus traps. Modal dialogs close with Escape and return focus to the element that opened them.
- After sending a message, focus returns to the composer.
- Single-key shortcuts are not active while the user is typing in a text field.
- Shortcuts are documented in the interface and can be changed or disabled.

## Semantics

- One `<h1>` per page and a heading outline without skipped levels.
- `header`, `nav`, `main` and `footer` landmarks; a skip link before the navigation.
- Real `<button>`, `<a>`, `<input>`, `<select>` and `<textarea>` elements.
- Every input has a visible `<label>`; placeholders are never the only label.
- Lists of chats and messages are marked up as lists.
- Images have alt text; decorative images use empty alt text.
- No canvas-based controls and no clickable `div`s.

## Announcements

- The open conversation is a `role="log"` region with `aria-live="polite"` and
  `aria-relevant="additions"`.
- A new message announces its author and time; the message text follows in reading order.
- Incoming messages never move focus away from the composer.
- Errors are announced through an assertive live region.
- Connection and sync status use a polite live region.
- Status is never conveyed by color alone.
- Loading states announce that work is in progress and when it finishes.

## Forms and authentication

- Phone number, login code and 2FA password are plain labeled inputs with clear instructions.
- The login code field accepts paste and does not split the code into separate boxes.
- Validation errors are associated with their fields through `aria-describedby` and announced.
- The submit button reports progress and cannot be submitted twice accidentally.
- QR login, if added, is an alternative, never the only way to sign in.

## Messages and media

- Voice messages use native `<audio controls>` or equivalent accessible buttons with names.
- Play, pause, seek and speed are keyboard operable.
- Duration, sender and date are available as text.
- Attachment names are announced; downloads report progress and completion.
- Links are real links and open predictably.

## Visual

- Light, dark and high-contrast themes.
- Support for Windows forced-colors mode.
- Text scales to 200% without loss of content or function; sizes use `rem`.
- Motion respects `prefers-reduced-motion`.
- Touch and click targets are large enough for low-vision users.

## Speech output

This is the target contract for the UI. Read-aloud is available through `morse speech` and
the chat controls (Alt+R / Alt+Shift+R and **Chat tools**) in both shells. Pause/resume, rate,
volume and voice settings are shown only when the active backend advertises them; when a
screen reader owns those settings the chat says so. Per-account auto-read of incoming live
messages can be paused or resumed per chat from Chat tools. The message-actions dialog offers
**Read aloud from here**, which announces that reading started through the chat status. Queue
and richer automatic rules remain planned.

- Read-aloud uses Prism, which routes speech to the user's active screen reader or system TTS.
- Prism is the only speech backend. There is no Web Speech or browser-TTS fallback.
- Read-aloud never replaces or fights with the screen reader.
- When the backend is a screen reader, it owns rate, volume, voice and queueing. MORSE shows
  "controlled by NVDA/JAWS" instead of controls that cannot work.
- Screen-reader announcements go through `prism_backend_output`, so braille users receive them
  too. Standalone TTS backends use `prism_backend_speak`.
- Rate, volume and voice controls are enabled only when the backend advertises the matching Prism
  feature bit. Unsupported calls return `ErrNotImplemented`; they are never treated as crashes.
- Voice enumeration is offered only for TTS backends that support it; NVDA returns
  `NOT_IMPLEMENTED`.
- The app announces when Prism or its backend is unavailable and keeps the rest of the UI usable.

## Native Windows shell

- Wails v3 must use windowed WebView2 hosting. Visual hosting can place the page incorrectly in
  the UIA tree; keep `UseVisualHosting=false` and `WebView2CompositionHosting=false`.
- Do not enable `--force-renderer-accessibility`. Chromium's normal on-demand accessibility
  activation is required.
- Test focus in and out of the WebView after Alt+Tab, minimize/restore, tray Show, and a second
  instance. Wails v3.1 restores WebView focus on activation; verify it with NVDA and Narrator.
- Wails injects its runtime after navigation, so the UI uses HTTP and SSE, not Wails events at
  document start.
- Native notifications must be sent from a dedicated worker goroutine; sending on the UI thread
  can fail with `RoInitialize: Cannot change thread mode after it is set`.

## Anti-patterns

- Accessibility overlays and "screen reader mode" toggles.
- `aria-hidden` on focusable content.
- `opacity: 0` used to hide things that should be gone.
- Placeholder-only labels.
- Custom widgets without roles, states and keyboard behavior.
- Toast messages that disappear before they can be read.
- Autoplay audio or unexpected focus changes.

## Testing

Manual testing is required for every release:

| Environment | What to check |
| --- | --- |
| Windows + NVDA + Edge | Full MVP scenario, live regions, focus after updates |
| Windows + Narrator + Edge | Same scenario, different verbosity settings |
| Windows + Prism | Read-aloud routing, output/braille path and interruption |
| Windows + NVDA + Wails shell | Focus after Alt+Tab, tray, second instance, live regions |
| macOS + VoiceOver + Safari | Planned target |
| Linux + Orca + Chromium | Later target; document known limits |

Automated checks (current):

- `scripts/chat-smoke/accessibility.py` runs keyboard-only smoke checks and optional axe-core
  (set `AXE_CORE` to a local `axe.min.js`) across desktop and narrow list/conversation states;
- `scripts/chat-smoke/smoke.py`, `actions.py`, `drafts.py`, `shortcuts.py`, `accounts.py`,
  `playback.py` and `voice.py` exercise flows in Edge/Chromium; when `AXE_CORE` is set they
  audit with axe-core:
  `accessibility.py` (chat list and desktop/narrow conversations), `actions.py` (edit dialog,
  edit-history list and preserved deleted message), `accounts.py` (accounts page and confirmed
  removal), `drafts.py` (draft with reply target), `shortcuts.py` (keyboard shortcuts dialog
  and conversation after shortcuts), `voice.py` (voice preview and sent state) and
  `playback.py` (voice playback controls);
- HTML validation and heading-order checks for the remaining screens (home, live demo and
  search dialog) remain planned;
- no accessibility regressions in component tests.

A pull request that changes the interface should state which screen reader and browser were used
for testing, or explain why manual testing was not possible.
