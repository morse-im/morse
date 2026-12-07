package telegram

import (
	"strings"
	"unicode"
)

// SanitizeTerminal removes control characters that could manipulate a terminal
// or a screen reader. Newlines and tabs are preserved for message transcripts.
func SanitizeTerminal(value string) string {
	return strings.Map(terminalRune, value)
}

// SanitizeLine removes newlines and tabs as well, for chat titles and names.
func SanitizeLine(value string) string {
	return strings.Map(lineRune, value)
}

func terminalRune(r rune) rune {
	if r == '\n' || r == '\t' {
		return r
	}
	return safeRune(r)
}

func lineRune(r rune) rune {
	if r == '\n' || r == '\t' {
		return '?'
	}
	return safeRune(r)
}

func safeRune(r rune) rune {
	if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
		return '?'
	}
	if r == '\u2028' || r == '\u2029' || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
		return '?'
	}
	if unicode.Is(unicode.Bidi_Control, r) {
		return '?'
	}
	return r
}
