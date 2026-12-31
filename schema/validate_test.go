package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
		noLeak  string // substring that must NOT appear in the error message
	}{
		{
			name: "valid config",
			yaml: "profiles:\n  dev:\n    desc: dev\n    env:\n      - name: FOO\n        value: bar\n",
		},
		{
			name: "empty document",
			yaml: "",
		},
		{
			name: "valid config with anchors and merge keys",
			yaml: `commons:
  proxy: &proxy
    name: HTTPS_PROXY
    value: http://proxy:3128
profiles:
  dev:
    env:
      - <<: *proxy
      - name: FOO
        value: bar
`,
		},
		{
			name:    "invalid field name",
			yaml:    "profiles:\n  dev:\n    init_script: super-secret-value\n",
			wantErr: true,
			noLeak:  "super-secret-value",
		},
		{
			name:    "invalid env var name",
			yaml:    "profiles:\n  dev:\n    env:\n      - name: 1BAD\n        value: super-secret-token\n",
			wantErr: true,
			noLeak:  "super-secret-token",
		},
		{
			name:    "missing env name",
			yaml:    "profiles:\n  dev:\n    env:\n      - value: super-secret-token\n",
			wantErr: true,
			noLeak:  "super-secret-token",
		},
		{
			name:    "missing init-script run",
			yaml:    "profiles:\n  dev:\n    init-script:\n      - echo secret-cmd\n",
			wantErr: true,
			noLeak:  "secret-cmd",
		},
		{
			name:    "invalid YAML syntax",
			yaml:    "profiles: [\n  secret-token\n",
			wantErr: true,
			noLeak:  "secret-token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]byte(tt.yaml))
			if tt.wantErr {
				assert.Error(t, err)
				if tt.noLeak != "" {
					assert.NotContains(t, err.Error(), tt.noLeak)
				}
				return
			}
			assert.NoError(t, err)
		})
	}
}
