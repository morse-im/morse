package telegram

import (
	"bufio"
	"context"
	"os"
	"strings"
	"testing"

	"github.com/gotd/td/tg"
)

func TestCodeTrimsAndPasswordPreservesSpaces(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader(" 123456 \n  pass phrase  \n"))
	prompter := &TerminalPrompter{out: &strings.Builder{}, reader: reader}

	code, err := prompter.Code(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if code != "123456" {
		t.Fatalf("code = %q, want %q", code, "123456")
	}

	password, err := prompter.Password(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if password != "  pass phrase  " {
		t.Fatalf("password = %q, want surrounding spaces preserved", password)
	}
}

func TestCodeExplainsDeliveryChannelAndTimeout(t *testing.T) {
	sent := &tg.AuthSentCode{Type: &tg.AuthSentCodeTypeSMS{}}
	sent.SetTimeout(60)
	message := sentCodeMessage(sent)
	if !strings.Contains(message, "SMS") || !strings.Contains(message, "60") {
		t.Fatalf("message = %q, want SMS and timeout", message)
	}
}

func TestSecretRefusedWithoutTerminalEchoControl(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "not-a-terminal")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	prompter := &TerminalPrompter{
		out:    &strings.Builder{},
		reader: bufio.NewReader(strings.NewReader("secret\n")),
		stdin:  file,
	}
	_, err = prompter.Password(context.Background())
	if err == nil || !strings.Contains(err.Error(), "refusing to read a secret") {
		t.Fatalf("error = %v, want explicit refusal", err)
	}
}

func TestEmptySecretIsRejected(t *testing.T) {
	prompter := &TerminalPrompter{out: &strings.Builder{}, reader: bufio.NewReader(strings.NewReader("\n"))}
	_, err := prompter.Password(context.Background())
	if err == nil {
		t.Fatal("empty password should fail")
	}
}
