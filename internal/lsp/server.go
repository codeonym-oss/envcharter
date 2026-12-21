// Package lsp is a language server for specs and env files. Editors get the
// same findings as the command line, on text that is not saved yet.
package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/codeonym-oss/envcharter/internal/contract"
	"github.com/codeonym-oss/envcharter/internal/project"
)

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type span struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type location struct {
	URI   string `json:"uri"`
	Range span   `json:"range"`
}

type textEdit struct {
	Range   span   `json:"range"`
	NewText string `json:"newText"`
}

type diagnostic struct {
	Range    span   `json:"range"`
	Severity int    `json:"severity"`
	Code     string `json:"code"`
	Source   string `json:"source"`
	Message  string `json:"message"`
}

type openDoc struct {
	uri     string
	version int
	text    string
}

type server struct {
	conn    *conn
	version string
	watch   bool
	refresh bool

	asking  sync.Mutex // guards asked and replies
	asked   int
	replies map[string]chan json.RawMessage

	mu    sync.Mutex // guards everything below
	docs  map[string]*openDoc
	roots []string
	proj  *project.Project
}

// Serve runs until the client says exit or closes the stream.
func Serve(in io.Reader, out io.Writer, version string) error {
	s := &server{conn: &conn{r: bufio.NewReader(in), w: out}, version: version, docs: map[string]*openDoc{}, replies: map[string]chan json.RawMessage{}}
	s.proj = &project.Project{Read: s.read}
	down := false
	for {
		m, err := s.conn.read()
		var syntax *json.SyntaxError
		switch {
		case errors.As(err, &syntax):
			s.conn.reply(json.RawMessage("null"), nil, &rpcError{-32700, "invalid JSON"})
			continue
		case errors.Is(err, io.EOF):
			return nil
		case err != nil:
			return err
		}
		if m.Method == "" {
			s.answered(m)
			continue
		}
		if m.Method == "exit" {
			if !down {
				return errors.New("exit without shutdown")
			}
			return nil
		}
		down = down || m.Method == "shutdown"
		result, err := s.handle(m)
		if m.ID != nil {
			err = s.conn.reply(m.ID, result, err)
			if err != nil {
				return err
			}
		}
	}
}

func (s *server) read(path string) (string, error) {
	if d := s.docs[path]; d != nil {
		return d.text, nil
	}
	return project.ReadFile(path)
}

type docParams struct {
	TextDocument struct {
		URI     string `json:"uri"`
		Version int    `json:"version"`
		Text    string `json:"text"`
	} `json:"textDocument"`
	Position       position `json:"position"`
	Range          span     `json:"range"`
	ContentChanges []struct {
		Text string `json:"text"`
	} `json:"contentChanges"`
}

func (s *server) handle(m *message) (any, error) {
	switch m.Method {
	case "initialize":
		return s.initialize(m.Params)
	case "initialized":
		if s.watch {
			s.conn.send(map[string]any{"id": "watch", "method": "client/registerCapability", "params": map[string]any{
				"registrations": []any{map[string]any{"id": "env-files", "method": "workspace/didChangeWatchedFiles",
					"registerOptions": map[string]any{"watchers": []any{map[string]any{"globPattern": "**/*.env"}, map[string]any{"globPattern": "**/*.env.*"}}}}}}})
		}
		go s.discover()
		return nil, nil
	case "shutdown", "$/cancelRequest", "$/setTrace":
		return nil, nil
	case "workspace/didChangeWatchedFiles":
		go s.discover()
		return nil, nil
	}
	if m.Method == "workspace/executeCommand" {
		return s.execute(m.Params)
	}
	var p docParams
	if err := json.Unmarshal(m.Params, &p); err != nil {
		return nil, &rpcError{-32602, "invalid params"}
	}
	path, ok := toPath(p.TextDocument.URI)
	s.mu.Lock()
	defer s.mu.Unlock()
	switch m.Method {
	case "textDocument/didOpen":
		if ok {
			s.docs[path] = &openDoc{p.TextDocument.URI, p.TextDocument.Version, p.TextDocument.Text}
			s.publish()
		}
		return nil, nil
	case "textDocument/didChange":
		if d := s.docs[path]; d != nil && len(p.ContentChanges) > 0 {
			d.version, d.text = p.TextDocument.Version, p.ContentChanges[len(p.ContentChanges)-1].Text
			s.publish()
		}
		return nil, nil
	case "textDocument/didClose":
		delete(s.docs, path)
		s.conn.notify("textDocument/publishDiagnostics", map[string]any{"uri": p.TextDocument.URI, "diagnostics": []diagnostic{}})
		s.publish()
		return nil, nil
	}
	features := map[string]func(string, *contract.Document, docParams) any{
		"textDocument/hover":               s.hover,
		"textDocument/completion":          s.completion,
		"textDocument/definition":          s.definition,
		"textDocument/codeLens":            s.codeLens,
		"textDocument/codeAction":          s.codeAction,
		"textDocument/semanticTokens/full": s.semanticTokens,
	}
	f := features[m.Method]
	if f == nil {
		return nil, &rpcError{-32601, "method not supported: " + m.Method}
	}
	doc, err := s.proj.Parse(path)
	if !ok || err != nil || p.Position.Line < 0 || p.Position.Line >= len(doc.Lines) {
		return nil, nil
	}
	return f(path, doc, p), nil
}

