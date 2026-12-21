// Package cli is the envcharter command line.
package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/term"

	"github.com/codeonym-oss/envcharter/internal/contract"
	"github.com/codeonym-oss/envcharter/internal/fill"
	"github.com/codeonym-oss/envcharter/internal/lsp"
	"github.com/codeonym-oss/envcharter/internal/project"
)

const usage = `envcharter: contracts for env files

A spec (*.spec.env) describes the env file next to it: ui.spec.env describes
ui.env, and .spec.env describes .env with its variants, such as .env.local.
A template such as .env.example is a spec too, once it has # @env lines.

Usage: envcharter <command> [flags] [paths]

  check      check the specs, and the env files against them
  lint       check the specs alone (for CI, where there are no env files)
  generate   create or complete env files: generate secrets, copy same-as values
  rotate     replace a secret everywhere: envcharter rotate db.env:DB_PASSWORD
  fill       ask for the values nothing can generate
  scan       list specs, their env files, and env files without a spec
  secret     print a random secret, for a key of a spec or for given rules
  init       draft a spec from an existing env file or .env.example
  lsp        run the language server on stdin and stdout, for editors
  version    print the version

Paths are directories, specs or env files. The default is the current directory.
Run envcharter <command> -h for the flags. Exit codes: 0 no errors, 1 errors
were found, 2 the command could not run.
`

type app struct {
	in       *os.File
	lines    *bufio.Reader
	out, err io.Writer
	cwd      string
}

// errFound means the command ran and found errors.
var errFound = errors.New("errors found")

// Main runs one command and returns the exit code.
func Main(args []string, version string, in *os.File, out, errw io.Writer) int {
	cwd, err := os.Getwd()
	a := &app{in: in, lines: bufio.NewReader(in), out: out, err: errw, cwd: cwd}
	if err == nil {
		err = a.run(args, version)
	}
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, errFound):
		return 1
	}
	fmt.Fprintln(errw, "envcharter:", err)
	return 2
}

func (a *app) run(args []string, version string) error {
	if len(args) == 0 {
		fmt.Fprint(a.err, usage)
		return errors.New("no command given")
	}
	commands := map[string]func([]string) error{
		"check": a.check, "lint": a.lint, "generate": a.generate, "fill": a.fill,
		"scan": a.scan, "rotate": a.rotate, "secret": a.secret, "init": a.init,
	}
	name, rest := args[0], args[1:]
	if run := commands[name]; run != nil {
		return run(rest)
	}
	switch name {
	case "lsp":
		return lsp.Serve(a.in, a.out, version)
	case "version", "--version", "-v":
		fmt.Fprintln(a.out, "envcharter", version)
		return nil
	case "help", "--help", "-h":
		fmt.Fprint(a.out, usage)
		return nil
	}
	return fmt.Errorf("unknown command %q: run envcharter help", name)
}

func (a *app) flags(name, args string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(a.err)
	fs.Usage = func() {
		fmt.Fprintf(a.err, "Usage: envcharter %s [flags] %s\n", name, args)
		fs.PrintDefaults()
	}
	return fs
}

