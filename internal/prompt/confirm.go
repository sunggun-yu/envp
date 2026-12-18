package prompt

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// PromptConfirm asks a y/N question and reads one line of answer
type PromptConfirm struct {
	label string
	in    io.Reader
	out   io.Writer
}

// NewPromptConfirm create new PromptConfirm. it reads from os.Stdin and
// writes the question to os.Stderr, so stdout stays clean
func NewPromptConfirm(label string) PromptConfirm {
	return PromptConfirm{
		label: label,
		in:    os.Stdin,
		out:   os.Stderr,
	}
}

// SetIn sets the source for input data
// If in is nil, os.Stdin is used.
func (p *PromptConfirm) SetIn(in io.Reader) {
	if in == nil {
		in = os.Stdin
	}
	p.in = in
}

// SetOut sets where the question is written
// If out is nil, os.Stderr is used.
func (p *PromptConfirm) SetOut(out io.Writer) {
	if out == nil {
		out = os.Stderr
	}
	p.out = out
}

// Prompt ask confirmation of y/N. only y, yes and yeah (any case) are true;
// anything else, an empty line or no input at all is false
func (p *PromptConfirm) Prompt() bool {
	fmt.Fprintf(p.out, "%s [y/N]: ", p.label)
	answer, _ := bufio.NewReader(p.in).ReadString('\n')
	answer = strings.TrimSpace(answer)
	for _, y := range []string{"y", "yes", "yeah"} {
		if strings.EqualFold(y, answer) {
			return true
		}
	}
	return false
}