func (s *server) initialize(raw json.RawMessage) (any, error) {
	var p struct {
		RootURI          string `json:"rootUri"`
		WorkspaceFolders []struct {
			URI string `json:"uri"`
		} `json:"workspaceFolders"`
		Capabilities struct {
			Workspace struct {
				DidChangeWatchedFiles struct {
					DynamicRegistration bool `json:"dynamicRegistration"`
				} `json:"didChangeWatchedFiles"`
				CodeLens struct {
					RefreshSupport bool `json:"refreshSupport"`
				} `json:"codeLens"`
			} `json:"workspace"`
		} `json:"capabilities"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, &rpcError{-32602, "invalid params"}
	}
	uris := []string{}
	for _, f := range p.WorkspaceFolders {
		uris = append(uris, f.URI)
	}
	if len(uris) == 0 && p.RootURI != "" {
		uris = append(uris, p.RootURI)
	}
	for _, u := range uris {
		if path, ok := toPath(u); ok {
			s.roots = append(s.roots, path)
		}
	}
	s.watch = p.Capabilities.Workspace.DidChangeWatchedFiles.DynamicRegistration
	s.refresh = p.Capabilities.Workspace.CodeLens.RefreshSupport
	return map[string]any{
		"serverInfo": map[string]any{"name": "envcharter", "version": s.version},
		"capabilities": map[string]any{
			"textDocumentSync":       map[string]any{"openClose": true, "change": 1},
			"hoverProvider":          true,
			"definitionProvider":     true,
			"codeActionProvider":     map[string]any{"codeActionKinds": []string{"quickfix"}},
			"codeLensProvider":       map[string]any{},
			"executeCommandProvider": map[string]any{"commands": []string{cmdGenerate, cmdRotate}},
			"completionProvider":     map[string]any{"triggerCharacters": []string{"@", " ", "=", ":"}},
			"semanticTokensProvider": map[string]any{
				"legend": map[string]any{"tokenTypes": tokenTypes, "tokenModifiers": []string{}}, "full": true},
		},
	}, nil
}

// discover runs beside the message loop: a large workspace takes a while.
func (s *server) discover() {
	specs, _ := project.Discover(s.roots...)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.proj.Specs = specs
	s.publish()
	s.refreshLenses()
}

// publish refreshes every open file, since a change in one can break another.
func (s *server) publish() {
	for path, d := range s.docs {
		list := []diagnostic{}
		lines := contract.Parse(d.text).Lines
		for _, f := range s.findings(path) {
			sev := 1
			if !f.IsError() {
				sev = 2
			}
			msg := f.Detail
			if f.Key != "" {
				msg = f.Key + ": " + msg
			}
			list = append(list, diagnostic{lineSpan(lines, max(f.Line, 1), f.Start, f.End), sev, f.Code, "envcharter", msg})
		}
		s.conn.notify("textDocument/publishDiagnostics", map[string]any{"uri": d.uri, "version": d.version, "diagnostics": list})
	}
}

func (s *server) findings(path string) []contract.Finding {
	if s.proj.IsSpec(path) {
		list, _ := s.proj.Lint(path)
		return list
	}
	spec, _ := s.proj.SpecFor(path)
	if spec == "" {
		return nil
	}
	list, _, _ := s.proj.Check(spec, path)
	return list
}

// lineSpan converts byte offsets in a 1-based line to an LSP range.
func lineSpan(lines []string, line, start, end int) span {
	text := lines[min(line, len(lines))-1]
	return span{position{line - 1, toUTF16(text, start)}, position{line - 1, toUTF16(text, end)}}
}

func toUTF16(line string, offset int) int {
	n := 0
	for _, r := range line[:min(max(offset, 0), len(line))] {
		n += utf16.RuneLen(r)
	}
	return n
}

func toByte(line string, character int) int {
	n := 0
	for i, r := range line {
		if n >= character {
			return i
		}
		n += utf16.RuneLen(r)
	}
	return len(line)
}

var driveRE = regexp.MustCompile(`^/[A-Za-z]:`)

func toPath(uri string) (string, bool) {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return "", false
	}
	path := u.Path
	if runtime.GOOS == "windows" && driveRE.MatchString(path) {
		path = strings.ToUpper(path[1:2]) + path[2:]
	}
	return filepath.Clean(filepath.FromSlash(path)), true
}

func toURI(path string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}
