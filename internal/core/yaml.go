package core

// Strict YAML-subset parser (stdlib-only constraint; see DECISIONS.md).
// Supported: indentation maps, lists (incl. list-of-maps), scalars
// (string/int/float/bool/null), quoted strings, inline lists [a, b],
// block scalars | and >, # comments. NOT supported: anchors/aliases,
// tags, multi-document, flow maps {..}, complex keys. Unsupported input
// errors loudly instead of guessing.

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type yamlLine struct {
	indent int
	text   string
	no     int
}

func ParseYAML(data []byte) (map[string]any, error) {
	var lines []yamlLine
	for i, raw := range strings.Split(string(data), "\n") {
		raw = strings.TrimRight(raw, "\r\t ")
		if strings.ContainsRune(raw, '\t') && strings.TrimSpace(raw) != "" {
			// tabs in indentation are a classic YAML footgun; reject leading tab
			if raw[0] == '\t' {
				return nil, fmt.Errorf("line %d: tab indentation not supported, use spaces", i+1)
			}
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || trimmed == "---" {
			continue
		}
		if trimmed == "..." {
			break
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		lines = append(lines, yamlLine{indent, strings.TrimSpace(raw), i + 1})
	}
	if len(lines) == 0 {
		return map[string]any{}, nil
	}
	p := &yamlParser{lines: lines}
	v, err := p.parseNode(lines[0].indent)
	if err != nil {
		return nil, err
	}
	if p.i < len(p.lines) {
		return nil, fmt.Errorf("line %d: unexpected content %q (check indentation)", p.lines[p.i].no, p.lines[p.i].text)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("top-level YAML must be a mapping")
	}
	return m, nil
}

type yamlParser struct {
	lines []yamlLine
	i     int
}

func (p *yamlParser) parseNode(indent int) (any, error) {
	if p.i >= len(p.lines) {
		return nil, nil
	}
	l := p.lines[p.i]
	if l.text == "-" || strings.HasPrefix(l.text, "- ") {
		return p.parseList(indent)
	}
	if _, _, ok := splitKey(l.text); ok {
		return p.parseMap(indent)
	}
	p.i++
	return parseScalar(l.text), nil
}

func splitKey(s string) (key, rest string, ok bool) {
	// key: value  |  key:
	if strings.HasPrefix(s, "\"") || strings.HasPrefix(s, "'") {
		return "", "", false
	}
	idx := strings.Index(s, ":")
	if idx <= 0 {
		return "", "", false
	}
	key = strings.TrimSpace(s[:idx])
	if strings.ContainsAny(key, " []{}#") {
		return "", "", false
	}
	rest = strings.TrimSpace(s[idx+1:])
	if rest != "" && !strings.HasPrefix(s[idx+1:], " ") {
		return "", "", false // e.g. a URL or time, not a key
	}
	return key, rest, true
}

func (p *yamlParser) parseMap(indent int) (any, error) {
	m := map[string]any{}
	for p.i < len(p.lines) {
		l := p.lines[p.i]
		if l.indent < indent {
			break
		}
		if l.indent > indent {
			return nil, fmt.Errorf("line %d: unexpected indentation", l.no)
		}
		key, rest, ok := splitKey(l.text)
		if !ok {
			break
		}
		if _, dup := m[key]; dup {
			return nil, fmt.Errorf("line %d: duplicate key %q", l.no, key)
		}
		p.i++
		rest = stripComment(rest)
		switch {
		case rest == "|" || rest == ">" || rest == "|-" || rest == ">-":
			var parts []string
			for p.i < len(p.lines) && p.lines[p.i].indent > indent {
				parts = append(parts, p.lines[p.i].text)
				p.i++
			}
			sep := "\n"
			if strings.HasPrefix(rest, ">") {
				sep = " "
			}
			m[key] = strings.Join(parts, sep)
		case rest != "":
			m[key] = parseScalar(rest)
		default:
			if p.i < len(p.lines) && p.lines[p.i].indent > indent {
				v, err := p.parseNode(p.lines[p.i].indent)
				if err != nil {
					return nil, err
				}
				m[key] = v
			} else if p.i < len(p.lines) && p.lines[p.i].indent == indent &&
				(p.lines[p.i].text == "-" || strings.HasPrefix(p.lines[p.i].text, "- ")) {
				v, err := p.parseList(indent)
				if err != nil {
					return nil, err
				}
				m[key] = v
			} else {
				m[key] = nil
			}
		}
	}
	return m, nil
}

func (p *yamlParser) parseList(indent int) (any, error) {
	var out []any
	for p.i < len(p.lines) {
		l := p.lines[p.i]
		if l.indent != indent || !(l.text == "-" || strings.HasPrefix(l.text, "- ")) {
			break
		}
		content := strings.TrimSpace(strings.TrimPrefix(l.text, "-"))
		if content == "" {
			p.i++
			if p.i < len(p.lines) && p.lines[p.i].indent > indent {
				v, err := p.parseNode(p.lines[p.i].indent)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			} else {
				out = append(out, nil)
			}
			continue
		}
		if _, _, ok := splitKey(content); ok {
			// list-of-maps: rewrite as virtual indented map line
			p.lines[p.i] = yamlLine{indent + 2, content, l.no}
			v, err := p.parseMap(indent + 2)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
			continue
		}
		p.i++
		out = append(out, parseScalar(stripComment(content)))
	}
	return out, nil
}

func stripComment(s string) string {
	if strings.HasPrefix(s, "\"") || strings.HasPrefix(s, "'") {
		return s
	}
	if idx := strings.Index(s, " #"); idx >= 0 {
		return strings.TrimSpace(s[:idx])
	}
	return s
}

func parseScalar(s string) any {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if inner == "" {
			return []any{}
		}
		var out []any
		for _, part := range strings.Split(inner, ",") {
			out = append(out, parseScalar(part))
		}
		return out
	}
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		if s[0] == '"' {
			if u, err := strconv.Unquote(s); err == nil {
				return u
			}
		}
		return s[1 : len(s)-1]
	}
	switch strings.ToLower(s) {
	case "true", "yes":
		return true
	case "false", "no":
		return false
	case "null", "~", "":
		return nil
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && regexp.MustCompile(`^-?\d+\.\d+$`).MatchString(s) {
		return f
	}
	return s
}

// --- generic accessors ---

func getMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	return nil
}
func getStr(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	switch v := m[key].(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}
func getInt(m map[string]any, key string, def int) int {
	if m == nil {
		return def
	}
	switch v := m[key].(type) {
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
func getStrSlice(m map[string]any, key string) []string {
	if m == nil {
		return nil
	}
	switch v := m[key].(type) {
	case []any:
		var out []string
		for _, e := range v {
			out = append(out, fmt.Sprint(e))
		}
		return out
	case string:
		if v == "" {
			return nil
		}
		return []string{v}
	}
	return nil
}

// RejectEmbeddedCredentials walks parsed config; any credential-like key
// with a non-empty literal value (not an env reference) is an error.
// Bot definitions are shared via Git and must never carry secrets.
var credKeyRe = regexp.MustCompile(`(?i)(api[_-]?key|access[_-]?token|auth[_-]?token|password|passwd|secret|private[_-]?key|credential)`)

func RejectEmbeddedCredentials(v any, path string) error {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			p := k
			if path != "" {
				p = path + "." + k
			}
			if credKeyRe.MatchString(k) {
				if s, ok := val.(string); ok && strings.TrimSpace(s) != "" &&
					!strings.HasPrefix(s, "env:") && !strings.HasPrefix(s, "${") {
					return fmt.Errorf("%s: embedded credential literal is forbidden; use env:VAR_NAME reference instead", p)
				}
			}
			if err := RejectEmbeddedCredentials(val, p); err != nil {
				return err
			}
		}
	case []any:
		for i, e := range t {
			if err := RejectEmbeddedCredentials(e, fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	}
	return nil
}
