package telegram

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/gotd/td/tg"
)

// Prompter asks for the values Telegram needs during an interactive login.
type Prompter interface {
	Phone(ctx context.Context) (string, error)
	Code(ctx context.Context, sentCode *tg.AuthSentCode) (string, error)
	Password(ctx context.Context) (string, error)
}

// TerminalPrompter reads answers from a terminal or pipe.
type TerminalPrompter struct {
	out    io.Writer
	reader *bufio.Reader
}

// NewTerminalPrompter returns a prompter connected to stdin and stderr.
func NewTerminalPrompter() *TerminalPrompter {
	return &TerminalPrompter{
		out:    os.Stderr,
		reader: bufio.NewReader(os.Stdin),
	}
}

// Phone asks for the account phone number in international format.
func (p *TerminalPrompter) Phone(context.Context) (string, error) {
	return p.ask("Phone number (international format, e.g. +15551234567): ")
}

// Code asks for the login code Telegram sent.
func (p *TerminalPrompter) Code(context.Context, *tg.AuthSentCode) (string, error) {
	return p.ask("Login code: ")
}

// Password asks for the two-step verification password when required.
func (p *TerminalPrompter) Password(context.Context) (string, error) {
	return p.ask("Two-step verification password: ")
}

func (p *TerminalPrompter) ask(label string) (string, error) {
	_, err := fmt.Fprint(p.out, label)
	if err != nil {
		return "", err
	}
	line, err := p.reader.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	answer := strings.TrimSpace(line)
	if answer == "" {
		return "", errors.New("empty answer")
	}
	return answer, nil
}
