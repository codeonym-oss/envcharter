package contract

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	Types    = []string{"string", "int", "float", "boolean", "email", "url", "base-url", "path"}
	Rotation = []string{"self", "service", "false"}
	// Flags take no value; every other directive is written name=value.
	Flags  = []string{"nullable", "user-supplied", "fixed"}
	Params = []string{"required", "len", "min-len", "max-len", "type", "one-of", "policy",
		"same-as", "differs-from", "rotatable"}
	FileParams = []string{"target", "layer-on"}
)

// Docs is the one-line help for each directive, shown by editors.
var Docs = map[string]string{
	"required":      "`required=false`: the key may be absent. Keys are required by default.",
	"nullable":      "An empty value is acceptable.",
	"user-supplied": "Only a person can provide this value, such as a vendor's API key. An unfilled placeholder is a warning, not an error.",
	"fixed":         "The spec's value is the value. Changing it is an error.",
	"len":           "`len=N`: exact length in characters.",
	"min-len":       "`min-len=N`: minimum length in characters.",
	"max-len":       "`max-len=N`: maximum length in characters.",
	"type":          "`type=string|int|float|boolean|email|url|base-url|path`. `base-url` is a URL without a trailing slash; `path` is absolute.",
	"one-of":        "`one-of=a,b,c`: the value must be one of these.",
	"policy":        "`policy=strong-password|alnum|hex`: a named rule for the characters used.",
	"same-as":       "`same-as=FILE:KEY`: must equal that value. When the spec's value only contains the placeholder, must contain it. FILE is relative to the env file; leave it out for the same file (`same-as=:KEY`).",
	"differs-from":  "`differs-from=FILE:KEY`: must not equal that value.",
	"rotatable":     "`self`: this file holds the only copy. `service`: something else stores a copy that must change too. `false`: must never be rotated automatically.",
	"target":        "`target=PATH`: the env file this spec describes, relative to the spec. Default: the same name without `.spec`.",
	"layer-on":      "`layer-on=PATH`: the env file loaded before this one. Only keys that differ from it belong here.",
}

// Token is one word of a directive line, with its byte offsets in the line.
type Token struct {
	Name, Value          string
	Start, End, ValueCol int // ValueCol is -1 for a word without '='
}

// Directive is a parsed `# @env` line.
type Directive struct {
	Line                          int
	Tokens                        []Token
	Optional, Nullable            bool
	UserSupplied, Fixed           bool
	Len, MinLen, MaxLen           *int
	Type, Policy                  string
	OneOf                         []string
	SameAs, DiffersFrom, Rotation string
	Errors                        []string
}

// Header is a parsed `# @env-file` line.
type Header struct {
	Line            int
	Tokens          []Token
	Target, LayerOn string
	Errors          []string
}

var wordRE = regexp.MustCompile(`\S+`)

func tokenize(line string, from int) []Token {
	var out []Token
	for _, m := range wordRE.FindAllStringIndex(line[from:], -1) {
		t := Token{Start: from + m[0], End: from + m[1], ValueCol: -1}
		word := line[t.Start:t.End]
		name, value, ok := strings.Cut(word, "=")
		t.Name, t.Value = name, value
		if ok {
			t.ValueCol = t.Start + len(name) + 1
		}
		out = append(out, t)
	}
	return out
}

func parseHeader(line string, no, from int) *Header {
	h := &Header{Line: no, Tokens: tokenize(line, from)}
	seen := map[string]bool{}
	for _, t := range h.Tokens {
		switch {
		case !slices.Contains(FileParams, t.Name):
			h.Errors = append(h.Errors, fmt.Sprintf("unknown file directive %q (expected target= or layer-on=)", t.Name))
		case t.Value == "":
			h.Errors = append(h.Errors, t.Name+" needs a path")
		case seen[t.Name]:
			h.Errors = append(h.Errors, t.Name+" is written twice")
		case t.Name == "target":
			h.Target = t.Value
		default:
			h.LayerOn = t.Value
		}
		seen[t.Name] = true
	}
	if len(h.Tokens) == 0 {
		h.Errors = append(h.Errors, "@env-file says nothing: add target= or layer-on=")
	}
	return h
}

func parseDirective(line string, no, from int) *Directive {
	d := &Directive{Line: no, Tokens: tokenize(line, from)}
	seen := map[string]bool{}
	for _, t := range d.Tokens {
		if msg := d.apply(t); msg != "" {
			d.fail("%s", msg)
		} else if seen[t.Name] {
			d.fail("%s is written twice", t.Name)
		}
		seen[t.Name] = true
	}
	if len(d.Tokens) == 0 {
		d.fail("@env says nothing: add a directive or remove the line")
	}
	d.checkConsistency()
	return d
}

func (d *Directive) fail(format string, args ...any) {
	d.Errors = append(d.Errors, fmt.Sprintf(format, args...))
}

func oneOf(name, value string, allowed []string) string {
	if slices.Contains(allowed, value) {
		return ""
	}
	return fmt.Sprintf("%s must be one of %s, got %q", name, strings.Join(allowed, ", "), value)
}

