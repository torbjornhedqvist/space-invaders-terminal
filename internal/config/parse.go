package config

import (
	"fmt"
	"regexp"
	"strconv"

	"gopkg.in/yaml.v3"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/game"
)

// Warning is one problem found in the configuration file. The game still
// starts; the rejected setting keeps its original value.
type Warning struct {
	File string // file name as shown to the user
	Line int    // 1-based line, 0 when the problem concerns the whole file
	Key  string // dotted key, "" when the problem concerns the whole file
	Msg  string
}

// String formats the warning as "file:line: key: message".
func (w Warning) String() string {
	s := w.File
	if w.Line > 0 {
		s += ":" + strconv.Itoa(w.Line)
	}
	s += ": "
	if w.Key != "" {
		s += w.Key + ": "
	}
	return s + w.Msg
}

var yamlLine = regexp.MustCompile(`line (\d+)`)

// parse reads the YAML text and returns the tuning and the warnings. name is
// the file name used in warnings. It never fails: whatever cannot be used is
// reported and the original value is kept.
func parse(data []byte, name string) (game.Tuning, []Warning) {
	tune := game.DefaultTuning()
	var warns []Warning
	warn := func(line int, key, format string, args ...any) {
		warns = append(warns, Warning{File: name, Line: line, Key: key, Msg: fmt.Sprintf(format, args...)})
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		line := 0
		if m := yamlLine.FindStringSubmatch(err.Error()); m != nil {
			line, _ = strconv.Atoi(m[1])
		}
		warn(line, "", "not valid YAML (%v), file ignored, using the default speeds", err)
		return game.DefaultTuning(), warns
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return tune, nil // empty or only comments
	}
	root := doc.Content[0]
	if isNull(root) {
		return tune, nil
	}
	if root.Kind != yaml.MappingNode {
		warn(root.Line, "", "the file must contain groups such as \"bombs:\", file ignored, using the default speeds")
		return game.DefaultTuning(), warns
	}

	seenGroup := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		if k.Kind != yaml.ScalarNode {
			warn(k.Line, "", "group name must be plain text (ignored)")
			continue
		}
		group := k.Value
		if !knownGroup(group) {
			warn(k.Line, "", "unknown key %q (ignored)", group)
			continue
		}
		if seenGroup[group] {
			warn(k.Line, group, "group given more than once, the last valid value of each key is used")
		}
		seenGroup[group] = true
		if isNull(v) {
			continue // "bombs:" with nothing below
		}
		if v.Kind != yaml.MappingNode {
			warn(v.Line, group, "must contain keys such as \"speed: 4\" (ignored)")
			continue
		}
		applyGroup(&tune, group, v, warn)
	}
	return tune, warns
}

// applyGroup applies the keys of one group mapping.
func applyGroup(tune *game.Tuning, group string, m *yaml.Node, warn func(int, string, string, ...any)) {
	set := map[string]bool{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		if k.Kind != yaml.ScalarNode {
			warn(k.Line, group, "key must be plain text (ignored)")
			continue
		}
		p, ok := lookup(group, k.Value)
		if !ok {
			warn(k.Line, "", "unknown key %q (ignored)", group+"."+k.Value)
			continue
		}
		name := p.Name()
		dst := p.field(tune)
		fallback := fmt.Sprintf("using default %d", *dst)
		if set[name] {
			warn(k.Line, name, "key given more than once, the last valid value is used")
			fallback = fmt.Sprintf("keeping %d", *dst)
		}
		if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!int" {
			warn(v.Line, name, "%s is not an integer, %s", describe(v), fallback)
			continue
		}
		var n int
		if err := v.Decode(&n); err != nil {
			warn(v.Line, name, "%s is not a usable integer, %s", describe(v), fallback)
			continue
		}
		if n < p.Min || n > p.Max {
			warn(v.Line, name, "%d is outside %d-%d, %s", n, p.Min, p.Max, fallback)
			continue
		}
		*dst = n
		set[name] = true
	}
}

// isNull reports whether the node is an empty value (nothing after the colon).
func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null"
}

// describe renders a node for a message. File content is quoted so that
// control characters cannot reach the terminal.
func describe(n *yaml.Node) string {
	switch {
	case n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null":
		return "an empty value"
	case n.Kind == yaml.ScalarNode:
		return strconv.Quote(n.Value)
	case n.Kind == yaml.MappingNode:
		return "a mapping"
	case n.Kind == yaml.SequenceNode:
		return "a list"
	case n.Kind == yaml.AliasNode:
		return "an alias"
	}
	return "this value"
}
