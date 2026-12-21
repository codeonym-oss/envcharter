// Package contract is the envcharter format: it parses env files with their
// `# @env` directives and judges values. It does no I/O.
package contract

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var (
	TokenRE     = regexp.MustCompile(`<CHANGE_ME(?::([^>]*))?>`)
	keyRE       = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	assignRE    = regexp.MustCompile(`^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)=(.*)$`)
	directiveRE = regexp.MustCompile(`^\s*#\s*(@env(?:-file)?)(?:\s|$)`)
	dollarRE    = regexp.MustCompile(`\$(\{|[A-Za-z_])`)
	commentRE   = regexp.MustCompile(`\s#`)
	afterRE     = regexp.MustCompile(`^(\s*|\s+#.*)$`)
)

const unclosed = "opens a quote and does not close it on this line; values over several lines are not supported"

// Entry is one KEY=value line. Lines are 1-based, columns are byte offsets.
type Entry struct {
	Key, Raw, Value  string // Raw is as written, Value is without its quotes
	Line             int
	KeyCol, ValueCol int
	Directive        *Directive // never nil; empty when the key has none
	Hazards          []string
	LastLine         int // after Line when an unclosed quote runs over more lines
}

// Unclosed reports a quote that does not end on its line.
func (e *Entry) Unclosed() bool { return len(e.Hazards) == 1 && e.Hazards[0] == unclosed }

func (e *Entry) HasToken() bool { return TokenRE.MatchString(e.Value) }

// Embedded reports whether the placeholder is only a part of the value.
func (e *Entry) Embedded() bool {
	return e.HasToken() && TokenRE.FindString(e.Value) != e.Value
}

// Document is a parsed spec or env file.
type Document struct {
	Lines    []string
	Header   *Header
	Entries  []*Entry
	Problems []Finding // File is left empty
	byKey    map[string]*Entry
}

// Get returns the last entry for key, which is the one readers use.
func (d *Document) Get(key string) *Entry { return d.byKey[key] }

// HasDirectives reports whether any @env or @env-file line is in the file.
func (d *Document) HasDirectives() bool {
	return slices.ContainsFunc(d.Lines, directiveRE.MatchString)
}