// parse accepts flags before and after the paths.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var paths []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return paths, nil
		}
		paths = append(paths, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

func (a *app) abs(path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(a.cwd, path)
}

func (a *app) rel(path string) string {
	if r, err := filepath.Rel(a.cwd, path); err == nil && !strings.HasPrefix(r, "..") {
		return filepath.ToSlash(r)
	}
	return path
}

// load finds every spec, and the ones the paths select. An env file selects its
// spec, and only is then the env files that were named.
func (a *app) load(paths []string) (p *project.Project, selected, only []string, err error) {
	if len(paths) == 0 {
		paths = []string{"."}
	}
	roots := []string{a.cwd}
	for i, path := range paths {
		paths[i] = a.abs(path)
		if info, err := os.Stat(paths[i]); err == nil && info.IsDir() {
			roots = append(roots, paths[i])
		} else {
			roots = append(roots, filepath.Dir(paths[i]))
		}
	}
	// A root inside another one is already covered.
	slices.Sort(roots)
	roots = slices.Compact(roots)
	roots = slices.DeleteFunc(slices.Clone(roots), func(r string) bool {
		return slices.ContainsFunc(roots, func(o string) bool { return o != r && within(o, r) })
	})
	all, unreadable := project.Discover(roots...)
	for _, dir := range unreadable {
		fmt.Fprintf(a.err, "envcharter: cannot read %s, skipped\n", a.rel(dir))
	}
	p = &project.Project{Specs: all, Read: project.ReadFile}
	for _, path := range paths {
		info, err := os.Stat(path)
		switch {
		case err == nil && info.IsDir():
			for _, s := range all {
				if within(path, s) {
					selected = append(selected, s)
				}
			}
		case project.IsSpecName(path), p.IsSpec(path):
			if err != nil {
				return nil, nil, nil, err
			}
			selected = append(selected, path)
		default:
			s, doc := p.SpecFor(path)
			if doc == nil {
				return nil, nil, nil, fmt.Errorf("no spec describes %s", a.rel(path))
			}
			selected = append(selected, s)
			only = append(only, path)
		}
	}
	if len(selected) == 0 {
		return nil, nil, nil, errors.New("no spec found: run envcharter init to draft one")
	}
	slices.Sort(selected)
	return p, slices.Compact(selected), only, nil
}

func within(dir, path string) bool {
	r, err := filepath.Rel(dir, path)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

func (a *app) lint(args []string) error { return a.inspect("lint", args) }

func (a *app) check(args []string) error { return a.inspect("check", args) }

func (a *app) inspect(name string, args []string) error {
	fs := a.flags(name, "[paths]")
	format := fs.String("format", "text", "output format: text, json or github (workflow annotations)")
	strict := fs.Bool("strict", false, "exit 1 on warnings too")
	skip := new(bool)
	if name == "check" {
		skip = fs.Bool("skip-absent", false, "do not report env files that do not exist")
	}
	paths, err := parse(fs, args)
	if err != nil {
		return err
	}
	if !slices.Contains([]string{"text", "json", "github"}, *format) {
		return fmt.Errorf("unknown format %q", *format)
	}
	p, specs, only, err := a.load(paths)
	if err != nil {
		return err
	}
	var all []contract.Finding
	checked := 0
	for _, spec := range specs {
		list, err := p.Lint(spec)
		if err != nil {
			return err
		}
		all = append(all, list...)
		if name != "check" {
			continue
		}
		files, err := p.Files(spec)
		if err != nil {
			return err
		}
		for _, env := range files {
			if len(paths) > 0 && len(only) == len(paths) && !slices.Contains(only, env) {
				continue
			}
			list, exists, err := p.Check(spec, env)
			if err != nil {
				return err
			}
			if exists {
				checked++
			}
			if exists || !*skip {
				all = append(all, list...)
			}
		}
	}
	errs := 0
	for i := range all {
		all[i].File = a.rel(all[i].File)
		if all[i].IsError() {
			errs++
		}
	}
	a.print(*format, all)
	if *format == "text" {
		what := fmt.Sprintf("%d spec(s)", len(specs))
		if name == "check" {
			what += fmt.Sprintf(" and %d env file(s)", checked)
		}
		fmt.Fprintf(a.out, "%s checked: %d error(s), %d warning(s)\n", what, errs, len(all)-errs)
	}
	if errs > 0 || (*strict && len(all) > 0) {
		return errFound
	}
	return nil
}

func (a *app) print(format string, list []contract.Finding) {
	switch format {
	case "json":
		type row struct {
			Code     string `json:"code"`
			Severity string `json:"severity"`
			File     string `json:"file"`
			Line     int    `json:"line,omitempty"`
			Key      string `json:"key,omitempty"`
			Detail   string `json:"detail"`
		}
		rows := []row{}
		for _, f := range list {
			rows = append(rows, row{f.Code, f.Severity(), f.File, f.Line, f.Key, f.Detail})
		}
		enc := json.NewEncoder(a.out)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		enc.Encode(rows)
	case "github":
		data := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
		prop := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")
		for _, f := range list {
			fmt.Fprintf(a.out, "::%s file=%s,line=%d,title=%s::%s\n", f.Severity(), prop.Replace(f.File), max(f.Line, 1), f.Code, data.Replace(message(f)))
		}
	default:
		for _, f := range list {
			at := f.File
			if f.Line > 0 {
				at += fmt.Sprintf(":%d", f.Line)
			}
			fmt.Fprintf(a.out, "%s: %s %s\n", at, f.Code, message(f))
		}
	}
}

func message(f contract.Finding) string {
	if f.Key == "" {
		return f.Detail
	}
	return f.Key + ": " + f.Detail
}

func (a *app) generate(args []string) error {
	fs := a.flags("generate", "[paths]")
	dry := fs.Bool("dry-run", false, "show what would change and write nothing")
	paths, err := parse(fs, args)
	if err != nil {
		return err
	}
	p, specs, _, err := a.load(paths)
	if err != nil {
		return err
	}
	w := fill.NewWorkspace(p)
	changes, err := w.Generate(specs)
	if err != nil {
		return err
	}
	if !*dry {
		if err := w.Save(); err != nil {
			return err
		}
	}
	a.report(changes)
	switch {
	case len(changes) == 0:
		fmt.Fprintln(a.out, "nothing to generate")
	case *dry:
		fmt.Fprintln(a.out, "dry run: nothing was written")
	}
	files, err := open(w, specs)
	if err != nil {
		return err
	}
	if n := len(fill.Questions(files)); n > 0 {
		fmt.Fprintf(a.out, "%d value(s) need a person: run envcharter fill\n", n)
	}
	return nil
}

func (a *app) rotate(args []string) error {
	fs := a.flags("rotate", "FILE:KEY")
	dry := fs.Bool("dry-run", false, "show what would change and write nothing")
	filesOnly := fs.Bool("files-only", false, "rotate a rotatable=service key in the files; you change it in the service yourself")
	rest, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(rest) != 1 {
		return errors.New("give one FILE:KEY; envcharter scan --rotatable lists them")
	}
	file, key := contract.SplitRef(rest[0])
	if file == "" {
		return errors.New("expected FILE:KEY, such as db.env:DB_PASSWORD")
	}
	env := a.abs(file)
	p, _, _, err := a.load([]string{env})
	if err != nil {
		return err
	}
	w := fill.NewWorkspace(p)
	r, err := w.Rotate(env, key)
	if err != nil {
		return err
	}
	if r.Service && !*filesOnly && !*dry {
		return fmt.Errorf("%s is rotatable=service: something else stores a copy, and changing only the files would lock you out. Use --files-only if you will change it there too", key)
	}
	if !*dry {
		if err := w.Save(); err != nil {
			return err
		}
	}
	a.report(r.Changes)
	for _, c := range r.Undeclared {
		fmt.Fprintf(a.out, "%s %s: holds the old value but has no same-as, so it was left alone\n", a.rel(c.File), c.Key)
	}
	switch {
	case *dry:
		fmt.Fprintln(a.out, "dry run: nothing was written")
	case r.Service:
		fmt.Fprintln(a.out, "now set the new value in the service that stores it")
	default:
		fmt.Fprintln(a.out, "restart what reads these files")
	}
	return nil
}

func open(w *fill.Workspace, specs []string) ([]*fill.File, error) {
	if files := w.Files(); len(files) > 0 {
		return files, nil
	}
	for _, s := range specs {
		if _, err := w.Open(s, false); err != nil {
			return nil, err
		}
	}
	return w.Files(), nil
}

func (a *app) report(changes []fill.Change) {
	for _, c := range changes {
		at := a.rel(c.File)
		if c.Key != "" {
			at += " " + c.Key
		}
		fmt.Fprintf(a.out, "%s: %s\n", at, c.What)
	}
}

func (a *app) fill(args []string) error {
	paths, err := parse(a.flags("fill", "[paths]"), args)
	if err != nil {
		return err
	}
	p, specs, _, err := a.load(paths)
	if err != nil {
		return err
	}
	w := fill.NewWorkspace(p)
	files, err := open(w, specs)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("no env files yet: run envcharter generate first")
	}
	questions := fill.Questions(files)
	fmt.Fprintf(a.out, "%d value(s) to fill. Leave an answer empty to skip it.\n", len(questions))
	for i, q := range questions {
		fmt.Fprintf(a.out, "\n[%d/%d] %s", i+1, len(questions), q.Label)
		if q.Hint != "" && q.Hint != q.Label {
			fmt.Fprintf(a.out, " (%s)", q.Hint)
		}
		fmt.Fprintln(a.out)
		for _, s := range q.Slots {
			shape := ""
			if s.Have.Embedded() {
				shape = " = " + fill.Render(s.Want.Value, "…")
			}
			fmt.Fprintf(a.out, "  %s %s%s\n", a.rel(s.File.Path), s.Want.Key, shape)
		}
		for {
			answer, err := a.ask(q.Secret)
			if errors.Is(err, io.EOF) {
				fmt.Fprintln(a.out)
				return nil
			} else if err != nil {
				return err
			}
			if answer == "" {
				break
			}
			if bad := q.Problems(answer); len(bad) > 0 {
				fmt.Fprintln(a.out, "  ✗ "+strings.Join(bad, "\n  ✗ "))
				continue
			}
			// Saved after every answer, so stopping halfway loses nothing.
			if err := q.Answer(answer); err != nil {
				return err
			}
			copied, err := w.Copy()
			if err != nil {
				return err
			}
			if err := w.Save(); err != nil {
				return err
			}
			a.report(copied)
			break
		}
	}
	return nil
}

func (a *app) ask(secret bool) (string, error) {
	fmt.Fprint(a.out, "> ")
	if secret && term.IsTerminal(int(a.in.Fd())) {
		b, err := term.ReadPassword(int(a.in.Fd()))
		fmt.Fprintln(a.out)
		return strings.TrimSpace(string(b)), err
	}
	line, err := a.lines.ReadString('\n')
	if line != "" {
		err = nil
	}
	return strings.TrimSpace(line), err
}

func (a *app) scan(args []string) error {
	fs := a.flags("scan", "[directory]")
	rotatable := fs.Bool("rotatable", false, "list the keys with a rotatable= directive instead")
	paths, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	var envs, specs []string
	p := &project.Project{Read: project.ReadFile}
	for _, path := range paths {
		if info, err := os.Stat(a.abs(path)); err != nil {
			return err
		} else if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", path)
		}
		for _, dir := range project.Walk(a.abs(path), func(f string) {
			if p.IsSpec(f) {
				specs = append(specs, f)
			} else if !project.IsTemplate(f) {
				envs = append(envs, f)
			}
		}) {
			fmt.Fprintf(a.err, "envcharter: cannot read %s, skipped\n", a.rel(dir))
		}
	}
	slices.Sort(specs)
	slices.Sort(envs)
	p.Specs = slices.Compact(specs)
	for _, s := range p.Specs {
		doc, err := p.Parse(s)
		if err != nil {
			return err
		}
		env := project.Target(s, doc)
		if *rotatable {
			for _, e := range doc.Entries {
				if e.Directive.Rotation != "" {
					fmt.Fprintf(a.out, "%-8s %s %s\n", e.Directive.Rotation, a.rel(env), e.Key)
				}
			}
			continue
		}
		bare, state := 0, "env file missing"
		for _, e := range doc.Entries {
			if len(e.Directive.Tokens) == 0 {
				bare++
			}
		}
		if real, err := p.Parse(env); err == nil {
			open := 0
			for _, e := range real.Entries {
				if e.HasToken() {
					open++
				}
			}
			state = fmt.Sprintf("%d placeholder(s) left", open)
		} else if !os.IsNotExist(err) {
			state = "env file unreadable"
		}
		fmt.Fprintf(a.out, "%s -> %s: %d key(s), %d without a directive, %s\n", a.rel(s), a.rel(env), len(doc.Entries), bare, state)
	}
	if *rotatable {
		return nil
	}
	for _, env := range slices.Compact(envs) {
		spec, doc := p.SpecFor(env)
		if doc != nil && project.Target(spec, doc) != env {
			fmt.Fprintf(a.out, "%s: overrides %s\n", a.rel(env), a.rel(project.Target(spec, doc)))
		} else if doc == nil {
			fmt.Fprintf(a.out, "%s: no spec (envcharter init %s)\n", a.rel(env), a.rel(env))
		}
	}
	if len(specs)+len(envs) == 0 {
		fmt.Fprintln(a.out, "no env files found")
	}
	return nil
}

