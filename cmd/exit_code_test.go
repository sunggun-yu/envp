package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

// runShell runs a shell script and returns the error from exec
func runShell(t *testing.T, script string) error {
	t.Helper()
	return exec.Command("/bin/sh", "-c", script).Run()
}

func TestHandleError(t *testing.T) {
	notFound := exec.Command("envp-command-that-does-not-exist").Run()

	tests := []struct {
		name       string
		err        error
		wantCode   int
		wantOutput string // substring expected in the printed message, empty means nothing printed
	}{
		{name: "no error", err: nil, wantCode: 0},
		{name: "command exits 7", err: runShell(t, "exit 7"), wantCode: 7},
		{name: "command exits 255", err: runShell(t, "exit 255"), wantCode: 255},
		{name: "command killed by SIGTERM", err: runShell(t, "kill -TERM $$"), wantCode: 128 + 15},
		{name: "wrapped exit status is reported", err: fmt.Errorf("init-script error: %w", runShell(t, "exit 4")), wantCode: 4, wantOutput: "init-script error"},
		{name: "command not found", err: notFound, wantCode: 127, wantOutput: "envp-command-that-does-not-exist"},
		{name: "envp error", err: errors.New("profile meow is not existing"), wantCode: 1, wantOutput: "profile meow is not existing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			code := handleError(&out, tt.err)
			assert.Equal(t, tt.wantCode, code)
			if tt.wantOutput == "" {
				assert.Empty(t, out.String())
			} else {
				assert.Contains(t, out.String(), tt.wantOutput)
			}
		})
	}
}