// Parse reads a file. It never fails: whatever it cannot read is in Problems.
func Parse(text string) *Document {
	text = strings.TrimPrefix(text, "\ufeff")
	doc := &Document{byKey: map[string]*Entry{}}
	doc.Lines = strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var pending *Directive
	problem := func(code, key string, line, start, end int, detail string) {
		doc.Problems = append(doc.Problems, Finding{Code: code, Key: key, Line: line, Start: start, End: end, Detail: detail})
	}
	dangling := func() {
		if pending != nil {
			problem(BadSpec, "", pending.Line, 0, len(doc.Lines[pending.Line-1]),
				"this directive has no key: write one @env line directly above each key")
		}
		pending = nil
	}
	skipTo := 0
	for i, line := range doc.Lines {
		no := i + 1
		if no <= skipTo {
			continue
		}
		if m := directiveRE.FindStringSubmatchIndex(line); m != nil {
			if line[m[2]:m[3]] == "@env" {
				dangling()
				pending = parseDirective(line, no, m[3])
				continue
			}
			h := parseHeader(line, no, m[3])
			if doc.Header != nil {
				h.Errors = append(h.Errors, "only one @env-file line is allowed")
			} else if len(doc.Entries) > 0 {
				h.Errors = append(h.Errors, "@env-file must come before the first key")
				h.Target, h.LayerOn = "", ""
			}
			for _, e := range h.Errors {
				problem(BadSpec, "", no, m[2], len(line), e)
			}
			if doc.Header == nil {
				doc.Header = h
			}
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || trimmed[0] == '#' {
			continue
		}
		m := assignRE.FindStringSubmatchIndex(line)
		if m == nil {
			problem(Syntax, "", no, 0, len(line), "not a KEY=value line (no spaces around =, and names use A-Z, 0-9 and _), so it is ignored here")
			continue
		}
		e := &Entry{Key: line[m[2]:m[3]], Line: no, KeyCol: m[2], ValueCol: m[4]}
		e.Raw = strings.TrimSpace(line[m[4]:m[5]])
		e.Value, e.Hazards = Decode(line[m[4]:m[5]])
		e.LastLine = no
		if e.Unclosed() {
			// The next lines may be a private key: they must not be read as
			// keys, whose names appear in findings.
			for j := no; j < len(doc.Lines); j++ {
				if strings.IndexByte(doc.Lines[j], e.Raw[0]) >= 0 {
					e.LastLine, skipTo = j+1, j+1
					break
				}
			}
		}
		if e.Directive = pending; pending == nil {
			e.Directive = &Directive{}
		}
		pending = nil
		for _, msg := range e.Directive.Errors {
			problem(BadSpec, e.Key, e.Directive.Line, 0, len(doc.Lines[e.Directive.Line-1]), msg)
		}
		for _, msg := range e.Hazards {
			problem(Hazard, e.Key, no, e.ValueCol, len(line), msg)
		}
		if first := doc.byKey[e.Key]; first != nil {
			problem(Duplicate, e.Key, no, e.KeyCol, e.KeyCol+len(e.Key), fmt.Sprintf("already assigned on line %d; the last one wins", first.Line))
		}
		doc.byKey[e.Key] = e
		doc.Entries = append(doc.Entries, e)
	}
	dangling()
	return doc
}

// Decode returns the value a raw right-hand side stands for, and why readers
// (docker compose, shells, dotenv libraries) would not all agree on it.
func Decode(raw string) (string, []string) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", nil
	}
	var hazards []string
	if q := v[0]; q == '"' || q == '\'' {
		end := -1
		for i := 1; i < len(v); i++ {
			if v[i] == '\\' {
				i++
			} else if v[i] == q {
				end = i
				break
			}
		}
		if end < 0 {
			return v, []string{unclosed}
		}
		inner := v[1:end]
		if !afterRE.MatchString(v[end+1:]) {
			hazards = append(hazards, "has text after the closing quote, which docker compose drops")
		}
		switch {
		case q == '\'' && strings.Contains(inner, `\'`):
			hazards = append(hazards, `escapes a single quote inside single quotes, which only some readers support`)
		case q == '"' && strings.Contains(inner, `\`):
			hazards = append(hazards, "has a backslash inside double quotes, which docker compose reads as an escape; use single quotes")
		}
		if q == '"' && expands(inner) {
			hazards = append(hazards, "has a $ that docker compose replaces from the shell; use single quotes")
		}
		return inner, hazards
	}
	if m := commentRE.FindStringIndex(v); m != nil {
		hazards = append(hazards, "has a # after a space, which ends the value for some readers; quote the value, or move the comment to its own line")
		v = strings.TrimSpace(v[:m[0]])
	} else if v[0] == '#' {
		hazards = append(hazards, "starts with #, which some readers take for a comment; quote the value")
	}
	if expands(v) {
		hazards = append(hazards, "has a $ that docker compose replaces from the shell; use single quotes")
	}
	return v, hazards
}

func expands(v string) bool { return dollarRE.MatchString(strings.ReplaceAll(v, "$$", "")) }

var bareRE = regexp.MustCompile(`^[^\s'"#$\\` + "`" + `]*$`)

// Encode writes a value so that every reader gets it back unchanged.
func Encode(value string) (string, error) {
	switch {
	case bareRE.MatchString(value):
		return value, nil
	case strings.ContainsAny(value, "'\n\r") || strings.HasSuffix(value, `\`):
		return "", fmt.Errorf("the value holds a single quote, a line break or a final backslash, which no quoting style writes safely")
	}
	return "'" + value + "'", nil
}
