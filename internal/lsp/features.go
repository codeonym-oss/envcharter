package lsp

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/codeonym-oss/envcharter/internal/contract"
	"github.com/codeonym-oss/envcharter/internal/fill"
	"github.com/codeonym-oss/envcharter/internal/project"
)

// directiveLine is an @env or @env-file line, seen the same way.
type directiveLine struct {
	start, end int // of the @env word
	tokens     []contract.Token
	header     bool
	entry      *contract.Entry // the key below, if any
}

func directiveAt(doc *contract.Document, line int) *directiveLine {
	text := doc.Lines[line-1]
	at := strings.Index(text, "@env")
	if h := doc.Header; h != nil && h.Line == line {
		return &directiveLine{at, at + len("@env-file"), h.Tokens, true, nil}
	}
	for _, e := range doc.Entries {
		if e.Directive.Line == line {
			return &directiveLine{at, at + len("@env"), e.Directive.Tokens, false, e}
		}
	}
	return nil
}

func entryAt(doc *contract.Document, line int) *contract.Entry {
	i := slices.IndexFunc(doc.Entries, func(e *contract.Entry) bool { return e.Line == line })
	if i < 0 {
		return nil
	}
	return doc.Entries[i]
}

// envOf is the env file whose folder the references in path start from.
func (s *server) envOf(path string, doc *contract.Document) string {
	if s.proj.IsSpec(path) {
		return project.Target(path, doc)
	}
	return path
}

func (s *server) hover(path string, doc *contract.Document, p docParams) any {
	line := p.Position.Line + 1
	at := toByte(doc.Lines[line-1], p.Position.Character)
	markdown := func(text string, start, end int) any {
		return map[string]any{"contents": map[string]any{"kind": "markdown", "value": text}, "range": lineSpan(doc.Lines, line, start, end)}
	}
	if d := directiveAt(doc, line); d != nil {
		for _, t := range d.tokens {
			if at >= t.Start && at <= t.End && contract.Docs[t.Name] != "" {
				return markdown("**"+t.Name+"**\n\n"+contract.Docs[t.Name], t.Start, t.End)
			}
		}
		return nil
	}
	e := entryAt(doc, line)
	if e == nil {
		return nil
	}
	// The value is never shown: editors get screen-shared.
	source, dir := doc, e.Directive
	if !s.proj.IsSpec(path) {
		_, spec := s.proj.SpecFor(path)
		if spec == nil || spec.Get(e.Key) == nil {
			return nil
		}
		source, dir = spec, spec.Get(e.Key).Directive
	}
	if len(dir.Tokens) == 0 {
		return nil
	}
	text := "`" + strings.TrimSpace(source.Lines[dir.Line-1]) + "`"
	for _, t := range dir.Tokens {
		if contract.Docs[t.Name] != "" {
			text += "\n\n**" + t.Name + "**: " + contract.Docs[t.Name]
		}
	}
	return markdown(text, e.KeyCol, e.KeyCol+len(e.Key))
}

func (s *server) definition(path string, doc *contract.Document, p docParams) any {
	line := p.Position.Line + 1
	at := toByte(doc.Lines[line-1], p.Position.Character)
	env := s.envOf(path, doc)
	d := directiveAt(doc, line)
	if d == nil {
		// From a key in an env file to its declaration.
		if e := entryAt(doc, line); e != nil && !s.proj.IsSpec(path) {
			if spec, sd := s.proj.SpecFor(path); sd != nil && sd.Get(e.Key) != nil {
				return keyLocation(spec, sd, e.Key)
			}
		}
		return nil
	}
	for _, t := range d.tokens {
		if at < t.Start || at > t.End {
			continue
		}
		switch t.Name {
		case "same-as", "differs-from":
			target, key := project.ResolveRef(env, t.Value)
			if target == path {
				return keyLocation(path, doc, key)
			}
			// Specs lead to specs and env files to env files.
			if s.proj.IsSpec(path) {
				if target == env {
					return keyLocation(path, doc, key)
				}
				spec, sd := s.proj.SpecFor(target)
				if sd == nil {
					return nil
				}
				return keyLocation(spec, sd, key)
			}
			if other, err := s.proj.Parse(target); err == nil {
				return keyLocation(target, other, key)
			}
		case "layer-on":
			if base, _ := project.ResolveRef(env, t.Value+":"); base != "" {
				if spec, _ := s.proj.SpecFor(base); spec != "" {
					return location{URI: toURI(spec)}
				}
			}
		case "target":
			if _, err := s.proj.Read(env); err == nil {
				return location{URI: toURI(env)}
			}
		}
	}
	return nil
}

func keyLocation(path string, doc *contract.Document, key string) any {
	e := doc.Get(key)
	if e == nil {
		return nil
	}
	return location{toURI(path), lineSpan(doc.Lines, e.Line, e.KeyCol, e.KeyCol+len(key))}
}

type item struct {
	Label         string   `json:"label"`
	Kind          int      `json:"kind"`
	Documentation string   `json:"documentation,omitempty"`
	TextEdit      textEdit `json:"textEdit"`
}

const (
	kindField = 5
	kindValue = 12
	kindRef   = 18
)

