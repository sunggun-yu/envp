package config

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"
)

// AddSnippetMode controls what ApplySnippet does when a target profile already exists.
type AddSnippetMode int

const (
	// AddModeCreate fails if the target profile already exists.
	AddModeCreate AddSnippetMode = iota
	// AddModeMerge merges the snippet into an existing profile.
	AddModeMerge
	// AddModeReplace replaces an existing profile with the snippet.
	AddModeReplace
)

var validProfileSegment = regexp.MustCompile(`^[^\s.]+$`)

// ApplySnippet parses snippet (either a single profile body or a `profiles:` map),
// checks that every alias in the snippet references an anchor already defined in
// existing, and returns the updated YAML document with comments, anchors, aliases,
// unknown top-level keys, and any leading schema modeline preserved.
func ApplySnippet(existing, snippet []byte, profileName string, mode AddSnippetMode) ([]byte, error) {
	// Parse existing document (may be empty or comments-only).
	existingFile, err := parser.ParseBytes(existing, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("existing config: %s", firstLine(err.Error()))
	}
	var existingRoot *ast.MappingNode
	if len(existingFile.Docs) > 0 && existingFile.Docs[0].Body != nil {
		m, ok := existingFile.Docs[0].Body.(*ast.MappingNode)
		if !ok {
			return nil, fmt.Errorf("existing config root must be a YAML mapping")
		}
		existingRoot = m
	}

	existingAnchors := map[string]ast.Node{}
	for _, doc := range existingFile.Docs {
		collectAnchors(doc, existingAnchors)
	}

	// Parse snippet document.
	snippetFile, err := parser.ParseBytes(snippet, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("snippet: %s", firstLine(err.Error()))
	}
	if len(snippetFile.Docs) == 0 || snippetFile.Docs[0].Body == nil {
		return nil, fmt.Errorf("snippet is empty")
	}
	if len(snippetFile.Docs) > 1 {
		return nil, fmt.Errorf("snippet must contain a single YAML document")
	}
	snippetRoot, ok := snippetFile.Docs[0].Body.(*ast.MappingNode)
	if !ok {
		return nil, fmt.Errorf("snippet must be a YAML mapping")
	}

	// Ensure every alias in the snippet points at an anchor already in the file.
	for _, alias := range collectAliases(snippetRoot) {
		if _, ok := existingAnchors[alias]; !ok {
			return nil, fmt.Errorf("snippet references undefined anchor *%s", alias)
		}
	}

	// Determine whether the snippet is a `profiles:` map or a single profile body.
	targets, err := extractSnippetTargets(snippetRoot, profileName)
	if err != nil {
		return nil, err
	}

	// Validate target names and check existence before mutating anything.
	existingProfiles := findProfilesNode(existingRoot)
	for _, t := range targets {
		segs, err := splitProfileName(t.name)
		if err != nil {
			return nil, err
		}
		if mode == AddModeCreate && pathExists(existingProfiles, segs) {
			return nil, fmt.Errorf("profile %s already exists; pass --merge or --replace", t.name)
		}
	}

	// Extract or synthesize the profiles mapping node to update.
	var profilesEntries []*ast.MappingValueNode
	if existingProfiles != nil {
		profilesEntries = append(profilesEntries, existingProfiles.Values...)
	}

	for _, t := range targets {
		segs, _ := splitProfileName(t.name)
		profilesEntries, err = applyAtPath(profilesEntries, segs, t.body, mode, existingAnchors)
		if err != nil {
			return nil, err
		}
	}

	// Rebuild the YAML output preserving everything outside `profiles:`.
	out := spliceProfiles(existing, existingFile, profilesEntries)
	return []byte(out), nil
}

type snippetTarget struct {
	name string
	body ast.Node
}

func isProfilesMap(root *ast.MappingNode) bool {
	hasProfiles := false
	for _, mv := range root.Values {
		k := mappingKey(mv)
		switch k {
		case keyDesc, keyEnv, keyInitScript:
			return false
		case "profiles":
			hasProfiles = true
		}
	}
	return hasProfiles
}