func (a *app) secret(args []string) error {
	fs := a.flags("secret", "[SPEC:KEY]")
	length := fs.Int("len", 40, "characters to generate, without SPEC:KEY")
	policy := fs.String("policy", "", "policy to satisfy, without SPEC:KEY: "+strings.Join(contract.PolicyNames(), ", "))
	rest, err := parse(fs, args)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("# @env len=%d", *length)
	if *policy != "" {
		line += " policy=" + *policy
	}
	key, text := "SECRET", line+"\nSECRET="
	if len(rest) > 1 {
		return errors.New("give one SPEC:KEY")
	}
	if len(rest) == 1 {
		if fs.NFlag() > 0 {
			return errors.New("SPEC:KEY already has its rules: leave out --len and --policy")
		}
		var file string
		if file, key = contract.SplitRef(rest[0]); file == "" {
			return errors.New("expected SPEC:KEY, such as ui.spec.env:SESSION_SECRET")
		}
		if text, err = project.ReadFile(a.abs(file)); err != nil {
			return err
		}
	}
	e := contract.Parse(text).Get(key)
	if e == nil {
		return fmt.Errorf("%s is not declared there", key)
	}
	if len(e.Directive.Errors) > 0 {
		return errors.New(e.Directive.Errors[0])
	}
	v, err := fill.Secret(e.Directive)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, v)
	return nil
}

