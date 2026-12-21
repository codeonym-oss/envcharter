package lsp

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/codeonym-oss/envcharter/internal/contract"
	"github.com/codeonym-oss/envcharter/internal/fill"
	"github.com/codeonym-oss/envcharter/internal/project"
)

const (
	cmdGenerate = "envcharter.generate" // spec path
	cmdRotate   = "envcharter.rotate"   // env file path, key
)

type command struct {
	Title     string   `json:"title"`
	Command   string   `json:"command"`
	Arguments []string `json:"arguments"`
}

type lens struct {
	Range   span    `json:"range"`
	Command command `json:"command"`
}

// codeLens puts the actions above the lines they change: generate at the top of
// a spec or env file, rotate above each key that allows it.
func (s *server) codeLens(path string, doc *contract.Document, _ docParams) any {
	lenses := []lens{}
	spec, sd := path, doc
	if !s.proj.IsSpec(path) {
		if spec, sd = s.proj.SpecFor(path); sd == nil {
			return lenses
		}
	}
	env := s.envOf(path, doc)
	real, err := s.proj.Parse(env)
	if env == project.Target(spec, sd) {
		w := fill.NewWorkspace(s.proj)
		if changes, gerr := w.Generate([]string{spec}); gerr == nil && len(changes) > 0 {
			title := "⟳ Complete " + filepath.Base(env)
			if err != nil {
				title = "⟳ Generate " + filepath.Base(env)
			}
			lenses = append(lenses, lens{lineSpan(doc.Lines, 1, 0, 0), command{title, cmdGenerate, []string{spec}}})
		}
	}
	if err != nil {
		return lenses
	}
	for _, e := range doc.Entries {
		want := sd.Get(e.Key)
		if want == nil || doc.Get(e.Key) != e || want.Directive.SameAs != "" || !fill.CanRotate(want.Directive, real.Get(e.Key)) {
			continue
		}
		title := "↻ Rotate"
		if want.Directive.Rotation == "service" {
			title = "↻ Rotate (a service stores it too)"
		}
		lenses = append(lenses, lens{lineSpan(doc.Lines, e.Line, e.KeyCol, e.KeyCol+len(e.Key)), command{title, cmdRotate, []string{env, e.Key}}})
	}
	return lenses
}

func (s *server) refreshLenses() {
	if s.refresh {
		s.conn.send(map[string]any{"id": "lenses", "method": "workspace/codeLens/refresh"})
	}
}

