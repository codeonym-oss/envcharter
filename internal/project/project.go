// Package project relates files to each other: which spec describes which env
// file, what a FILE:KEY reference points at, and what is wrong across them.
package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/codeonym-oss/envcharter/internal/contract"
)

// Project is a set of specs. Read is replaceable so an editor can serve files
// that are not saved yet.
type Project struct {
	Specs []string
	Read  func(path string) (string, error)
}

func ReadFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	return string(b), err
}

var skipDirs = []string{".git", ".hg", ".svn", "node_modules", ".venv", "venv", "__pycache__"}

// Walk calls visit for every env-like file under root, and returns the
// directories it could not read.
func Walk(root string, visit func(path string)) (unreadable []string) {
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			unreadable = append(unreadable, path)
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if path != root && slices.Contains(skipDirs, d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if IsEnv(path) {
			visit(path)
		}
		return nil
	})
	return unreadable
}

// Discover finds every spec under the roots.
func Discover(roots ...string) (specs, unreadable []string) {
	disk := &Project{Read: ReadFile}
	for _, root := range roots {
		unreadable = append(unreadable, Walk(root, func(p string) {
			if disk.IsSpec(p) {
				specs = append(specs, p)
			}
		})...)
	}
	slices.Sort(specs)
	return slices.Compact(specs), unreadable
}

func (p *Project) Parse(path string) (*contract.Document, error) {
	text, err := p.Read(path)
	if err != nil {
		return nil, err
	}
	return contract.Parse(text), nil
}

// IsSpec reports whether path is a spec: a *.spec.env file, or a template such
// as .env.example that has directives and no *.spec.env beside it.
func (p *Project) IsSpec(path string) bool {
	if IsSpecName(path) {
		return true
	}
	env, ok := templateOf(path)
	if !ok {
		return false
	}
	doc, err := p.Parse(path)
	if err != nil || !doc.HasDirectives() {
		return false
	}
	_, err = p.Read(specName(env))
	return err != nil
}

func specName(env string) string { return strings.TrimSuffix(env, ".env") + specSuffix }

// Target is the env file a spec describes.
func Target(spec string, doc *contract.Document) string {
	if doc.Header != nil && doc.Header.Target != "" {
		return resolve(filepath.Dir(spec), doc.Header.Target)
	}
	if env, ok := templateOf(spec); ok {
		return env
	}
	return strings.TrimSuffix(spec, specSuffix) + ".env"
}

func resolve(dir, path string) string {
	if path = filepath.FromSlash(path); filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(dir, path)
}

// SpecFor finds the spec that describes env: its own, else the one of the file
// it is a variant of. A target= wins over the name.
func (p *Project) SpecFor(env string) (string, *contract.Document) {
	for ok := IsEnv(env) && !IsSpecName(env) && !IsTemplate(env); ok; env, ok = baseOf(env) {
		if spec, doc := p.ownSpec(env); doc != nil {
			return spec, doc
		}
	}
	return "", nil
}

func (p *Project) ownSpec(env string) (string, *contract.Document) {
	candidates := append(slices.Clone(p.Specs), specName(env))
	for _, t := range Templates {
		candidates = append(candidates, env+t)
	}
	for _, s := range candidates {
		if doc, err := p.Parse(s); err == nil && Target(s, doc) == env && p.IsSpec(s) {
			return s, doc
		}
	}
	return "", nil
}

// Files returns the env files of a spec: its target, which may not exist, and
// the variants next to it that have no spec of their own.
func (p *Project) Files(spec string) ([]string, error) {
	doc, err := p.Parse(spec)
	if err != nil {
		return nil, err
	}
	target := Target(spec, doc)
	files := []string{target}
	siblings, err := os.ReadDir(filepath.Dir(target))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, f := range siblings {
		path := filepath.Join(filepath.Dir(target), f.Name())
		if _, hasBase := baseOf(path); path == target || f.IsDir() || !hasBase {
			continue
		}
		if s, _ := p.SpecFor(path); s == spec {
			files = append(files, path)
		}
	}
	return files, nil
}

// ResolveRef turns FILE:KEY, written for the env file env, into a path and key.
func ResolveRef(env, ref string) (path, key string) {
	file, key := contract.SplitRef(ref)
	if file == "" {
		return env, key
	}
	return resolve(filepath.Dir(env), file), key
}

type findings struct {
	file string
	list []contract.Finding
}

func (f *findings) entry(e *contract.Entry, code, detail string) {
	f.list = append(f.list, contract.Finding{Code: code, File: f.file, Key: e.Key, Line: e.Line,
		Start: e.ValueCol, End: e.ValueCol + len(e.Raw), Detail: detail})
}

func (f *findings) token(line int, t contract.Token, key, code, detail string) {
	f.list = append(f.list, contract.Finding{Code: code, File: f.file, Key: key, Line: line, Start: t.Start, End: t.End, Detail: detail})
}