func (a *app) init(args []string) error {
	fs := a.flags("init", "[files]   (default: .env.example, else .env)")
	toStdout := fs.Bool("stdout", false, "print the draft and write nothing")
	paths, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		paths = []string{".env.example"}
		if _, err := os.Stat(a.abs(".env.example")); err != nil {
			paths = []string{".env"}
		}
	}
	for _, path := range paths {
		if project.IsSpecName(path) {
			return fmt.Errorf("%s is already a spec", path)
		}
		text, err := project.ReadFile(a.abs(path))
		if err != nil {
			return err
		}
		draft := fill.Infer(text)
		if *toStdout {
			fmt.Fprint(a.out, draft)
			continue
		}
		base := path
		for _, suffix := range project.Templates {
			base = strings.TrimSuffix(base, suffix)
		}
		if !strings.HasSuffix(base, ".env") {
			return fmt.Errorf("%s: expected a name ending in .env or .env.example; use --stdout for other files", path)
		}
		spec := a.abs(strings.TrimSuffix(base, ".env") + ".spec.env")
		f, err := os.OpenFile(spec, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return err
		}
		_, err = f.WriteString(draft)
		if err = errors.Join(err, f.Close()); err != nil {
			return err
		}
		fmt.Fprintf(a.out, "%s: drafted from %s\n", a.rel(spec), path)
	}
	if !*toStdout {
		fmt.Fprintln(a.out, "Read each draft before committing it: values that looked like secrets are now placeholders, but only you can be sure.\nWhere a secret can be generated, replace user-supplied with rules such as len=40 policy=alnum.")
	}
	return nil
}