func extractSnippetTargets(root *ast.MappingNode, profileName string) ([]snippetTarget, error) {
	if isProfilesMap(root) {
		for _, mv := range root.Values {
			k := mappingKey(mv)
			if k != "profiles" {
				return nil, fmt.Errorf("unexpected top-level key %q in profiles snippet", k)
			}
		}
		pmv := findMappingValue(root.Values, "profiles")
		if pmv == nil || pmv.Value == nil || isNullNode(pmv.Value) {
			return nil, fmt.Errorf("snippet contains no profiles")
		}
		pmap, ok := pmv.Value.(*ast.MappingNode)
		if !ok {
			return nil, fmt.Errorf("snippet profiles field must be a YAML mapping")
		}
		if len(pmap.Values) == 0 {
			return nil, fmt.Errorf("snippet contains no profiles")
		}

		if profileName != "" {
			segs, err := splitProfileName(profileName)
			if err != nil {
				return nil, err
			}
			// Look up exact key first (unlikely with dot), otherwise traverse nested mappings.
			if mv := findMappingValue(pmap.Values, profileName); mv != nil {
				return []snippetTarget{{name: profileName, body: mv.Value}}, nil
			}
			node := findAtPath(pmap.Values, segs)
			if node == nil {
				return nil, fmt.Errorf("profile %s not found in snippet", profileName)
			}
			return []snippetTarget{{name: profileName, body: node}}, nil
		}

		targets := make([]snippetTarget, 0, len(pmap.Values))
		for _, mv := range pmap.Values {
			k := mappingKey(mv)
			targets = append(targets, snippetTarget{name: k, body: mv.Value})
		}
		return targets, nil
	}

	if profileName == "" {
		return nil, fmt.Errorf("please specify the profile name")
	}
	return []snippetTarget{{name: profileName, body: root}}, nil
}

func splitProfileName(name string) ([]string, error) {
	if name == "" {
		return nil, NewProfileNameInputEmptyError()
	}
	segs := strings.Split(name, ".")
	for _, s := range segs {
		if !validProfileSegment.MatchString(s) {
			return nil, fmt.Errorf("invalid profile name %q", name)
		}
	}
	return segs, nil
}

func findProfilesNode(root *ast.MappingNode) *ast.MappingNode {
	if root == nil {
		return nil
	}
	mv := findMappingValue(root.Values, "profiles")
	if mv == nil || mv.Value == nil || isNullNode(mv.Value) {
		return nil
	}
	m, _ := mv.Value.(*ast.MappingNode)
	return m
}

func findMappingValue(values []*ast.MappingValueNode, key string) *ast.MappingValueNode {
	for _, mv := range values {
		if mappingKey(mv) == key {
			return mv
		}
	}
	return nil
}

func mappingKey(mv *ast.MappingValueNode) string {
	if mv == nil || mv.Key == nil {
		return ""
	}
	if s, ok := mv.Key.(*ast.StringNode); ok {
		return s.Value
	}
	return strings.TrimSpace(mv.Key.String())
}

func isNullNode(n ast.Node) bool {
	if n == nil {
		return true
	}
	_, ok := n.(*ast.NullNode)
	return ok
}

func pathExists(root *ast.MappingNode, segs []string) bool {
	if root == nil {
		return false
	}
	return findAtPath(root.Values, segs) != nil
}

func findAtPath(values []*ast.MappingValueNode, segs []string) ast.Node {
	if len(segs) == 0 {
		return nil
	}
	mv := findMappingValue(values, segs[0])
	if mv == nil {
		return nil
	}
	if len(segs) == 1 {
		return mv.Value
	}
	if mv.Value == nil || isNullNode(mv.Value) {
		return nil
	}
	sub, ok := mv.Value.(*ast.MappingNode)
	if !ok {
		return nil
	}
	return findAtPath(sub.Values, segs[1:])
}

func applyAtPath(values []*ast.MappingValueNode, segs []string, incoming ast.Node, mode AddSnippetMode, anchors map[string]ast.Node) ([]*ast.MappingValueNode, error) {
	key := segs[0]
	if len(segs) == 1 {
		existing := findMappingValue(values, key)
		if existing == nil {
			nv, err := parseMappingEntry(key, incoming)
			if err != nil {
				return nil, err
			}
			return append(values, nv), nil
		}
		switch mode {
		case AddModeCreate:
			return nil, fmt.Errorf("profile %s already exists; pass --merge or --replace", key)
		case AddModeReplace:
			nv, err := parseMappingEntry(key, incoming)
			if err != nil {
				return nil, err
			}
			return replaceMappingValue(values, key, nv), nil
		case AddModeMerge:
			merged, err := mergeProfileNodes(existing.Value, incoming, anchors)
			if err != nil {
				return nil, err
			}
			nv, err := parseMappingEntry(key, merged)
			if err != nil {
				return nil, err
			}
			return replaceMappingValue(values, key, nv), nil
		}
	}

	// Intermediate group segment.
	existing := findMappingValue(values, key)
	var childValues []*ast.MappingValueNode
	if existing != nil && existing.Value != nil && !isNullNode(existing.Value) {
		sub, ok := existing.Value.(*ast.MappingNode)
		if !ok {
			return nil, fmt.Errorf("cannot nest under non-mapping profile %q", key)
		}
		childValues = append(childValues, sub.Values...)
	}
	updatedChildren, err := applyAtPath(childValues, segs[1:], incoming, mode, anchors)
	if err != nil {
		return nil, err
	}
	subMap := buildMappingText(updatedChildren, 0)
	nv, err := parseRawMappingEntry(key, subMap)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return append(values, nv), nil
	}
	return replaceMappingValue(values, key, nv), nil
}