func (f *findings) problems(doc *contract.Document) {
	for _, p := range doc.Problems {
		p.File = f.file
		f.list = append(f.list, p)
	}
}

func named(tokens []contract.Token, name string) contract.Token {
	i := slices.IndexFunc(tokens, func(t contract.Token) bool { return t.Name == name })
	return tokens[i]
}

// Lint checks a spec without looking at any env file.
func (p *Project) Lint(spec string) ([]contract.Finding, error) {
	doc, err := p.Parse(spec)
	if err != nil {
		return nil, err
	}
	f := &findings{file: spec}
	f.problems(doc)
	env := Target(spec, doc)
	for _, e := range doc.Entries {
		d := e.Directive
		if len(d.Errors) > 0 {
			continue
		}
		switch {
		case e.HasToken():
			if d.Fixed {
				f.entry(e, contract.BadSpec, "fixed pins the key to the spec's value, but that is still a placeholder")
			}
		case e.Value == "":
			if !d.Nullable && !d.UserSupplied {
				f.entry(e, contract.BadSpec, "the default is empty: add nullable if that is valid, or a <CHANGE_ME:hint> placeholder")
			}
		default:
			for _, c := range d.CheckValue(e.Value) {
				f.entry(e, c.Code, "the spec's own default breaks its directive: "+c.Detail)
			}
		}
		for name, ref := range map[string]string{"same-as": d.SameAs, "differs-from": d.DiffersFrom} {
			if ref != "" {
				p.lintRef(f, env, doc, e, named(d.Tokens, name))
			}
		}
	}
	if doc.Header != nil && doc.Header.LayerOn != "" {
		p.lintLayer(f, env, doc)
	}
	sortFindings(f.list)
	return f.list, nil
}

func (p *Project) lintRef(f *findings, env string, doc *contract.Document, e *contract.Entry, t contract.Token) {
	path, key := ResolveRef(env, t.Value)
	other := doc
	if path != env {
		if _, other = p.SpecFor(path); other == nil {
			f.token(e.Directive.Line, t, e.Key, contract.UnknownTo, t.Name+" names a file no spec describes, so the key cannot be checked here")
			return
		}
	}
	target := other.Get(key)
	if target == nil {
		f.token(e.Directive.Line, t, e.Key, contract.Ref, t.Name+" names a key that file's spec does not declare")
		return
	}
	if t.Name != "same-as" {
		return
	}
	// Follow the chain: a loop has no source, so nothing could ever fill it.
	type node struct{ path, key string }
	start, seen := node{env, e.Key}, map[node]bool{}
	for at := (node{path, key}); ; {
		if at == start {
			f.token(e.Directive.Line, t, e.Key, contract.BadSpec, "same-as leads back to this key, so the value has no source")
			return
		}
		if seen[at] || target == nil || target.Directive.SameAs == "" {
			return
		}
		seen[at] = true
		at.path, at.key = ResolveRef(at.path, target.Directive.SameAs)
		next := doc
		if at.path != env {
			_, next = p.SpecFor(at.path)
		}
		if next == nil {
			return
		}
		target = next.Get(at.key)
	}
}

// lintLayer reports keys that only repeat the base file: a copy is a second
// value nobody checks, and it drifts.
func (p *Project) lintLayer(f *findings, env string, doc *contract.Document) {
	t := named(doc.Header.Tokens, "layer-on")
	basePath := resolve(filepath.Dir(env), doc.Header.LayerOn)
	if basePath == env {
		f.token(doc.Header.Line, t, "", contract.BadSpec, "layer-on names this file itself")
		return
	}
	_, base := p.SpecFor(basePath)
	if base == nil {
		f.token(doc.Header.Line, t, "", contract.UnknownTo, "layer-on names a file no spec describes, so the layers cannot be compared")
		return
	}
	for _, e := range doc.Entries {
		b := base.Get(e.Key)
		if b == nil || b.Value != e.Value {
			continue
		}
		if e.Directive.DiffersFrom != "" {
			if path, key := ResolveRef(env, e.Directive.DiffersFrom); path == basePath && key == e.Key {
				continue
			}
		}
		f.entry(e, contract.Layer, "repeats the file it is layered on: remove it, or add differs-from="+doc.Header.LayerOn+":"+e.Key)
	}
}

