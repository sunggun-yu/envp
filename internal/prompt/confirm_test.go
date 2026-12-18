package prompt

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPromptConfirm(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{input: "y\n", want: true},
		{input: "Y\n", want: true},
		{input: "yes\n", want: true},
		{input: "Yes\n", want: true},
		{input: "yeah\n", want: true},
		{input: "  y  \n", want: true},
		{input: "y", want: true}, // no newline at the end of input
		{input: "n\n", want: false},
		{input: "no\n", want: false},
		{input: "some message\n", want: false},
		{input: "\n", want: false},
		{input: "", want: false}, // stdin closed
		{input: "yy\n", want: false},
		{input: "n\ny\n", want: false}, // only the first line counts
	}
	for _, tt := range tests {
		t.Run(strings.ReplaceAll(tt.input, "\n", `\n`), func(t *testing.T) {
			var out bytes.Buffer
			p := NewPromptConfirm("Delete profile a")
			p.SetIn(strings.NewReader(tt.input))
			p.SetOut(&out)

			assert.Equal(t, tt.want, p.Prompt())
			assert.Equal(t, "Delete profile a [y/N]: ", out.String())
		})
	}
}

func TestPromptConfirmNilDefaults(t *testing.T) {
	p := NewPromptConfirm("label")
	p.SetIn(nil)
	p.SetOut(nil)
	assert.NotNil(t, p.in)
	assert.NotNil(t, p.out)
}
