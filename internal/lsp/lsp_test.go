package lsp

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type client struct {
	t     *testing.T
	conn  *conn
	id    int
	diags chan struct {
		URI         string
		Diagnostics []diagnostic
	}
	replies chan json.RawMessage
	asks    chan message
}

func start(t *testing.T, root string) *client {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	c := &client{t: t, conn: &conn{w: inW}, replies: make(chan json.RawMessage, 9), asks: make(chan message, 9)}
	c.diags = make(chan struct {
		URI         string
		Diagnostics []diagnostic
	}, 99)
	go func() { Serve(inR, outW, "test"); outW.Close() }()
	go func() {
		r := &conn{r: bufio.NewReader(outR)}
		for {
			var raw struct {
				ID     json.RawMessage
				Method string
				Result json.RawMessage
				Params struct {
					URI         string
					Diagnostics []diagnostic
				}
			}
			head := 0
			for {
				line, err := r.r.ReadString('\n')
				if err != nil {
					return
				}
				if line = strings.TrimSpace(line); line == "" {
					break
				}
				json.Unmarshal([]byte(strings.TrimPrefix(line, "Content-Length: ")), &head)
			}
			body := make([]byte, head)
			io.ReadFull(r.r, body)
			json.Unmarshal(body, &raw)
			if raw.Method == "textDocument/publishDiagnostics" {
				c.diags <- raw.Params
			} else if raw.Method != "" {
				var m message
				json.Unmarshal(body, &m)
				c.asks <- m
			} else {
				c.replies <- raw.Result
			}
		}
	}()
	c.call("initialize", map[string]any{"rootUri": toURI(root)}, nil)
	c.conn.notify("initialized", map[string]any{})
	t.Cleanup(func() { inW.Close() })
	return c
}

func (c *client) call(method string, params, result any) {
	c.t.Helper()
	c.id++
	c.conn.send(map[string]any{"id": c.id, "method": method, "params": params})
	select {
	case raw := <-c.replies:
		if result != nil {
			if err := json.Unmarshal(raw, result); err != nil {
				c.t.Fatal(err)
			}
		}
	case <-time.After(5 * time.Second):
		c.t.Fatal("no reply to " + method)
	}
}

// wait reads diagnostics for uri until their codes are want.
func (c *client) wait(uri, want string) []diagnostic {
	c.t.Helper()
	got := "none"
	timeout := time.After(5 * time.Second)
	for {
		select {
		case d := <-c.diags:
			if d.URI != uri {
				continue
			}
			codes := []string{}
			for _, x := range d.Diagnostics {
				codes = append(codes, x.Code)
			}
			if got = strings.Join(codes, " "); got == want {
				return d.Diagnostics
			}
		case <-timeout:
			c.t.Fatalf("%s: last diagnostics %q, want %q", uri, got, want)
		}
	}
}

func at(uri string, line, char int) map[string]any {
	return map[string]any{"textDocument": map[string]any{"uri": uri}, "position": position{line, char}, "range": span{position{line, 0}, position{line, 99}}}
}

func TestEditorSession(t *testing.T) {
	root := filepath.Join(t.TempDir(), "a dir")
	write := func(name, text string) string {
		path := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(text), 0o600)
		return toURI(path)
	}
	specText := "# @env len=8 policy=alnum\nSECRET=<CHANGE_ME>\n# @env same-as=../db.env:PASS\nCOPY='é🙂<CHANGE_ME:x>'\n"
	spec, env := write("app/x.spec.env", specText), write("app/x.env", "")
	db := write("db.spec.env", "PASS=<CHANGE_ME>\n")
	write("db.env", "PASS=hunter22\n")
	c := start(t, root)
	open := func(uri, text string) {
		c.conn.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "version": 1, "text": text}})
	}
	change := func(uri, text string) {
		c.conn.notify("textDocument/didChange", map[string]any{"textDocument": map[string]any{"uri": uri, "version": 2}, "contentChanges": []any{map[string]any{"text": text}}})
	}

	envText := "SECRET=<CHANGE_ME>\nCOPY='é🙂<CHANGE_ME:x>'\n"
	open(env, envText)
	list := c.wait(env, "E-TOKEN E-TOKEN")
	if r := list[1].Range; r.Start != (position{1, 5}) || r.End.Character != len("COPY='")+3+len("<CHANGE_ME:x>'") {
		t.Errorf("columns must count UTF-16 units: %+v", r)
	}
	open(spec, specText)
	c.wait(spec, "") // the reference resolves once the workspace is scanned

	var actions []struct {
		Title string
		Edit  struct{ Changes map[string][]textEdit }
	}
	c.call("textDocument/codeAction", at(env, 1, 0), &actions)
	if len(actions) != 1 || !strings.Contains(actions[0].Edit.Changes[env][0].NewText, "hunter22") {
		t.Errorf("%+v", actions)
	}
	c.call("textDocument/codeAction", at(env, 0, 0), &actions)
	if len(actions) != 1 || len(actions[0].Edit.Changes[env][0].NewText) != 8 {
		t.Errorf("%+v", actions)
	}

	var loc location
	c.call("textDocument/definition", at(spec, 2, 20), &loc)
	if loc.URI != db || loc.Range.Start.Line != 0 {
		t.Errorf("%+v, want %s", loc, db)
	}
	c.call("textDocument/definition", at(env, 0, 2), &loc)
	if loc.URI != spec || loc.Range.Start.Line != 1 {
		t.Errorf("%+v, want %s", loc, spec)
	}

	var hover struct{ Contents struct{ Value string } }
	c.call("textDocument/hover", at(env, 0, 2), &hover)
	if !strings.Contains(hover.Contents.Value, "exact length") {
		t.Errorf("%+v", hover)
	}

	labels := func(line int, text string) string {
		change(spec, strings.Repeat("\n", line)+text)
		var items []item
		c.call("textDocument/completion", at(spec, line, len(text)), &items)
		out := " "
		for _, i := range items {
			out += i.Label + " "
		}
		return out
	}
	for text, want := range map[string]string{"# @": " @env ", "# @env ": " same-as ", "# @env fixed po": " policy ", "# @env type=": " base-url ",
		"# @env same-as=": " ../db.env:PASS ", "# @env-file layer-on=": " ../db.env ", "# @env-file ": " target "} {
		if got := labels(1, text); !strings.Contains(got, want) {
			t.Errorf("%q completes to %q, want %q", text, got, want)
		}
	}
	if got := labels(0, "KEY="); got != " " {
		t.Errorf("a value completes to %q", got)
	}

	change(spec, "# @env type=nope\nSECRET=1\n")
	c.wait(spec, "E-SPEC")
	var tokens struct{ Data []int }
	c.call("textDocument/semanticTokens/full", at(spec, 0, 0), &tokens)
	if len(tokens.Data) != 15 || tokens.Data[1] != 2 || tokens.Data[2] != 4 {
		t.Error(tokens.Data)
	}
	c.conn.notify("textDocument/didClose", at(spec, 0, 0))
	c.wait(spec, "")
	c.call("shutdown", nil, nil)
}

