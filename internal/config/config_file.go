package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/parser"
	"github.com/sunggun-yu/envp/internal/util"
)

var (
	// default config to be used when initiate the empty config file
	defaultConfig = Config{
		Default:  "",
		Profiles: &Profiles{},
	}
)

// ConfigFile is struct that representing the envp config file
// It contains Config and perform read and save operation
type ConfigFile struct {
	mu     sync.RWMutex
	name   string
	config *Config
	err    error // set by UnavailableConfigFile: every read and write returns it
}

// UnavailableConfigFile returns a ConfigFile for a file that can't be used,
// such as a missing --config path. Name works, and Read, Save and
// CheckRewritable return err, so commands that never touch the config (version,
// completion) still run
func UnavailableConfigFile(name string, err error) *ConfigFile {
	return &ConfigFile{name: name, err: err}
}

// Err returns why the config file can't be used, or nil
func (c *ConfigFile) Err() error {
	return c.err
}

// NewConfigFile returns ConfigFile. it create the config file directory and file if not exists
func NewConfigFile(name string) (*ConfigFile, error) {
	if name == "" {
		return nil, fmt.Errorf("empty config file name")
	}
	// ensure if file is existing. if not create directory and file
	// expand and replace file path if it is referring home dir, `~`, `$HOME`
	p, err := util.EnsureConfigFilePath(filepath.Dir(name))
	if err != nil {
		return nil, err
	}
	filePath := filepath.Join(p, filepath.Base(name))

	cf := &ConfigFile{
		name: filePath,
	}
	// init config file if not exist
	if err := cf.initConfigFile(); err != nil {
		return nil, err
	}

	return cf, nil
}

// Name returns the absolute path of the config file
func (c *ConfigFile) Name() string {
	return c.name
}

// initConfigFile initiate the config file
// create config file directory if not exist
// create config file with minimal content if not exist
// set config file permission as 0600. so only owner can R/W
func (c *ConfigFile) initConfigFile() error {

	c.mu.Lock()
	defer c.mu.Unlock()

	// return error if config file name is not set
	if c.name == "" {
		return fmt.Errorf("Config file is not set")
	}

	// open config file. create if not exist. and set file permission as 0600
	f, err := os.OpenFile(c.name, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	// close file once handling is done
	defer f.Close()

	// create default empty config file if file is empty (check by size)
	fs, _ := f.Stat()
	if fs.Size() == 0 {
		b, _ := yaml.Marshal(&defaultConfig) // error can be ignored since it marshal from defined object
		f.Write(b)                           // error can be ignored since it marshal from defined object
	}
	return nil
}

// Read read config file return Config
func (c *ConfigFile) Read() (*Config, error) {
	if c.err != nil {
		return nil, c.err
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	// unmarshal
	b, _ := os.ReadFile(c.name)
	// decode into the existing config, so profiles that were set but not saved
	// yet are kept, as with gopkg.in/yaml.v3
	if c.config == nil {
		c.config = &Config{}
		// share the file's mutex, so Config methods and file operations
		// never run at the same time. set it only once: replacing it while
		// another goroutine uses the Config is a data race
		c.config.SetMutex(&c.mu)
	}
	file, err := parser.ParseBytes(b, 0)
	if err != nil {
		return nil, c.parseError(err)
	}
	if len(file.Docs) > 0 && file.Docs[0].Body != nil {
		body := keepScalarText(file.Docs[0].Body)
		if err := yaml.NodeToValue(body, c.config); err != nil {
			return nil, c.parseError(err)
		}
	}
	// an empty file, a file with only comments and "profiles:" with no
	// value leave no map, and adding a profile would panic
	if c.config.Profiles == nil || *c.config.Profiles == nil {
		c.config.Profiles = &Profiles{}
	}
	return c.config, nil
}

// parseError turns a YAML error into "<file>:<line>:<col>: <message>". go-yaml
// errors print the source lines around the error, which can hold tokens and
// other secrets, so the source is never included
func (c *ConfigFile) parseError(err error) error {
	var yerr yaml.Error
	if errors.As(err, &yerr) {
		if t := yerr.GetToken(); t != nil && t.Position != nil {
			return fmt.Errorf("%s:%d:%d: %s", c.name, t.Position.Line, t.Position.Column, yerr.GetMessage())
		}
		return fmt.Errorf("%s: %s", c.name, yerr.GetMessage())
	}
	// any other error: keep only the first line, in case it quotes source
	msg, _, _ := strings.Cut(err.Error(), "\n")
	return fmt.Errorf("%s: %s", c.name, msg)
}

// ReadBytes returns the raw bytes of the config file.
func (c *ConfigFile) ReadBytes() ([]byte, error) {
	if c.err != nil {
		return nil, c.err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return os.ReadFile(c.name)
}

// ValidateBytes checks that b parses as valid YAML and decodes into Config
// without leaking source lines that may hold secrets.
func (c *ConfigFile) ValidateBytes(b []byte) error {
	file, err := parser.ParseBytes(b, 0)
	if err != nil {
		return c.parseError(err)
	}
	if len(file.Docs) > 0 && file.Docs[0].Body != nil {
		body := keepScalarText(file.Docs[0].Body)
		var cfg Config
		if err := yaml.NodeToValue(body, &cfg); err != nil {
			return c.parseError(err)
		}
	}
	return nil
}

// WriteBytes validates b (both Config decoding and the optional extra validator
// such as JSON Schema validation) before replacing the config file contents.
// It refuses to write if validation fails.
func (c *ConfigFile) WriteBytes(b []byte, validate func([]byte) error) error {
	if c.err != nil {
		return c.err
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.ValidateBytes(b); err != nil {
		return err
	}
	if validate != nil {
		if err := validate(b); err != nil {
			return err
		}
	}

	f, err := os.OpenFile(c.name, os.O_RDWR|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.Write(b); err != nil {
		return err
	}
	// Clear cached config so subsequent Read() reflects the newly written bytes.
	c.config = nil
	return nil
}

// Save saves config as a file
func (c *ConfigFile) Save() error {
	if c.err != nil {
		return c.err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Marshal config
	if c.config == nil {
		return fmt.Errorf("config is nil. nothing to write")
	}
	b, _ := yaml.Marshal(c.config) // error can be ignored since it marshal from defined object

	// keep a leading schema modeline, which CheckRewritable lets through
	if old, err := os.ReadFile(c.name); err == nil {
		if m := schemaModeline(old); m != nil {
			if m[len(m)-1] != '\n' {
				m = append(m, '\n')
			}
			b = append(m, b...)
		}
	}

	if err := c.ValidateBytes(b); err != nil {
		return err
	}

	// open file with read/write and trunc flag
	f, err := os.OpenFile(c.name, os.O_RDWR|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.Write(b); err != nil {
		return err
	}

	return nil
}
