package fill

import (
	"errors"
	"fmt"
	"strings"

	"github.com/codeonym-oss/envcharter/internal/contract"
	"github.com/codeonym-oss/envcharter/internal/project"
)

// Rotation is the result of Rotate. Undeclared lists keys that hold the old
// value without a same-as, which only a person can judge.
type Rotation struct {
	Changes    []Change
	Undeclared []Change
	Service    bool // a copy outside the env files must change too
}

// CanRotate reports whether a tool may replace the value of have.
func CanRotate(d *contract.Directive, have *contract.Entry) bool {
	return (d.Rotation == "self" || d.Rotation == "service") && len(d.Errors) == 0 &&
		have != nil && have.Value != "" && !have.HasToken()
}

type place struct{ path, key string }

// Rotate gives key in env a new secret, and every same-as copy of it with it.
// It changes nothing when one copy does not hold the current value.
func (w *Workspace) Rotate(env, key string) (*Rotation, error) {
	_, doc := w.Project.SpecFor(env)
	if doc == nil {
		return nil, errors.New("no spec describes this file")
	}
	want := doc.Get(key)
	if want == nil {
		return nil, fmt.Errorf("%s is not declared in the spec", key)
	}
	d := want.Directive
	switch {
	case len(d.Errors) > 0:
		return nil, errors.New(d.Errors[0])
	case d.SameAs != "":
		return nil, fmt.Errorf("%s is a copy: rotate %s", key, d.SameAs)
	case d.Rotation == "false":
		return nil, fmt.Errorf("%s is rotatable=false: rotating it is destructive", key)
	case d.Rotation == "":
		return nil, fmt.Errorf("%s has no rotatable= directive, so nothing says how to rotate it", key)
	}
	origin, err := w.openEnv(env, doc)
	if err != nil {
		return nil, err
	}
	have := origin.Env.Get(key)
	if !CanRotate(d, have) {
		return nil, fmt.Errorf("%s has no value yet: use generate", key)
	}
	old := have.Value
	next, err := Secret(d)
	for i := 0; err == nil && next == old; i++ { // only a very short secret repeats
		if i == 100 {
			return nil, fmt.Errorf("%s allows no other value", key)
		}
		next, err = Secret(d)
	}
	if err != nil {
		return nil, err
	}
	r := &Rotation{Service: d.Rotation == "service", Changes: []Change{{env, key, "rotated"}}}
	type edit struct {
		file  *File
		key   string
		value string
	}
	edits := []edit{{origin, key, next}}
	for _, spec := range w.Project.Specs {
		sd, err := w.Project.Parse(spec)
		if err != nil {
			return nil, err
		}
		files, err := w.Project.Files(spec)
		if err != nil {
			return nil, err
		}
		for _, path := range files {
			real, err := w.Project.Parse(path)
			if err != nil {
				continue // an env file that is not there holds no copy
			}
			for _, e := range real.Entries {
				if real.Get(e.Key) != e || (path == env && e.Key == key) || e.Value == "" || e.HasToken() {
					continue
				}
				s, copied, err := w.follow(place{path, e.Key}, place{env, key}, swap{old, next}, maxChain)
				if err != nil {
					return nil, err
				}
				if !copied {
					if len(old) >= 8 && strings.Contains(e.Value, old) {
						r.Undeclared = append(r.Undeclared, Change{File: path, Key: e.Key})
					}
					continue
				}
				f, err := w.openEnv(path, sd)
				if err != nil {
					return nil, err
				}
				edits = append(edits, edit{f, e.Key, s.next})
				r.Changes = append(r.Changes, Change{path, e.Key, "updated"})
			}
		}
	}
	for _, e := range edits {
		if err := e.file.Set(e.key, e.value); err != nil {
			return nil, fmt.Errorf("%s in %s: %w", e.key, e.file.Path, err)
		}
	}
	return r, nil
}

// openEnv loads an env file that exists, which can be a variant.
func (w *Workspace) openEnv(path string, spec *contract.Document) (*File, error) {
	if f := w.files[path]; f != nil {
		return f, nil
	}
	text, err := w.read(path)
	if err != nil {
		return nil, err
	}
	f := &File{Path: path, Spec: spec, eol: "\n", Env: contract.Parse(text)}
	if strings.Contains(text, "\r\n") {
		f.eol = "\r\n"
	}
	w.files[path] = f
	w.order = append(w.order, f)
	return f, nil
}

// swap is what a key holds before and after a rotation.
type swap struct{ old, next string }

const maxChain = 10 // chains are short, and Lint reports loops

// follow says how the rotation of origin changes the key at, which copies it
// directly or through other copies. Each copy follows its own source: the
// source of a whole URL is a URL, not the password in it.
func (w *Workspace) follow(at, origin place, rotated swap, depth int) (s swap, copied bool, err error) {
	if at == origin {
		return rotated, true, nil
	}
	source, want, ok := w.source(at)
	if !ok || depth == 0 {
		return swap{}, false, nil
	}
	from, copied, err := w.follow(source, origin, rotated, depth-1)
	if !copied || err != nil {
		return swap{}, false, err
	}
	// A copy that has no value here still says in its spec what it would hold.
	value := from.old
	if want.Embedded() {
		value = Render(want.Value, from.old)
	}
	if real, err := w.Project.Parse(at.path); err == nil {
		if e := real.Get(at.key); e != nil && e.Value != "" && !e.HasToken() {
			value = e.Value
		}
	}
	next, ok := replaceSecret(want, value, from.old, from.next)
	if !ok {
		return swap{}, false, fmt.Errorf("%s in %s does not hold the current value of %s, so nothing was rotated: run check first", at.key, at.path, source.key)
	}
	return swap{value, next}, true, nil
}

// source returns the key that a same-as names, and the spec's entry of the copy.
func (w *Workspace) source(of place) (place, *contract.Entry, bool) {
	spec, doc := w.Project.SpecFor(of.path)
	if doc == nil || doc.Get(of.key) == nil || doc.Get(of.key).Directive.SameAs == "" {
		return place{}, nil, false
	}
	want := doc.Get(of.key)
	path, key := project.ResolveRef(of.path, want.Directive.SameAs)
	// A variant that does not hold the key reads it from its base file.
	if real, err := w.Project.Parse(path); path == of.path && err == nil && real.Get(key) == nil {
		path = project.Target(spec, doc)
	}
	return place{path, key}, want, true
}

// replaceSecret swaps old for next in a copy. The user, host or database of a
// URL can equal the password, so unless old occurs exactly once, and nowhere in
// the spec's own text, the value has to match the spec around the placeholder.
func replaceSecret(want *contract.Entry, value, old, next string) (string, bool) {
	if !want.Embedded() {
		return next, value == old
	}
	if strings.Count(value, old) == 1 && !strings.Contains(want.Value, old) {
		return strings.Replace(value, old, next, 1), true
	}
	if value != Render(want.Value, old) {
		return "", false
	}
	return Render(want.Value, next), true
}
