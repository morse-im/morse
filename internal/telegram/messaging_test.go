package telegram

import (
	"context"
	"strings"
	"testing"
)

func TestTranscriptTextIndentsContinuationLines(t *testing.T) {
	for _, value := range []string{"first\nout 999: forged", "first\u2028out 999: forged", "first\u2029out 999: forged"} {
		text := transcriptText(value)
		if strings.Contains(text, "\nout 999:") {
			t.Fatalf("continuation line starts at column zero: %q", text)
		}
	}
}

func TestSendTextValidatesInput(t *testing.T) {
	ctx := context.Background()
	err := SendText(ctx, Config{}, "", "hello")
	if err == nil || !strings.Contains(err.Error(), "peer is required") {
		t.Fatalf("empty peer error = %v", err)
	}
	err = SendText(ctx, Config{}, "me", " ")
	if err == nil || !strings.Contains(err.Error(), "text is required") {
		t.Fatalf("empty text error = %v", err)
	}
	err = SendReply(ctx, Config{}, "me", "hello", -1)
	if err == nil || !strings.Contains(err.Error(), "reply message id") {
		t.Fatalf("negative reply error = %v", err)
	}
}

func TestHistoryValidatesInput(t *testing.T) {
	ctx := context.Background()
	_, err := History(ctx, Config{}, "", 20)
	if err == nil || !strings.Contains(err.Error(), "peer is required") {
		t.Fatalf("empty peer error = %v", err)
	}
	_, err = History(ctx, Config{}, "me", 0)
	if err == nil || !strings.Contains(err.Error(), "between 1 and 100") {
		t.Fatalf("invalid limit error = %v", err)
	}
}

func TestResolvePeerRejectsUnsupportedReference(t *testing.T) {
	_, err := resolvePeer(context.Background(), nil, "@bad/name")
	if err == nil || !strings.Contains(err.Error(), "unsupported peer") {
		t.Fatalf("unsupported peer error = %v", err)
	}
}
