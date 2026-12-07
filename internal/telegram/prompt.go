package telegram

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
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

// TerminalPrompter reads answers from the terminal. Tests may use a reader-only value.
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
func (p *TerminalPrompter) Phone(ctx context.Context) (string, error) {
	return p.ask(ctx, "Phone number (international format, e.g. +15551234567): ", true)
}

// Code asks for the login code Telegram sent and explains the delivery channel.
func (p *TerminalPrompter) Code(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
	_, err := fmt.Fprintln(p.out, sentCodeMessage(sentCode))
	if err != nil {
		return "", err
	}
	return p.askSecret(ctx, "Login code: ", true)
}

// Password asks for the two-step verification password when required.
func (p *TerminalPrompter) Password(ctx context.Context) (string, error) {
	return p.askSecret(ctx, "Two-step verification password: ", false)
}

const sentBySMS = "Telegram sent the code by SMS."

var sentCodeChannels = map[reflect.Type]string{
	reflect.TypeFor[*tg.AuthSentCodeTypeApp]():         "Telegram sent the code to your other signed-in device.",
	reflect.TypeFor[*tg.AuthSentCodeTypeSMS]():         sentBySMS,
	reflect.TypeFor[*tg.AuthSentCodeTypeFragmentSMS](): sentBySMS,
	reflect.TypeFor[*tg.AuthSentCodeTypeSMSWord]():     sentBySMS,
	reflect.TypeFor[*tg.AuthSentCodeTypeSMSPhrase]():   sentBySMS,
	reflect.TypeFor[*tg.AuthSentCodeTypeCall]():        "Telegram is calling your phone with the code.",
	reflect.TypeFor[*tg.AuthSentCodeTypeFlashCall]():   "Telegram is placing a flash call; the code is in the calling number.",
	reflect.TypeFor[*tg.AuthSentCodeTypeMissedCall]():  "Telegram is placing a missed call; the code is the last digits of the number.",
	reflect.TypeFor[*tg.AuthSentCodeTypeEmailCode]():   "Telegram sent the code to your email.",
	reflect.TypeFor[*tg.AuthSentCodeTypeFirebaseSMS](): "Telegram sent the code by SMS through the Android verification service.",
}

func sentCodeMessage(sentCode *tg.AuthSentCode) string {
	if sentCode == nil {
		return "Telegram sent a login code. Check your Telegram app or phone."
	}
	message := sentCodeChannels[reflect.TypeOf(sentCode.Type)]
	if message == "" {
		message = "Telegram sent a login code. Check your Telegram app or phone."
	}
	timeout, ok := sentCode.GetTimeout()
	if ok && timeout > 0 {
		message += fmt.Sprintf(" It expires in %d seconds.", timeout)
	}
	return message
}

func (p *TerminalPrompter) ask(ctx context.Context, label string, trim bool) (string, error) {
	ctxErr := ctx.Err()
	if ctxErr != nil {
		return "", ctxErr
	}
	_, err := fmt.Fprint(p.out, label)
	if err != nil {
		return "", err
	}
	line, err := p.readLine(ctx)
	if err != nil {
		return "", err
	}
	return cleanAnswer(line, trim)
}

func (p *TerminalPrompter) requireTerminal() error {
	if p.stdin == nil {
		return nil
	}
	if !term.IsTerminal(int(p.stdin.Fd())) {
		return errors.New("telegram: refusing to read a secret without terminal echo control; run login in Windows Terminal, PowerShell or a real TTY")
	}
	return nil
}

func (p *TerminalPrompter) askSecret(ctx context.Context, label string, trim bool) (string, error) {
	ctxErr := ctx.Err()
	if ctxErr != nil {
		return "", ctxErr
	}
	if p.stdin == nil {
		return p.ask(ctx, label, trim)
	}
	termErr := p.requireTerminal()
	if termErr != nil {
		return "", termErr
	}
	_, err := fmt.Fprint(p.out, label)
	if err != nil {
		return "", err
	}
	return p.readSecret(ctx, trim)
}

func (p *TerminalPrompter) readSecret(ctx context.Context, trim bool) (string, error) {
	type secretResult struct {
		data []byte
		err  error
	}
	result := make(chan secretResult, 1)
	go func() {
		data, readErr := term.ReadPassword(int(p.stdin.Fd()))
		result <- secretResult{data: data, err: readErr}
	}()
	select {
	case <-ctx.Done():
		// Do not race the goroutine that owns the no-echo terminal mode.
		// Waiting for ReadPassword to return guarantees its deferred restore
		// runs before the process exits.
		_, _ = fmt.Fprintln(p.out)
		_, _ = fmt.Fprintln(p.out, "Cancelled; press Enter to restore the terminal.")
		<-result
		return "", ctx.Err()
	case answer := <-result:
		_, _ = fmt.Fprintln(p.out)
		if answer.err != nil {
			return "", answer.err
		}
		return cleanAnswer(string(answer.data), trim)
	}
}

func (p *TerminalPrompter) readLine(ctx context.Context) (string, error) {
	type lineResult struct {
		line string
		err  error
	}
	result := make(chan lineResult, 1)
	go func() {
		line, readErr := p.reader.ReadString('\n')
		result <- lineResult{line: line, err: readErr}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case answer := <-result:
		if answer.err != nil && answer.line == "" {
			return "", answer.err
		}
		return answer.line, nil
	}
}

func cleanAnswer(line string, trim bool) (string, error) {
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
