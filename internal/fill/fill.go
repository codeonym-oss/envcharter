package fill

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/codeonym-oss/envcharter/internal/contract"
	"github.com/codeonym-oss/envcharter/internal/project"
)

// Change is one thing Generate did to an env file. It never holds the value.
type Change struct{ File, Key, What string }

// File is an env file being edited in memory.
type File struct {
	Path  string
	Spec  *contract.Document
	Env   *contract.Document
	New   bool
	eol   string
	dirty bool
}

// Workspace holds edited files, so same-as sees values that are not saved yet.
type Workspace struct {
	Project *project.Project
	read    func(string) (string, error)
	files   map[string]*File
	order   []*File
}

// NewWorkspace edits the files of p. Nothing is written before Save.
func NewWorkspace(p *project.Project) *Workspace {
	w := &Workspace{read: p.Read, files: map[string]*File{}}
	w.Project = &project.Project{Specs: p.Specs, Read: func(path string) (string, error) {
		if f := w.files[path]; f != nil {
			return f.text("\n"), nil
		}
		return p.Read(path)
	}}
	return w
}

func (f *File) text(eol string) string { return strings.Join(f.Env.Lines, eol) }

// Edited reports whether the file has changes that are not saved.
func (f *File) Edited() bool { return f.dirty }

func (f *File) reparse() { f.dirty = true; f.Env = contract.Parse(f.text("\n")) }

// Open loads the env file of a spec. Without one it starts from the spec's
// text when create is set, and returns nil otherwise.
func (w *Workspace) Open(spec string, create bool) (*File, error) {
	doc, err := w.Project.Parse(spec)
	if err != nil {
		return nil, err
	}
	path := project.Target(spec, doc)
	if path == spec || project.IsSpecName(path) || project.IsTemplate(path) {
		return nil, fmt.Errorf("%s: target= names a spec, and env files must not overwrite one", spec)
	}
	if f := w.files[path]; f != nil {
		return nil, fmt.Errorf("%s: another spec already describes %s", spec, path)
	}
	f := &File{Path: path, Spec: doc, eol: "\n"}
	text, err := w.read(path)
	switch {
	case err == nil:
		if strings.Contains(text, "\r\n") {
			f.eol = "\r\n"
		}
		f.Env = contract.Parse(text)
	case !os.IsNotExist(err):
		return nil, err
	case !create:
		return nil, nil
	default:
		f.New, f.dirty = true, true
		lines := append([]string{}, doc.Lines...)
		if h := doc.Header; h != nil { // it relates the spec to other files
			lines = append(lines[:h.Line-1], lines[h.Line:]...)
		}
		f.Env = contract.Parse(strings.TrimLeft(strings.Join(lines, "\n"), "\n"))
	}
	w.files[path] = f
	w.order = append(w.order, f)
	return f, nil
}

// Set replaces the value of a key that is already in the file.
func (f *File) Set(key, value string) error {
	e := f.Env.Get(key)
	enc, err := contract.Encode(value)
	if err != nil {
		return err
	}
	line := f.Env.Lines[e.Line-1]
	f.Env.Lines[e.Line-1] = line[:e.ValueCol] + enc
	f.reparse()
	return nil
}

// appendMissing adds a declared key, with the comments above it in the spec.
func (f *File) appendMissing(e *contract.Entry) {
	from := e.Line - 1
	for from > 0 {
		above := strings.TrimSpace(f.Spec.Lines[from-1])
		if !strings.HasPrefix(above, "#") || (f.Spec.Header != nil && from == f.Spec.Header.Line) {
			break
		}
		from--
	}
	if e.Directive.Line > 0 && e.Directive.Line-1 < from {
		from = e.Directive.Line - 1
	}
	lines := f.Env.Lines
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) > 0 {
		lines = append(lines, "")
	}
	f.Env.Lines = append(append(lines, f.Spec.Lines[from:e.Line]...), "")
	f.reparse()
}

// Generate opens every spec's env file and fills what can be filled without a
// person. Existing values are never touched. Save writes the result.
func (w *Workspace) Generate(specs []string) ([]Change, error) {
	var changes []Change
	var files []*File
	note := func(f *File, key, what string) { changes = append(changes, Change{f.Path, key, what}) }
	for _, spec := range specs {
		f, err := w.Open(spec, true)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
		if f.New {
			note(f, "", "created")
		}
		for _, e := range f.Spec.Entries {
			if f.Env.Get(e.Key) == nil && !e.Directive.Optional {
				f.appendMissing(e)
				note(f, e.Key, "added")
			}
		}
		for _, e := range f.Spec.Entries {
			have := f.Env.Get(e.Key)
			if have == nil || !have.HasToken() || have.Embedded() || len(e.Directive.Errors) > 0 || !e.Directive.Generatable() {
				continue
			}
			v, err := Secret(e.Directive)
			if err == nil {
				err = f.Set(e.Key, v)
			}
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", spec, e.Key, err)
			}
			note(f, e.Key, "generated")
		}
	}
	copied, err := w.Copy()
	return append(changes, copied...), err
}

// Copy fills same-as placeholders whose source has a value, until nothing
// moves: a source can itself be a copy.
func (w *Workspace) Copy() ([]Change, error) {
	var changes []Change
	for moved := true; moved; {
		moved = false
		for _, f := range w.order {
			for _, e := range f.Spec.Entries {
				have := f.Env.Get(e.Key)
				if e.Directive.SameAs == "" || len(e.Directive.Errors) > 0 || have == nil || !have.HasToken() {
					continue
				}
				v, ok := w.Project.Lookup(f.Path, e.Directive.SameAs)
				if !ok || v == "" || contract.TokenRE.MatchString(v) {
					continue
				}
				if err := f.Set(e.Key, Render(have.Value, v)); err != nil {
					return nil, fmt.Errorf("%s: %s: %w", f.Path, e.Key, err)
				}
				changes = append(changes, Change{f.Path, e.Key, "copied from " + e.Directive.SameAs})
				moved = true
			}
		}
	}
	return changes, nil
}

// Render puts an answer where the placeholder is and keeps what is around it.
func Render(template, answer string) string {
	return contract.TokenRE.ReplaceAllLiteralString(template, answer)
}

// Save writes every changed file. A new file is readable by its owner only.
func (w *Workspace) Save() error {
	return w.save(func(*File) bool { return true })
}

// SaveNew writes only the files that did not exist.
func (w *Workspace) SaveNew() error { return w.save(func(f *File) bool { return f.New }) }

func (w *Workspace) save(want func(*File) bool) error {
	var errs []error
	for _, f := range w.order {
		if f.dirty && want(f) {
			if err := write(f.Path, f.text(f.eol)); err != nil {
				errs = append(errs, err)
				continue
			}
			f.dirty = false
		}
	}
	return errors.Join(errs...)
}

// write replaces a file in one step, so a crash cannot leave half of it.
func write(path, text string) error {
	mode := os.FileMode(0o600)
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
		if info, err := os.Stat(path); err == nil {
			mode = info.Mode().Perm()
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".envcharter-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(text)
	err = errors.Join(err, tmp.Chmod(mode), tmp.Close())
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Files returns the open files, in the order they were opened.
func (w *Workspace) Files() []*File { return w.order }