func replaceMappingValue(values []*ast.MappingValueNode, key string, replacement *ast.MappingValueNode) []*ast.MappingValueNode {
	out := make([]*ast.MappingValueNode, len(values))
	for i, mv := range values {
		if mappingKey(mv) == key {
			out[i] = replacement
		} else {
			out[i] = mv
		}
	}
	return out
}

func mergeProfileNodes(existingNode, incomingNode ast.Node, anchors map[string]ast.Node) (ast.Node, error) {
	if isNullNode(existingNode) {
		return incomingNode, nil
	}
	if isNullNode(incomingNode) {
		return existingNode, nil
	}
	existingMap, ok := existingNode.(*ast.MappingNode)
	if !ok {
		return nil, fmt.Errorf("existing profile is not a YAML mapping")
	}
	incomingMap, ok := incomingNode.(*ast.MappingNode)
	if !ok {
		return nil, fmt.Errorf("snippet profile must be a YAML mapping")
	}

	out := make([]*ast.MappingValueNode, len(existingMap.Values))
	copy(out, existingMap.Values)

	for _, inMV := range incomingMap.Values {
		k := mappingKey(inMV)
		exMV := findMappingValue(out, k)
		if exMV == nil {
			out = append(out, inMV)
			continue
		}
		switch k {
		case keyEnv:
			mergedEnv, err := mergeEnvSequences(exMV.Value, inMV.Value, anchors)
			if err != nil {
				return nil, err
			}
			nv, err := parseMappingEntry(k, mergedEnv)
			if err != nil {
				return nil, err
			}
			out = replaceMappingValue(out, k, nv)
		case keyDesc, keyInitScript:
			out = replaceMappingValue(out, k, inMV)
		default:
			mergedChild, err := mergeProfileNodes(exMV.Value, inMV.Value, anchors)
			if err != nil {
				return nil, err
			}
			nv, err := parseMappingEntry(k, mergedChild)
			if err != nil {
				return nil, err
			}
			out = replaceMappingValue(out, k, nv)
		}
	}

	return parseNodeText(buildMappingText(out, 0))
}

func mergeEnvSequences(existingNode, incomingNode ast.Node, anchors map[string]ast.Node) (ast.Node, error) {
	if isNullNode(existingNode) {
		return incomingNode, nil
	}
	if isNullNode(incomingNode) {
		return existingNode, nil
	}
	exSeq, ok := existingNode.(*ast.SequenceNode)
	if !ok {
		return nil, fmt.Errorf("existing env field is not a YAML sequence")
	}
	inSeq, ok := incomingNode.(*ast.SequenceNode)
	if !ok {
		return nil, fmt.Errorf("snippet env field must be a YAML sequence")
	}

	items := make([]ast.Node, len(exSeq.Values))
	copy(items, exSeq.Values)
	indexByName := map[string]int{}
	for i, item := range items {
		if name := resolveEnvName(item, anchors); name != "" {
			indexByName[name] = i
		}
	}

	for _, inItem := range inSeq.Values {
		name := resolveEnvName(inItem, anchors)
		if name != "" {
			if idx, exists := indexByName[name]; exists {
				items[idx] = inItem
				continue
			}
			indexByName[name] = len(items)
		}
		items = append(items, inItem)
	}

	var b strings.Builder
	for _, item := range items {
		raw := dedentBlock(item.String())
		lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
		for i, line := range lines {
			if i == 0 {
				b.WriteString("- ")
				b.WriteString(line)
				b.WriteByte('\n')
			} else if line == "" {
				b.WriteByte('\n')
			} else {
				b.WriteString("  ")
				b.WriteString(line)
				b.WriteByte('\n')
			}
		}
	}
	return parseNodeText(b.String())
}

