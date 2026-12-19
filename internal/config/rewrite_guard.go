package config

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/lexer"
	"github.com/goccy/go-yaml/parser"
	"github.com/goccy/go-yaml/token"
)

// knownTopLevelKeys are the top-level keys that envp writes back when it saves
var knownTopLevelKeys = map[string]bool{
	"default":  true,
	"profiles": true,
}

// NotRewritableError reports why saving would change a config file in ways
// the user did not ask for. envp saves by marshaling the parsed config, which
// expands aliases and drops anchors, comments and unknown top-level keys.
type NotRewritableError struct {
	File    string
	Reasons []string
}

func (e *NotRewritableError) Error() string {
	return fmt.Sprintf("refusing to rewrite %s: saving would drop its %s. edit the file by hand, or pass --force to save anyway",
		e.File, strings.Join(e.Reasons, ", "))
}

// CheckRewritable returns a *NotRewritableError when the config file has YAML
// anchors or aliases, comments, or top-level keys other than default and
// profiles, since Save would drop them. an empty or missing file is rewritable.
func (c *ConfigFile) CheckRewritable() error {
	if c.err != nil {
		return c.err
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	b, err := os.ReadFile(c.name)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	reasons, err := rewriteLosses(b)
	if err != nil {
		return err
	}
	if len(reasons) > 0 {
		return &NotRewritableError{File: c.name, Reasons: reasons}
	}
	return nil
}

// rewriteLosses lists what re-marshaling the YAML document in b would lose
func rewriteLosses(b []byte) ([]string, error) {
	// Save writes a leading schema modeline back, so it is not a loss
	if m := schemaModeline(b); m != nil {
		b = b[len(m):]
	}
	file, err := parser.ParseBytes(b, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var anchors, comments bool
	for _, tk := range lexer.Tokenize(string(b)) {
		switch tk.Type {
		case token.AnchorType, token.AliasType, token.MergeKeyType:
			anchors = true
		case token.CommentType:
			comments = true
		}
	}

	var reasons []string
	if anchors {
		reasons = append(reasons, "YAML anchors and aliases")
	}
	if comments {
		reasons = append(reasons, "comments")
	}
	if keys := unknownTopLevelKeys(file); len(keys) > 0 {
		reasons = append(reasons, fmt.Sprintf("top-level keys %s", strings.Join(keys, ", ")))
	}
	return reasons, nil
}

// unknownTopLevelKeys returns the sorted top-level keys that envp does not keep
func unknownTopLevelKeys(file *ast.File) []string {
	var keys []string
	for _, doc := range file.Docs {
		root, ok := doc.Body.(*ast.MappingNode)
		if !ok {
			continue
		}
		for _, v := range root.Values {
			if k := v.Key.String(); !knownTopLevelKeys[k] {
				keys = append(keys, k)
			}
		}
	}
	sort.Strings(keys)
	return keys
}

// schemaModeline returns the first line of b, with its line break, when it is
// a yaml-language-server modeline such as
// "# yaml-language-server: $schema=<url>". otherwise it returns nil
func schemaModeline(b []byte) []byte {
	line := b
	if i := bytes.IndexByte(b, '\n'); i >= 0 {
		line = b[:i+1]
	}
	rest, ok := strings.CutPrefix(string(line), "#")
	if !ok || !strings.HasPrefix(strings.TrimSpace(rest), "yaml-language-server:") {
		return nil
	}
	return line
}
