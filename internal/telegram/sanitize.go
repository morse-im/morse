package telegram

import (
	"strings"
	"unicode"
)

// SanitizeTerminal removes control characters that could manipulate a terminal
// or a screen reader. Newlines and tabs are preserved for message transcripts.
func SanitizeTerminal(value string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			return '?'
		}
		if unicode.Is(unicode.Bidi_Control, r) {
			return '?'
		}
		return r
	}, value)
}
