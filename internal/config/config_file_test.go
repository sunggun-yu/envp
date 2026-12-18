package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// perform test within single process but multi thread operation
func TestConfigFile(t *testing.T) {

	// assert
	assert := assert.New(t)

	testFile := "./testdata/multi-thread-test.yaml"
	defer os.Remove(testFile) // remove file after testing

	// when create ConfigFile by NewConfigFile
	cf, err := NewConfigFile(testFile)
	assert.NoError(err, "error should not occurred")
	assert.NotNil(cf, "it should not be nil")

	// when perform read/write config concurrently
	cases := 100
	var wg sync.WaitGroup
	for i := 1; i <= cases; i++ {
		wg.Add(1)
		// add profile as much as number of cases concurrently
		go func(n int) {
			c, err := cf.Read()

			assert.NoError(err, "error should not occurred on read operation")

			c.SetDefault(strconv.Itoa(n)) // it may not guarantee the order
			c.SetProfile(fmt.Sprintf("hello.world-%v", n), Profile{
				Desc: strconv.Itoa(n),
				Env: Envs{
					{Name: "VAR", Value: strconv.Itoa(n)},
				},
			})
			// when perform right after update config
			err = cf.Save()
			assert.NoError(err, "error should not occurred on save")
			wg.Done()
		}(i)
	}
	wg.Wait()

	// when read after save the config file
	c, err := cf.Read()
	assert.NoError(err, "error should not occurred on read after save config")

	// when validate the saved result
	ps := c.ProfileNames()
	assert.Equal(cases, len(ps), "saved profile should match with number of cases")

	// when delete profile
	err = c.DeleteProfile("hello.world-2")
	assert.NoError(err, "error should not occurred on delete")

	// when perform after update config
	err = cf.Save()
	assert.NoError(err, "error should not occurred on save")

	// when read after save the config file
	c, err = cf.Read()
	assert.NoError(err, "error should not occurred on read after save config")

	// when validate the saved result
	ps = c.ProfileNames()
	assert.Equal(cases-1, len(ps), "saved profile should match with number of cases")
}

func TestInitConfig(t *testing.T) {
	// assert
	assert := assert.New(t)

	t.Run("when pass empty string of config file path", func(t *testing.T) {
		_, err := NewConfigFile("")
		assert.Error(err, "config file should not empty string")
		fmt.Println(err)
	})

	t.Run("when create empty ConfigFile instance directly", func(t *testing.T) {
		cf := ConfigFile{}
		err := cf.initConfigFile()
		assert.Error(err, "config file should not empty")
	})
}

func TestRead(t *testing.T) {
	t.Run("when the config file is not valid yaml for the config", func(t *testing.T) {
		testFile := filepath.Join(t.TempDir(), "config.yaml")
		cf, err := NewConfigFile(testFile)
		require.NoError(t, err)

		// inject wrong format of yaml data into file
		wrongData := `default: {}
		profiles:
      - wrong
      - 1
		`
		require.NoError(t, os.WriteFile(testFile, []byte(wrongData), 0o600))

		cf.config = nil
		_, err = cf.Read()
		assert.Error(t, err, "should occur error when have wrong format of config file")
	})
}

func TestWrite(t *testing.T) {
	t.Run("when write without read - nil config", func(t *testing.T) {
		cf, err := NewConfigFile(filepath.Join(t.TempDir(), "config.yaml"))
		require.NoError(t, err)
		assert.Error(t, cf.Save(), "save should fail before the config is read")
	})

	t.Run("when have no permission on config file", func(t *testing.T) {
		testFile := filepath.Join(t.TempDir(), "config.yaml")
		cf, err := NewConfigFile(testFile)
		require.NoError(t, err)
		_, err = cf.Read()
		require.NoError(t, err)
		// make it read-only
		require.NoError(t, os.Chmod(testFile, 0o400))
		assert.Error(t, cf.Save(), "save should fail on a read-only file")
	})
}

func TestNewConfigFile(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) string // returns the config file path
		wantErr bool
	}{
		{
			name: "creates a missing file and its directory",
			setup: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "a", "b", "config.yaml")
			},
		},
		{
			name: "a file where the directory should be",
			setup: func(t *testing.T) string {
				dir := filepath.Join(t.TempDir(), "not-a-dir")
				require.NoError(t, os.WriteFile(dir, nil, 0o600))
				return filepath.Join(dir, "config.yaml")
			},
			wantErr: true,
		},
		{
			name: "HOME is not set",
			setup: func(t *testing.T) string {
				t.Setenv("HOME", "")
				return "$HOME/envp/config.yaml"
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setup(t)
			cf, err := NewConfigFile(path)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, cf)
			assert.FileExists(t, path)
		})
	}
}

func TestNewConfigFileKeepsExistingContent(t *testing.T) {
	original, err := os.ReadFile("../../testdata/config.yaml")
	require.NoError(t, err)
	testFile := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(testFile, original, 0o600))

	_, err = NewConfigFile(testFile)
	require.NoError(t, err)

	actual, err := os.ReadFile(testFile)
	require.NoError(t, err)
	assert.Equal(t, original, actual)
}
