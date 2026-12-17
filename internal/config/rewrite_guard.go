package config

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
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
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, err
	}

	var anchors, comments bool
	var walk func(n *yaml.Node)
	walk = func(n *yaml.Node) {
		if n.Anchor != "" || n.Kind == yaml.AliasNode {
			anchors = true
		}
		if n.HeadComment != "" || n.LineComment != "" || n.FootComment != "" {
			comments = true
		}
		for _, child := range n.Content {
			walk(child)
		}
	}
	walk(&doc)

	var reasons []string
	if anchors {
		reasons = append(reasons, "YAML anchors and aliases")
	}
	if comments {
		reasons = append(reasons, "comments")
	}
	if keys := unknownTopLevelKeys(&doc); len(keys) > 0 {
		reasons = append(reasons, fmt.Sprintf("top-level keys %s", strings.Join(keys, ", ")))
	}
	return reasons, nil
}

// unknownTopLevelKeys returns the sorted top-level keys that envp does not keep
func unknownTopLevelKeys(doc *yaml.Node) []string {
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil
	}
	root := doc.Content[0]
	var keys []string
	for i := 0; i+1 < len(root.Content); i += 2 {
		if k := root.Content[i].Value; !knownTopLevelKeys[k] {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}