// next waits for a request or notification from the server.
func (c *client) next(method string) message {
	c.t.Helper()
	select {
	case m := <-c.asks:
		if m.Method != method {
			c.t.Fatalf("got %s %s, want %s", m.Method, m.Params, method)
		}
		return m
	case <-time.After(5 * time.Second):
		c.t.Fatal("the server did not send " + method)
	}
	return message{}
}

func TestLenses(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(root, name)
		os.WriteFile(path, []byte(text), 0o600)
		return toURI(path)
	}
	spec := write("db.spec.env", "# @env rotatable=service len=9\nPASS=<CHANGE_ME>\n# @env rotatable=self len=9\nSELF=<CHANGE_ME>\n")
	write("ui.spec.env", "# @env same-as=db.env:PASS\nPASS=<CHANGE_ME>\n")
	ui := write("ui.env", "PASS=old-value\n")
	c := start(t, root)
	c.conn.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": spec, "text": "# @env rotatable=service len=9\nPASS=<CHANGE_ME>\n# @env rotatable=self len=9\nSELF=<CHANGE_ME>\n"}})
	c.wait(spec, "")
	lenses := func(uri string) []lens {
		var out []lens
		c.call("textDocument/codeLens", at(uri, 0, 0), &out)
		return out
	}
	l := lenses(spec)
	if len(l) != 1 || l[0].Command.Title != "⟳ Generate db.env" {
		t.Fatalf("%+v", l)
	}
	c.call("workspace/executeCommand", l[0].Command, nil)
	c.next("window/showMessage")
	info, err := os.Stat(filepath.Join(root, "db.env"))
	if err != nil || (os.PathSeparator == '/' && info.Mode().Perm() != 0o600) {
		t.Fatal(info, err)
	}
	db := write("db.env", "PASS=old-value\nSELF=old-self1\n")
	if l = lenses(db); len(l) != 2 || l[0].Range.Start.Line != 0 || l[1].Command.Title != "↻ Rotate" {
		t.Fatalf("%+v", l)
	}

	// A service key asks first, and cancelling changes nothing.
	c.call("workspace/executeCommand", l[0].Command, nil)
	c.conn.send(map[string]any{"id": c.next("window/showMessageRequest").ID, "result": map[string]string{"title": "Cancel"}})
	c.call("workspace/executeCommand", l[0].Command, nil)
	c.conn.send(map[string]any{"id": c.next("window/showMessageRequest").ID, "result": map[string]string{"title": confirmRotate}})
	m := c.next("workspace/applyEdit")
	var p struct {
		Edit struct{ Changes map[string][]textEdit }
	}
	json.Unmarshal(m.Params, &p)
	a, b := p.Edit.Changes[db], p.Edit.Changes[ui]
	if len(a) != 1 || len(b) != 1 || a[0].NewText != b[0].NewText || a[0].NewText == "PASS=old-value" {
		t.Errorf("%+v", p)
	}
	c.conn.send(map[string]any{"id": m.ID, "result": map[string]any{"applied": true}})
	// The editor puts the server's name in front of the message.
	if text := string(c.next("window/showMessage").Params); !strings.Contains(text, "2 place(s)") || strings.Contains(text, "envcharter") || strings.Contains(text, a[0].NewText[5:]) {
		t.Error(text)
	}
}