func (s *server) completion(path string, doc *contract.Document, p docParams) any {
	line := p.Position.Line + 1
	text := doc.Lines[line-1]
	at := toByte(text, p.Position.Character)
	before := text[:at]
	trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(before), "#"))
	items := []item{}
	add := func(from int, label, insert, help string, kind int) {
		items = append(items, item{label, kind, help, textEdit{lineSpan(doc.Lines, line, from, at), insert}})
	}
	if !strings.HasPrefix(strings.TrimSpace(before), "#") {
		return items
	}
	from := strings.LastIndexAny(before, " \t") + 1
	word := before[from:]
	if !strings.Contains(trimmed, " ") && strings.HasPrefix("@env-file", trimmed) && trimmed != "" && word != "" {
		add(from, "@env", "@env ", "Declares rules for the key on the next line.", kindField)
		if s.proj.IsSpec(path) && doc.Header == nil {
			add(from, "@env-file", "@env-file ", "Relates this spec to other files.", kindField)
		}
		return items
	}
	kind := ""
	if f := strings.Fields(trimmed); len(f) > 0 {
		kind = f[0]
	}
	name, value, hasValue := strings.Cut(word, "=")
	valueFrom := from + len(name) + 1
	switch {
	case kind != "@env" && kind != "@env-file":
	case !hasValue:
		names := contract.FileParams
		if kind == "@env" {
			names = append(slices.Clone(contract.Flags), contract.Params...)
		}
		for _, n := range names {
			insert := n + "="
			if slices.Contains(contract.Flags, n) {
				insert = n
			}
			if !strings.Contains(before[:from], " "+n) {
				add(from, n, insert, contract.Docs[n], kindField)
			}
		}
	case name == "same-as" || name == "differs-from":
		s.completeRef(path, doc, value, valueFrom, add)
	case name == "layer-on":
		env := s.envOf(path, doc)
		for _, other := range s.targets() {
			if rel, err := filepath.Rel(filepath.Dir(env), other); err == nil && other != env {
				add(valueFrom, filepath.ToSlash(rel), filepath.ToSlash(rel), "", kindRef)
			}
		}
	default:
		for _, v := range map[string][]string{"type": contract.Types, "policy": contract.PolicyNames(),
			"rotatable": contract.Rotation, "required": {"true", "false"}}[name] {
			add(valueFrom, v, v, "", kindValue)
		}
	}
	return items
}

func (s *server) completeRef(path string, doc *contract.Document, value string, from int, add func(int, string, string, string, int)) {
	env := s.envOf(path, doc)
	refs := func(prefix string, d *contract.Document) {
		for _, e := range d.Entries {
			add(from, prefix+":"+e.Key, prefix+":"+e.Key, "", kindRef)
		}
	}
	refs("", doc)
	for _, spec := range s.proj.Specs {
		other, err := s.proj.Parse(spec)
		if err != nil || project.Target(spec, other) == env {
			continue
		}
		if rel, err := filepath.Rel(filepath.Dir(env), project.Target(spec, other)); err == nil && !strings.ContainsAny(rel, " \t") {
			refs(filepath.ToSlash(rel), other)
		}
	}
}

func (s *server) targets() []string {
	var out []string
	for _, spec := range s.proj.Specs {
		if doc, err := s.proj.Parse(spec); err == nil {
			out = append(out, project.Target(spec, doc))
		}
	}
	return out
}

// codeAction offers to fill a placeholder in an env file.
func (s *server) codeAction(path string, doc *contract.Document, p docParams) any {
	actions := []any{}
	if s.proj.IsSpec(path) {
		return actions
	}
	_, spec := s.proj.SpecFor(path)
	if spec == nil {
		return actions
	}
	for _, e := range doc.Entries {
		want := spec.Get(e.Key)
		if e.Line < p.Range.Start.Line+1 || e.Line > p.Range.End.Line+1 || !e.HasToken() || want == nil || len(want.Directive.Errors) > 0 {
			continue
		}
		title, value := "", ""
		if v, ok := s.proj.Lookup(path, want.Directive.SameAs); want.Directive.SameAs != "" && ok && v != "" && !contract.TokenRE.MatchString(v) {
			title, value = "Copy from "+want.Directive.SameAs, fill.Render(e.Value, v)
		} else if v, err := fill.Secret(want.Directive); err == nil && !e.Embedded() {
			title, value = "Generate a secret for "+e.Key, v
		} else {
			continue
		}
		enc, err := contract.Encode(value)
		if err != nil {
			continue
		}
		line := doc.Lines[e.Line-1]
		actions = append(actions, map[string]any{"title": title, "kind": "quickfix", "edit": map[string]any{"changes": map[string]any{
			p.TextDocument.URI: []textEdit{{lineSpan(doc.Lines, e.Line, e.ValueCol, len(line)), enc}}}}})
	}
	return actions
}

var tokenTypes = []string{"keyword", "property", "string", "macro"}

const (
	tokKeyword = iota
	tokProperty
	tokString
	tokMacro
)

func (s *server) semanticTokens(_ string, doc *contract.Document, _ docParams) any {
	data := []int{}
	prevLine, prevChar := 0, 0
	emit := func(line, start, end, kind int) {
		r := lineSpan(doc.Lines, line, start, end)
		if r.End.Character <= r.Start.Character {
			return
		}
		if r.Start.Line != prevLine {
			prevChar = 0
		}
		data = append(data, r.Start.Line-prevLine, r.Start.Character-prevChar, r.End.Character-r.Start.Character, kind, 0)
		prevLine, prevChar = r.Start.Line, r.Start.Character
	}
	for i := range doc.Lines {
		if d := directiveAt(doc, i+1); d != nil {
			emit(i+1, d.start, d.end, tokKeyword)
			for _, t := range d.tokens {
				emit(i+1, t.Start, t.Start+len(t.Name), tokProperty)
				if t.ValueCol >= 0 {
					emit(i+1, t.ValueCol, t.End, tokString)
				}
			}
		} else if e := entryAt(doc, i+1); e != nil {
			line := doc.Lines[i]
			for _, m := range contract.TokenRE.FindAllStringIndex(line[e.ValueCol:], -1) {
				emit(i+1, e.ValueCol+m[0], e.ValueCol+m[1], tokMacro)
			}
		}
	}
	return map[string]any{"data": data}
}
