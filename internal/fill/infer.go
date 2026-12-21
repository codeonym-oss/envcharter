package fill

import (
	"regexp"
	"strings"

	"github.com/codeonym-oss/envcharter/internal/contract"
)

var (
	secretNameRE  = regexp.MustCompile(`(?i)(^|_)(pass|password|passwd|passphrase|pw|pwd|secret|token|key|apikey|credentials?|private|salt|dsn|auth|webhook|cookie)(_|\d*$)`)
	secretValueRE = regexp.MustCompile(`^(sk-|pk-|gh[a-z]_|github_pat_|glpat-|xox|AKIA|ASIA|AIza|eyJ|-----BEGIN)`)
	userinfoRE    = regexp.MustCompile(`(://[^/\s:@]*:)([^/\s@]+)(@)`)
	placeholderRE = regexp.MustCompile(`(?i)^(<([^>]*)>|\$?\{([^}]*)\}|change[-_ ]?me|your[-_ ].*|x{3,}|todo|replace[-_ ].*)$`)
	commentedRE   = regexp.MustCompile(`^(\s*#\s*(?:export\s+)?[A-Za-z_][A-Za-z0-9_]*\s*=).*$`)
	hintRE        = regexp.MustCompile(`[^a-z0-9]+`)
)

// Infer drafts a spec from an existing env file or example. Whatever may be a
// secret becomes a placeholder, because specs are committed.
func Infer(text string) string {
	doc := contract.Parse(text)
	entries, rest := map[int]*contract.Entry{}, map[int]bool{}
	for _, e := range doc.Entries {
		entries[e.Line] = e
		for n := e.Line + 1; n <= e.LastLine; n++ {
			rest[n] = true
		}
	}
	skipped := map[int]bool{}
	for _, p := range doc.Problems {
		skipped[p.Line] = skipped[p.Line] || p.Code == contract.Syntax
	}
	var out []string
	for i, line := range doc.Lines {
		e := entries[i+1]
		switch {
		case rest[i+1]:
		case e == nil && skipped[i+1]:
			// It may be the rest of a multi-line secret.
			out = append(out, "# (a line envcharter could not read was left out here)")
		case e == nil:
			out = append(out, commentedRE.ReplaceAllString(line, "$1"))
		case e != doc.Get(e.Key): // a later line replaces this one
		case len(e.Directive.Tokens) > 0:
			value, _ := draft(e)
			if e.HasToken() || e.Directive.Fixed {
				value = e.Raw
			}
			out = append(out, e.Key+"="+value)
		default:
			value, directive := draft(e)
			out = append(out, "# @env "+directive, e.Key+"="+value)
		}
	}
	return strings.Join(out, "\n")
}

func draft(e *contract.Entry) (value, directive string) {
	token := func(hint string) string {
		if hint = strings.Trim(hintRE.ReplaceAllString(strings.ToLower(hint), "-"), "-"); hint == "" {
			hint = strings.ReplaceAll(strings.ToLower(e.Key), "_", "-")
		}
		return "<CHANGE_ME:" + hint + ">"
	}
	v := e.Value
	enc, err := contract.Encode(v)
	switch {
	case e.HasToken():
		return e.Raw, "type=string"
	case v == "" && secretNameRE.MatchString(e.Key):
		return "", "user-supplied"
	case v == "":
		return "", "nullable type=string"
	case placeholderRE.MatchString(v):
		m := placeholderRE.FindStringSubmatch(v)
		return token(m[2] + m[3]), "user-supplied"
	case e.Unclosed() || err != nil:
		return token(""), "user-supplied"
	case userinfoRE.MatchString(v):
		v = userinfoRE.ReplaceAllString(v, "${1}"+token("password")+"${3}")
		if enc, err = contract.Encode(v); err != nil {
			return token(""), "user-supplied"
		}
		return enc, "user-supplied type=url"
	}
	d := inferType(v)
	if secretValueRE.MatchString(v) || (secretNameRE.MatchString(e.Key) && d != "boolean") || (d == "string" && looksRandom(v)) || strings.ContainsAny(v, "?&") {
		return token(""), "user-supplied"
	}
	return enc, "type=" + d
}

func inferType(v string) string {
	for _, t := range []string{"int", "float", "boolean", "email", "url", "path"} {
		if d := (&contract.Directive{Type: t}); len(d.CheckValue(v)) == 0 {
			return t
		}
	}
	return "string"
}

func looksRandom(v string) bool {
	return len(v) >= 20 && !strings.ContainsAny(v, " ,") &&
		strings.ContainsAny(v, digits) && strings.ContainsAny(strings.ToLower(v), lower)
}