// Check judges one env file of a spec. Findings about the spec itself come from
// Lint. A variant only holds overrides, so it may lack keys and change defaults.
func (p *Project) Check(spec, env string) (list []contract.Finding, exists bool, err error) {
	doc, err := p.Parse(spec)
	if err != nil {
		return nil, false, err
	}
	variant := env != Target(spec, doc)
	real, err := p.Parse(env)
	if os.IsNotExist(err) {
		return []contract.Finding{{Code: contract.NoFile, File: env, Detail: "does not exist: create it with `envcharter generate`"}}, false, nil
	} else if err != nil {
		return nil, false, err
	}
	f := &findings{file: env}
	for _, pr := range real.Problems {
		// The copy of a directive in the env file is judged where it is written.
		if pr.Code != contract.BadSpec {
			pr.File = env
			f.list = append(f.list, pr)
		}
	}
	for _, want := range doc.Entries {
		if doc.Get(want.Key) != want {
			continue
		}
		have := real.Get(want.Key)
		if have == nil {
			if !want.Directive.Optional && !variant {
				f.list = append(f.list, contract.Finding{Code: contract.Missing, File: env, Key: want.Key, Detail: "declared in the spec, absent from this file"})
			}
			continue
		}
		if len(want.Directive.Errors) == 0 {
			p.checkEntry(f, env, variant, want, have)
		}
	}
	for _, e := range real.Entries {
		if doc.Get(e.Key) == nil {
			f.list = append(f.list, contract.Finding{Code: contract.Orphan, File: env, Key: e.Key, Line: e.Line,
				Start: e.KeyCol, End: e.KeyCol + len(e.Key), Detail: "not declared in the spec"})
		}
	}
	sortFindings(f.list)
	return f.list, true, nil
}

func (p *Project) checkEntry(f *findings, env string, variant bool, want, have *contract.Entry) {
	d, before := want.Directive, len(f.list)
	switch {
	case d.Fixed:
		if !want.HasToken() && have.Value != want.Value {
			f.entry(have, contract.Fixed, "differs from the value pinned in the spec; this is structure, not a setting")
		}
		return
	case have.HasToken():
		// One finding: an unfilled value has no length or type worth reporting.
		if p.userSupplied(env, d) {
			f.entry(have, contract.Supply, "still the placeholder, and only you can supply it")
		} else {
			f.entry(have, contract.Unfilled, "still holds a <CHANGE_ME> placeholder")
		}
		return
	case have.Value == "":
		// Emptying a user-supplied key is a decision: "not using this".
		if !d.Nullable && !d.UserSupplied {
			f.entry(have, contract.Empty, "is empty; mark it nullable in the spec if that is valid")
		}
		return
	}
	for _, c := range d.CheckValue(have.Value) {
		f.entry(have, c.Code, c.Detail)
	}
	for _, r := range []struct {
		ref, code string
		wantMatch bool
	}{{d.SameAs, contract.Same, true}, {d.DiffersFrom, contract.Diff, false}} {
		if r.ref == "" {
			continue
		}
		other, ok := p.Lookup(env, r.ref)
		if !ok {
			// "Could not find it" must not read as "no mismatch found".
			f.entry(have, r.code, "cannot read "+r.ref)
			continue
		}
		match := other == have.Value
		if want.Embedded() {
			match = other != "" && strings.Contains(have.Value, other)
		}
		switch {
		case match == r.wantMatch:
		case !r.wantMatch:
			f.entry(have, r.code, "must differ from "+r.ref)
		case want.Embedded():
			f.entry(have, r.code, "does not contain the value of "+r.ref)
		default:
			f.entry(have, r.code, "does not match "+r.ref)
		}
	}
	if len(f.list) == before && !variant && !want.HasToken() && want.Value != "" && have.Value != want.Value {
		f.entry(have, contract.Drift, "differs from the spec's default")
	}
}

// userSupplied reports whether only a person can provide the value, here or at
// the end of a same-as chain.
func (p *Project) userSupplied(env string, d *contract.Directive) bool {
	for range 10 { // chains are short, and Lint reports loops
		if d.UserSupplied || d.SameAs == "" {
			return d.UserSupplied
		}
		path, key := ResolveRef(env, d.SameAs)
		_, doc := p.SpecFor(path)
		if doc == nil || doc.Get(key) == nil {
			return false
		}
		env, d = path, doc.Get(key).Directive
	}
	return false
}

// Lookup reads the value a reference points at. A key a variant does not
// override comes from the file it is a variant of.
func (p *Project) Lookup(env, ref string) (string, bool) {
	path, key := ResolveRef(env, ref)
	doc, err := p.Parse(path)
	if err == nil && doc.Get(key) == nil {
		if spec, sd := p.SpecFor(path); sd != nil && Target(spec, sd) != path {
			doc, err = p.Parse(Target(spec, sd))
		}
	}
	if err != nil || doc.Get(key) == nil {
		return "", false
	}
	return doc.Get(key).Value, true
}

func sortFindings(list []contract.Finding) {
	slices.SortStableFunc(list, func(a, b contract.Finding) int {
		if a.Line != b.Line {
			return a.Line - b.Line
		}
		return strings.Compare(a.Code, b.Code)
	})
}
