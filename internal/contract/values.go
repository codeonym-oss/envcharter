package contract

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	strongLen = 10
	// Symbols are the characters strong-password counts as symbols.
	Symbols = "!\"#$%&'()*+,-./:;<=>?@[]^_`{|}~\\"
)

var policies = map[string]func(string) string{
	"strong-password": func(v string) string {
		classes := []struct{ name, set string }{
			{"uppercase letters", "ABCDEFGHIJKLMNOPQRSTUVWXYZ"}, {"lowercase letters", "abcdefghijklmnopqrstuvwxyz"},
			{"digits", "0123456789"}, {"symbols", Symbols},
		}
		var bad []string
		if n := utf8.RuneCountInString(v); n < strongLen {
			bad = append(bad, fmt.Sprintf("needs %d characters, has %d", strongLen, n))
		}
		for _, c := range classes {
			n := 0
			for _, r := range v {
				if strings.ContainsRune(c.set, r) {
					n++
				}
			}
			if n < 2 {
				bad = append(bad, fmt.Sprintf("needs 2 %s, has %d", c.name, n))
			}
		}
		return strings.Join(bad, "; ")
	},
	"alnum": matcher(`^[A-Za-z0-9]+$`, "must be ASCII letters and digits only"),
	"hex":   matcher(`^[0-9a-fA-F]+$`, "must be hexadecimal"),
}

func PolicyNames() []string { return []string{"strong-password", "alnum", "hex"} }

func matcher(re, msg string) func(string) string {
	r := regexp.MustCompile(re)
	return func(v string) string {
		if r.MatchString(v) {
			return ""
		}
		return msg
	}
}

func checkURL(v string) string {
	u, err := url.Parse(v)
	switch {
	case err != nil: // err quotes the value, so it must not be shown
		return "not a valid URL"
	case u.Scheme == "" || !strings.Contains(v, "://"):
		return "not a URL: no scheme"
	}
	return ""
}

var types = map[string]func(string) string{
	"string":  func(string) string { return "" },
	"int":     matcher(`^[+-]?\d+$`, "not an integer"),
	"float":   matcher(`^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$`, "not a number"),
	"boolean": matcher(`^(?i:true|false|1|0|yes|no)$`, "not a boolean (true, false, 1, 0, yes or no)"),
	"email":   matcher(`^[^@\s]+@[^@\s]+\.[^@\s]+$`, "not an email address"),
	"path":    matcher(`^(/|[A-Za-z]:[\\/])`, "not an absolute path"),
	"url":     checkURL,
	"base-url": func(v string) string {
		if msg := checkURL(v); msg != "" {
			return msg
		}
		if strings.HasSuffix(v, "/") {
			return "must not end in a slash"
		}
		return ""
	},
}

// Check is one failed rule about a value: a code and why.
type Check struct{ Code, Detail string }

// CheckValue applies the rules that depend on the value alone.
func (d *Directive) CheckValue(v string) []Check {
	var out []Check
	n := utf8.RuneCountInString(v)
	if d.Len != nil && n != *d.Len {
		out = append(out, Check{Length, fmt.Sprintf("must be %d characters, is %d", *d.Len, n)})
	}
	if d.MinLen != nil && n < *d.MinLen {
		out = append(out, Check{Length, fmt.Sprintf("must be at least %d characters, is %d", *d.MinLen, n)})
	}
	if d.MaxLen != nil && n > *d.MaxLen {
		out = append(out, Check{Length, fmt.Sprintf("must be at most %d characters, is %d", *d.MaxLen, n)})
	}
	if f := types[d.Type]; f != nil {
		if msg := f(v); msg != "" {
			out = append(out, Check{Type, msg})
		}
	}
	if d.OneOf != nil && !slices.Contains(d.OneOf, v) {
		out = append(out, Check{OneOf, "must be one of " + strings.Join(d.OneOf, ", ")})
	}
	if f := policies[d.Policy]; f != nil {
		if msg := f(v); msg != "" {
			out = append(out, Check{Policy, d.Policy + ": " + msg})
		}
	}
	return out
}
