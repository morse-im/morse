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
	"golang.org/x/term"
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
	stdin  *os.File
}

// NewTerminalPrompter returns a prompter connected to stdin and stderr.
func NewTerminalPrompter() *TerminalPrompter {
	return &TerminalPrompter{
		out:    os.Stderr,
		reader: bufio.NewReader(os.Stdin),
		stdin:  os.Stdin,
	}
}

// Phone asks for the account phone number in international format.
func (p *TerminalPrompter) Phone(context.Context) (string, error) {
	return p.ask("Phone number (international format, e.g. +15551234567): ", true)
}

// Code asks for the login code Telegram sent.
func (p *TerminalPrompter) Code(context.Context, *tg.AuthSentCode) (string, error) {
	return p.askSecret("Login code: ", true)
}

// Password asks for the two-step verification password when required.
func (p *TerminalPrompter) Password(context.Context) (string, error) {
	return p.askSecret("Two-step verification password: ", false)
}

func (p *TerminalPrompter) ask(label string, trim bool) (string, error) {
	_, err := fmt.Fprint(p.out, label)
	if err != nil {
		return "", err
	}
	line, err := p.reader.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	answer := strings.TrimSuffix(line, "\n")
	answer = strings.TrimSuffix(answer, "\r")
	if trim {
		answer = strings.TrimSpace(answer)
	}
	if answer == "" {
		return "", errors.New("empty answer")
	}
	return answer, nil
}

func (p *TerminalPrompter) askSecret(label string, trim bool) (string, error) {
	if p.stdin == nil || !term.IsTerminal(int(p.stdin.Fd())) {
		return p.ask(label, trim)
	}
	_, err := fmt.Fprint(p.out, label)
	if err != nil {
		return "", err
	}
	data, err := term.ReadPassword(int(p.stdin.Fd()))
	_, _ = fmt.Fprintln(p.out)
	if err != nil {
		return "", err
	}
	answer := string(data)
	if trim {
		answer = strings.TrimSpace(answer)
	}
	if answer == "" {
		return "", errors.New("empty answer")
	}
	return answer, nil
}