// execute starts a command. It runs beside the message loop, which has to
// deliver the client's answers to it.
func (s *server) execute(raw json.RawMessage) (any, error) {
	var p struct {
		Command   string   `json:"command"`
		Arguments []string `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, &rpcError{-32602, "invalid params"}
	}
	var run func() (string, error)
	switch {
	case p.Command == cmdGenerate && len(p.Arguments) == 1:
		run = func() (string, error) { return s.generate(p.Arguments[0]) }
	case p.Command == cmdRotate && len(p.Arguments) == 2:
		run = func() (string, error) { return s.rotate(p.Arguments[0], p.Arguments[1]) }
	default:
		return nil, &rpcError{-32602, "unknown command or arguments"}
	}
	go func() {
		text, err := run()
		kind := 3 // info
		if err != nil {
			text, kind = err.Error(), 1
		}
		if text != "" {
			s.conn.notify("window/showMessage", map[string]any{"type": kind, "message": "envcharter: " + text})
		}
	}()
	return nil, nil
}

func (s *server) generate(spec string) (string, error) {
	s.mu.Lock()
	w := fill.NewWorkspace(s.proj)
	changes, err := w.Generate([]string{spec})
	if err == nil {
		// Written here, not by the editor: a new file must be private.
		err = w.SaveNew()
	}
	open := len(fill.Questions(w.Files()))
	edits := s.edits(w)
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	if err := s.apply("Generate env values", edits); err != nil {
		return "", err
	}
	s.discover()
	text := fmt.Sprintf("%d change(s)", len(changes))
	if open > 0 {
		text += fmt.Sprintf(", and %d value(s) only you can fill", open)
	}
	return text, nil
}

const confirmRotate = "Rotate the files"

func (s *server) rotate(env, key string) (string, error) {
	s.mu.Lock()
	_, doc := s.proj.SpecFor(env)
	service := doc != nil && doc.Get(key) != nil && doc.Get(key).Directive.Rotation == "service"
	s.mu.Unlock()
	if service {
		var answer struct {
			Title string `json:"title"`
		}
		raw := s.ask("window/showMessageRequest", map[string]any{"type": 2,
			"message": key + " is also stored in a service, such as a database. envcharter only changes the env files: until you set the new value in the service too, logins with it fail.",
			"actions": []any{map[string]string{"title": confirmRotate}, map[string]string{"title": "Cancel"}}})
		if json.Unmarshal(raw, &answer) != nil || answer.Title != confirmRotate {
			return "", nil
		}
	}
	// Computed after the answer, so edits made meanwhile are not lost.
	s.mu.Lock()
	w := fill.NewWorkspace(s.proj)
	r, err := w.Rotate(env, key)
	edits := s.edits(w)
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	if err := s.apply("Rotate "+key, edits); err != nil {
		return "", err
	}
	text := fmt.Sprintf("%s rotated in %d place(s), save all files", key, len(r.Changes))
	if r.Service {
		text += ", then set the new value in the service"
	}
	for _, c := range r.Undeclared {
		text += fmt.Sprintf(". %s in %s holds the old value but has no same-as, so it was left alone", c.Key, filepath.Base(c.File))
	}
	return text, nil
}

// edits turns the changed files into edits the editor applies, so undo works.
// Only the lines that differ are replaced, which keeps the cursor in place.
func (s *server) edits(w *fill.Workspace) map[string][]textEdit {
	out := map[string][]textEdit{}
	for _, f := range w.Files() {
		if !f.Edited() {
			continue
		}
		text, err := s.read(f.Path)
		if err != nil {
			continue
		}
		before, after := contract.Parse(text).Lines, f.Env.Lines
		uri := toURI(f.Path)
		if d := s.docs[f.Path]; d != nil {
			uri = d.uri
		}
		if len(before) == len(after) {
			for i := range before {
				if before[i] != after[i] {
					out[uri] = append(out[uri], textEdit{lineSpan(before, i+1, 0, len(before[i])), after[i]})
				}
			}
			continue
		}
		end := lineSpan(before, len(before), 0, len(before[len(before)-1])).End
		out[uri] = []textEdit{{span{position{}, end}, strings.Join(after, "\n")}}
	}
	return out
}

func (s *server) apply(label string, edits map[string][]textEdit) error {
	if len(edits) == 0 {
		return nil
	}
	var answer struct {
		Applied       bool   `json:"applied"`
		FailureReason string `json:"failureReason"`
	}
	raw := s.ask("workspace/applyEdit", map[string]any{"label": label, "edit": map[string]any{"changes": edits}})
	if json.Unmarshal(raw, &answer) != nil || !answer.Applied {
		return errors.New("the editor did not apply the change. " + answer.FailureReason)
	}
	return nil
}

// ask sends a request to the client and waits for its result.
func (s *server) ask(method string, params any) json.RawMessage {
	reply := make(chan json.RawMessage, 1)
	s.asking.Lock()
	s.asked++
	id := fmt.Sprintf("ask-%d", s.asked)
	s.replies[id] = reply
	s.asking.Unlock()
	if s.conn.send(map[string]any{"id": id, "method": method, "params": params}) != nil {
		return nil
	}
	return <-reply
}

func (s *server) answered(m *message) {
	var id string
	json.Unmarshal(m.ID, &id)
	s.asking.Lock()
	defer s.asking.Unlock()
	if reply := s.replies[id]; reply != nil {
		reply <- m.Result
		delete(s.replies, id)
	}
}
