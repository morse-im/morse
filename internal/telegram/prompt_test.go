package telegram

import (
	"bufio"
	"context"
	"strings"
	"testing"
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

func TestEmptySecretIsRejected(t *testing.T) {
	prompter := &TerminalPrompter{out: &strings.Builder{}, reader: bufio.NewReader(strings.NewReader("\n"))}
	_, err := prompter.Password(context.Background())
	if err == nil {
		t.Fatal("empty password should fail")
	}
}
