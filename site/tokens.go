package site

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// Tokens compiles the phosphene theme from the vendored piggy token subset into CSS variables.
// Key order matters (it is the CSS order), so the JSON is decoded into ordered objects.

const tokenTheme = "phosphene"

var tokenAxes = []string{"font", "measure", "radius"}

// Obj is a JSON object that keeps its key order.
type Obj struct {
	Keys []string
	Vals map[string]any
}

func (o *Obj) Get(k string) (any, bool) {
	if o == nil {
		return nil, false
	}
	v, ok := o.Vals[k]
	return v, ok
}

func (o *Obj) Set(k string, v any) {
	if _, ok := o.Vals[k]; !ok {
		o.Keys = append(o.Keys, k)
	}
	o.Vals[k] = v
}

func ParseTokens(b []byte) (*Obj, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	v, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	o, ok := v.(*Obj)
	if !ok {
		return nil, fmt.Errorf("token set is not a JSON object")
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("token set has trailing data")
	}
	return o, nil
}

func decodeValue(dec *json.Decoder) (any, error) {
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch d := t.(type) {
	case json.Delim:
		switch d {
		case '{':
			o := &Obj{Vals: map[string]any{}}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				o.Set(kt.(string), v)
			}
			_, err := dec.Token()
			return o, err
		case '[':
			var a []any
			for dec.More() {
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				a = append(a, v)
			}
			_, err := dec.Token()
			return a, err
		}
	}
	return t, nil
}

var refRe = regexp.MustCompile(`^\{([^}]+)\}$`)

func resolveRef(tokens *Obj, value any) (any, error) {
	s, ok := value.(string)
	if !ok {
		return value, nil
	}
	m := refRe.FindStringSubmatch(s)
	if m == nil {
		return value, nil
	}
	var node any = tokens
	for _, part := range strings.Split(m[1], ".") {
		o, ok := node.(*Obj)
		if !ok {
			return nil, fmt.Errorf("unresolved token reference %s", s)
		}
		if node, ok = o.Get(part); !ok {
			return nil, fmt.Errorf("unresolved token reference %s", s)
		}
	}
	if o, ok := node.(*Obj); ok {
		if v, ok := o.Get("$value"); ok {
			node = v
		}
	}
	return resolveRef(tokens, node)
}

func cssString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	case bool:
		return fmt.Sprint(x)
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = cssString(e)
		}
		return strings.Join(parts, ",")
	}
	return fmt.Sprint(v)
}

func fontFamily(v any) string {
	a, ok := v.([]any)
	if !ok {
		return cssString(v)
	}
	parts := make([]string, len(a))
	for i, e := range a {
		f := cssString(e)
		if strings.Contains(f, " ") {
			f = "'" + f + "'"
		}
		parts[i] = f
	}
	return strings.Join(parts, ", ")
}

func objAt(o *Obj, path ...string) (*Obj, error) {
	var node any = o
	for _, p := range path {
		n, ok := node.(*Obj)
		if !ok {
			return nil, fmt.Errorf("token set has no %s", strings.Join(path, "."))
		}
		if node, ok = n.Get(p); !ok {
			return nil, fmt.Errorf("token set has no %s", strings.Join(path, "."))
		}
	}
	n, ok := node.(*Obj)
	if !ok {
		return nil, fmt.Errorf("token set %s is not an object", strings.Join(path, "."))
	}
	return n, nil
}

// PickTokens is the part of the token set this site uses; parity with upstream compares only this.
func PickTokens(tokens *Obj) (*Obj, error) {
	out := &Obj{Vals: map[string]any{}}
	for _, k := range []string{"primitive", "semantic"} {
		o, err := objAt(tokens, k, tokenTheme)
		if err != nil {
			return nil, err
		}
		out.Set(k, o)
	}
	for _, a := range tokenAxes {
		o, err := objAt(tokens, a)
		if err != nil {
			return nil, err
		}
		out.Set(a, o)
	}
	return out, nil
}

// CanonicalJSON serialises an ordered token object, so two picks compare as JSON.stringify would.
func CanonicalJSON(v any) string {
	switch x := v.(type) {
	case *Obj:
		parts := make([]string, len(x.Keys))
		for i, k := range x.Keys {
			kb, _ := json.Marshal(k)
			parts[i] = string(kb) + ":" + CanonicalJSON(x.Vals[k])
		}
		return "{" + strings.Join(parts, ",") + "}"
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = CanonicalJSON(e)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case json.Number:
		return x.String()
	case nil:
		return "null"
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func CompileTokens(tokens *Obj) (string, error) {
	semantic, err := objAt(tokens, "semantic", tokenTheme)
	if err != nil {
		return "", fmt.Errorf("no semantic.%s in token set", tokenTheme)
	}
	var lines []string
	for _, role := range semantic.Keys {
		if strings.HasPrefix(role, "$") {
			continue
		}
		v, err := resolveRef(tokens, semantic.Vals[role])
		if err != nil {
			return "", err
		}
		lines = append(lines, fmt.Sprintf("  --ut-%s: %s;", role, cssString(v)))
	}
	font, err := objAt(tokens, "font")
	if err != nil {
		return "", err
	}
	for _, k := range []string{"display", "body"} {
		f, err := objAt(font, k)
		if err != nil {
			return "", err
		}
		raw, _ := f.Get("$value")
		v, err := resolveRef(tokens, raw)
		if err != nil {
			return "", err
		}
		lines = append(lines, fmt.Sprintf("  --ut-font-%s: %s;", k, fontFamily(v)))
	}
	lines = append(lines, "  --ut-font-mono: 'JetBrains Mono', ui-monospace, monospace;")
	for _, axis := range []struct{ name, prefix string }{{"measure", "--ut-"}, {"radius", "--ut-radius-"}} {
		o, err := objAt(tokens, axis.name)
		if err != nil {
			return "", err
		}
		for _, k := range o.Keys {
			if strings.HasPrefix(k, "$") {
				continue
			}
			e, ok := o.Vals[k].(*Obj)
			if !ok {
				return "", fmt.Errorf("token %s.%s is not an object", axis.name, k)
			}
			raw, _ := e.Get("$value")
			val := cssString(raw)
			if axis.name == "measure" {
				val = strings.ReplaceAll(val, "--piggy-", "--ut-")
			}
			lines = append(lines, fmt.Sprintf("  %s%s: %s;", axis.prefix, k, val))
		}
	}
	return "/* GENERATED by site/tokens.go from tokens/phosphene.tokens.json (piggy:" + tokenTheme + "). Do not edit. */\n:root {\n  color-scheme: dark;\n" + strings.Join(lines, "\n") + "\n}\n", nil
}