func (d *Directive) apply(t Token) string {
	if slices.Contains(Flags, t.Name) {
		if t.ValueCol >= 0 {
			return t.Name + " is a flag and takes no value"
		}
		switch t.Name {
		case "nullable":
			d.Nullable = true
		case "user-supplied":
			d.UserSupplied = true
		case "fixed":
			d.Fixed = true
		}
		return ""
	}
	if !slices.Contains(Params, t.Name) {
		return fmt.Sprintf("unknown directive %q", t.Name)
	}
	if t.Value == "" {
		return t.Name + " needs a value: " + t.Name + "=…"
	}
	switch t.Name {
	case "required":
		d.Optional = t.Value == "false"
		return oneOf(t.Name, t.Value, []string{"true", "false"})
	case "len", "min-len", "max-len":
		n, err := strconv.ParseUint(t.Value, 10, 31)
		if err != nil {
			return fmt.Sprintf("%s must be a number, got %q", t.Name, t.Value)
		}
		v := int(n)
		*map[string]**int{"len": &d.Len, "min-len": &d.MinLen, "max-len": &d.MaxLen}[t.Name] = &v
	case "type":
		d.Type = t.Value
		return oneOf(t.Name, t.Value, Types)
	case "one-of":
		d.OneOf = strings.Split(t.Value, ",")
		if slices.Contains(d.OneOf, "") {
			return "one-of holds an empty choice; use nullable to allow an empty value"
		}
	case "policy":
		d.Policy = t.Value
		return oneOf(t.Name, t.Value, PolicyNames())
	case "rotatable":
		d.Rotation = t.Value
		return oneOf(t.Name, t.Value, Rotation)
	case "same-as", "differs-from":
		if _, key := SplitRef(t.Value); !keyRE.MatchString(key) {
			return fmt.Sprintf("%s must be FILE:KEY or :KEY, got %q", t.Name, t.Value)
		}
		if t.Name == "same-as" {
			d.SameAs = t.Value
		} else {
			d.DiffersFrom = t.Value
		}
	}
	return ""
}

// SplitRef splits FILE:KEY. FILE is empty for a reference inside the same file.
func SplitRef(ref string) (file, key string) {
	i := strings.LastIndex(ref, ":")
	if i < 0 {
		return "", ""
	}
	return ref[:i], ref[i+1:]
}

// Generatable reports whether random characters can satisfy the directive.
// The generator and the checks both use it, so they cannot disagree.
func (d *Directive) Generatable() bool {
	return !d.UserSupplied && !d.Fixed && d.SameAs == "" && d.OneOf == nil &&
		(d.Type == "" || d.Type == "string") &&
		(d.Len != nil || d.MinLen != nil || d.Policy != "")
}

// checkConsistency reports directives that contradict each other. These rules
// are about the declaration, so no value is involved.
func (d *Directive) checkConsistency() {
	if len(d.Errors) > 0 {
		return
	}
	if d.MinLen != nil && d.MaxLen != nil && *d.MinLen > *d.MaxLen {
		d.fail("min-len is greater than max-len")
	}
	if d.Len != nil && (d.MinLen != nil || d.MaxLen != nil) {
		d.fail("len already fixes the length: remove min-len and max-len")
	}
	if d.Policy == "strong-password" {
		for _, n := range []*int{d.Len, d.MaxLen} {
			if n != nil && *n < strongLen {
				d.fail("strong-password needs at least %d characters, and the length allows at most %d", strongLen, *n)
			}
		}
	}
	if d.Rotation == "self" || d.Rotation == "service" {
		switch {
		case d.Fixed:
			d.fail("fixed contradicts rotatable=%s: rotating changes the value", d.Rotation)
		case d.UserSupplied:
			d.fail("user-supplied contradicts rotatable=%s: the next value is issued elsewhere", d.Rotation)
		case d.SameAs != "":
			d.fail("same-as contradicts rotatable=%s: rotate the value it is copied from", d.Rotation)
		case (d.Type != "" && d.Type != "string") || d.OneOf != nil:
			d.fail("rotatable=%s contradicts type= or one-of=: nothing can generate that value", d.Rotation)
		case !d.Generatable():
			d.fail("rotatable=%s gives a generator nothing to aim at: add len=, min-len= or policy=", d.Rotation)
		}
	}
	if d.Fixed {
		if d.UserSupplied {
			d.fail("fixed contradicts user-supplied: the spec already holds the value")
		}
		if d.SameAs != "" {
			d.fail("fixed contradicts same-as: a pinned value cannot follow another file")
		}
		if d.DiffersFrom != "" {
			d.fail("fixed contradicts differs-from: the pinned value cannot move out of the way")
		}
		if d.Nullable {
			d.fail("fixed contradicts nullable: emptying the value changes it")
		}
	}
	if d.UserSupplied && d.SameAs != "" {
		d.fail("user-supplied contradicts same-as: the value is copied from another key")
	}
}