func resolveEnvName(node ast.Node, anchors map[string]ast.Node) string {
	// Follow direct alias first.
	if alias, ok := node.(*ast.AliasNode); ok {
		if target, found := anchors[aliasName(alias)]; found {
			return resolveEnvName(target, anchors)
		}
		return ""
	}
	m, ok := node.(*ast.MappingNode)
	if !ok {
		return ""
	}
	// Direct name key wins over merged alias.
	if mv := findMappingValue(m.Values, "name"); mv != nil && mv.Value != nil {
		if s, ok := mv.Value.(*ast.StringNode); ok {
			return s.Value
		}
		return strings.TrimSpace(mv.Value.String())
	}
	// Check YAML merge key (<<: *alias or <<: [*a, *b]).
	if mv := findMappingValue(m.Values, "<<"); mv != nil && mv.Value != nil {
		switch v := mv.Value.(type) {
		case *ast.AliasNode:
			if target, found := anchors[aliasName(v)]; found {
				return resolveEnvName(target, anchors)
			}
		case *ast.SequenceNode:
			for _, elem := range v.Values {
				if name := resolveEnvName(elem, anchors); name != "" {
					return name
				}
			}
		}
	}
	return ""
}

func collectAnchors(node ast.Node, out map[string]ast.Node) {
	if node == nil {
		return
	}
	switch v := node.(type) {
	case *ast.DocumentNode:
		collectAnchors(v.Body, out)
	case *ast.AnchorNode:
		if v.Name != nil {
			out[strings.TrimSpace(v.Name.String())] = v.Value
		}
		collectAnchors(v.Value, out)
	case *ast.MappingNode:
		for _, mv := range v.Values {
			collectAnchors(mv, out)
		}
	case *ast.MappingValueNode:
		collectAnchors(v.Key, out)
		collectAnchors(v.Value, out)
	case *ast.SequenceNode:
		for _, elem := range v.Values {
			collectAnchors(elem, out)
		}
	case *ast.TagNode:
		collectAnchors(v.Value, out)
	}
}

func collectAliases(node ast.Node) []string {
	var names []string
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		if n == nil {
			return
		}
		switch v := n.(type) {
		case *ast.AliasNode:
			names = append(names, aliasName(v))
		case *ast.AnchorNode:
			walk(v.Value)
		case *ast.MappingNode:
			for _, mv := range v.Values {
				walk(mv)
			}
		case *ast.MappingValueNode:
			walk(v.Key)
			walk(v.Value)
		case *ast.SequenceNode:
			for _, elem := range v.Values {
				walk(elem)
			}
		case *ast.TagNode:
			walk(v.Value)
		}
	}
	walk(node)
	sort.Strings(names)
	return names
}

func aliasName(a *ast.AliasNode) string {
	if a == nil || a.Value == nil {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(a.Value.String()), "*")
}

func parseNodeText(text string) (ast.Node, error) {
	f, err := parser.ParseBytes([]byte(text), parser.ParseComments)
	if err != nil {
		return nil, err
	}
	if len(f.Docs) == 0 || f.Docs[0].Body == nil {
		return nil, nil
	}
	return f.Docs[0].Body, nil
}

func parseMappingEntry(key string, value ast.Node) (*ast.MappingValueNode, error) {
	var valText string
	if isNullNode(value) {
		valText = ""
	} else {
		valText = dedentBlock(value.String())
	}
	return parseRawMappingEntry(key, valText)
}

func parseRawMappingEntry(key, valText string) (*ast.MappingValueNode, error) {
	var b strings.Builder
	b.WriteString(formatYAMLKey(key))
	b.WriteByte(':')
	trimmed := strings.TrimRight(valText, "\n")
	if strings.TrimSpace(trimmed) == "" {
		b.WriteByte('\n')
	} else if isInlineScalarText(trimmed) {
		b.WriteByte(' ')
		b.WriteString(strings.TrimSpace(trimmed))
		b.WriteByte('\n')
	} else {
		b.WriteByte('\n')
		for _, line := range strings.Split(trimmed, "\n") {
			if line == "" {
				b.WriteByte('\n')
			} else {
				b.WriteString("  ")
				b.WriteString(line)
				b.WriteByte('\n')
			}
		}
	}
	f, err := parser.ParseBytes([]byte(b.String()), parser.ParseComments)
	if err != nil {
		return nil, err
	}
	m, ok := f.Docs[0].Body.(*ast.MappingNode)
	if !ok || len(m.Values) == 0 {
		return nil, fmt.Errorf("failed to build mapping entry for %q", key)
	}
	return m.Values[0], nil
}

