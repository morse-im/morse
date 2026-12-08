package telegram

import "testing"

func TestSanitizeLine(t *testing.T) {
	if got := SanitizeLine("a\nb\tc"); got != "a?b?c" {
		t.Fatalf("SanitizeLine() = %q, want %q", got, "a?b?c")
	}
}

func TestSanitizeTerminal(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "plain", input: testHello, want: testHello},
		{name: "newline and tab", input: "a\nb\tc", want: "a\nb\tc"},
		{name: "escape sequence", input: "\x1b[2J", want: "?[2J"},
		{name: "osc", input: "x\x1b]0;title\x07y", want: "x?]0;title?y"},
		{name: "bidi", input: "a\u202eb", want: "a?b"},
		{name: "lrm and rlm", input: "\u200eabc\u200f", want: "?abc?"},
		{name: "line and paragraph separators", input: "a\u2028b\u2029c", want: "a?b?c"},
		{name: "c1", input: "a\u009bb", want: "a?b"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SanitizeTerminal(test.input); got != test.want {
				t.Fatalf("SanitizeTerminal(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}
