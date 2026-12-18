package config

import (
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/token"
)

// keepScalarText turns every unquoted number and boolean in the document into
// a string with the text as written, so 1.30 stays "1.30", 0755 stays "0755"
// and TRUE stays "TRUE". envp reads every value as text, and gopkg.in/yaml.v3
// kept the source text when decoding into a string; goccy/go-yaml decodes the
// typed value first and formats it, which changed values in 1.7.0. null and ~
// stay null, so they still give an empty value. explicitly tagged values
// (!!int 5) are left alone
func keepScalarText(n ast.Node) ast.Node {
	switch v := n.(type) {
	case *ast.IntegerNode, *ast.FloatNode, *ast.BoolNode, *ast.InfinityNode, *ast.NanNode:
		// a copy of the token typed as a string, so nothing downstream reads
		// it as a number again
		tk := *n.GetToken()
		text := trimSpace(tk.Origin)
		if text == "" {
			text = tk.Value
		}
		tk.Type = token.StringType
		tk.Value = text
		return ast.String(&tk)
	case *ast.DocumentNode:
		if v.Body != nil {
			v.Body = keepScalarText(v.Body)
		}
	case *ast.MappingNode:
		for _, mv := range v.Values {
			keepScalarText(mv)
		}
	case *ast.MappingValueNode:
		if k, ok := keepScalarText(v.Key).(ast.MapKeyNode); ok {
			v.Key = k
		}
		v.Value = keepScalarText(v.Value)
	case *ast.MappingKeyNode:
		v.Value = keepScalarText(v.Value)
	case *ast.SequenceNode:
		for i, item := range v.Values {
			v.Values[i] = keepScalarText(item)
			if i < len(v.Entries) && v.Entries[i] != nil {
				v.Entries[i].Value = v.Values[i]
			}
		}
	case *ast.AnchorNode:
		v.Value = keepScalarText(v.Value)
	case *ast.TagNode:
		// !!str 0755 is the string 0755, as in yaml.v3. other tags are left
		// to the decoder
		if v.Start != nil && v.Start.Value == "!!str" {
			v.Value = keepScalarText(v.Value)
		}
	}
	return n
}

// trimSpace drops the spaces and line breaks a token's origin can carry
func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && isSpace(s[start]) {
		start++
	}
	for end > start && isSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}