func isInlineScalarText(s string) bool {
	trimmed := strings.TrimSpace(s)
	if strings.Contains(trimmed, "\n") {
		return false
	}
	if strings.HasPrefix(trimmed, "- ") || trimmed == "-" {
		return false
	}
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return true
	}
	if strings.HasPrefix(trimmed, "*") || strings.HasPrefix(trimmed, "&") {
		return true
	}
	// Check if single-line mapping like `desc: foo`
	if _, err := parser.ParseBytes([]byte(trimmed), 0); err == nil {
		if f, err := parser.ParseBytes([]byte(trimmed), 0); err == nil && len(f.Docs) > 0 {
			if _, isMap := f.Docs[0].Body.(*ast.MappingNode); isMap {
				return false
			}
		}
	}
	return true
}

func formatYAMLKey(key string) string {
	// Marshal the scalar directly so colons and special characters inside key
	// are quoted properly instead of splitting on ':'.
	b, err := yaml.Marshal(key)
	if err == nil {
		return strings.TrimSuffix(string(b), "\n")
	}
	return key
}

func buildMappingText(values []*ast.MappingValueNode, indent int) string {
	if len(values) == 0 {
		return "{}\n"
	}
	pad := strings.Repeat(" ", indent)
	var b strings.Builder
	for _, mv := range values {
		raw := dedentBlock(mv.String())
		lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
		for _, line := range lines {
			if line == "" {
				b.WriteByte('\n')
			} else {
				b.WriteString(pad)
				b.WriteString(line)
				b.WriteByte('\n')
			}
		}
	}
	return b.String()
}

func dedentBlock(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimLeft(s, "\n")
	lines := strings.Split(s, "\n")
	minIndent := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		n := 0
		for n < len(line) && line[n] == ' ' {
			n++
		}
		if minIndent == -1 || n < minIndent {
			minIndent = n
		}
	}
	if minIndent <= 0 {
		return strings.Join(lines, "\n")
	}
	for i, line := range lines {
		if len(line) >= minIndent {
			lines[i] = line[minIndent:]
		}
	}
	return strings.Join(lines, "\n")
}

// spliceProfiles replaces the `profiles:` block in existing with profilesEntries,
// preserving all other lines (modeline, comments, anchors, unknown top-level keys) verbatim.
func spliceProfiles(existing []byte, existingFile *ast.File, profilesEntries []*ast.MappingValueNode) string {
	newBlock := "profiles:\n" + buildMappingText(profilesEntries, 2)
	if len(profilesEntries) == 0 {
		newBlock = "profiles: {}\n"
	}

	src := strings.ReplaceAll(string(existing), "\r\n", "\n")
	lines := strings.Split(src, "\n")

	// Find the top-level `profiles:` line if present.
	startLine := -1
	if len(existingFile.Docs) > 0 && existingFile.Docs[0].Body != nil {
		if root, ok := existingFile.Docs[0].Body.(*ast.MappingNode); ok {
			if mv := findMappingValue(root.Values, "profiles"); mv != nil && mv.GetToken() != nil && mv.GetToken().Position != nil {
				// Position.Line is 1-based; note schema modeline is included in existingFile.
				startLine = mv.GetToken().Position.Line - 1
			}
		}
	}

	if startLine < 0 || startLine >= len(lines) {
		var out strings.Builder
		out.WriteString(src)
		if len(src) > 0 && !strings.HasSuffix(src, "\n") {
			out.WriteByte('\n')
		}
		out.WriteString(newBlock)
		return out.String()
	}

	// Find end of the top-level `profiles:` block by looking ahead past blank
	// lines and column-0 comments. Stop at lastContent only when the next
	// non-blank, non-comment line starts at column 0 (another top-level key) or EOF.
	lastContent := startLine + 1
	for i := startLine + 1; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" || line[0] == '#' {
			continue
		}
		if line[0] == ' ' || line[0] == '\t' {
			lastContent = i + 1
			continue
		}
		break
	}
	endLine := lastContent

	var out strings.Builder
	for i := 0; i < startLine; i++ {
		out.WriteString(lines[i])
		out.WriteByte('\n')
	}
	out.WriteString(newBlock)
	for i := endLine; i < len(lines); i++ {
		if i == len(lines)-1 && lines[i] == "" {
			continue
		}
		out.WriteString(lines[i])
		out.WriteByte('\n')
	}
	return out.String()
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
