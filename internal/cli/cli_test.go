package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codeonym-oss/envcharter/internal/contract"
)

func setup(t *testing.T, files map[string]string) {
	t.Helper()
	t.Chdir(t.TempDir())
	for name, text := range files {
		os.MkdirAll(filepath.Dir(name), 0o755)
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func run(t *testing.T, want int, stdin string, args ...string) string {
	t.Helper()
	in, err := os.CreateTemp(t.TempDir(), "in")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	in.WriteString(stdin)
	in.Seek(0, 0)
	var out bytes.Buffer
	if got := Main(args, "test", in, &out, &out); got != want {
		t.Fatalf("envcharter %v: exit %d, want %d\n%s", args, got, want, out.String())
	}
	return out.String()
}

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var stack = map[string]string{
	"db.spec.env": "# The database.\n# @env rotatable=service policy=strong-password\nDB_PASSWORD=<CHANGE_ME>\n",
	"ui.spec.env": `# @env-file layer-on=db.env
# @env same-as=db.env:DB_PASSWORD
DATABASE_URL="postgresql://ui:<CHANGE_ME>@db/app"
# @env rotatable=self len=48 policy=alnum
SESSION_SECRET=<CHANGE_ME>
# @env user-supplied min-len=5
VENDOR_KEY=<CHANGE_ME:vendor-console>
AUTH_URL=https://<CHANGE_ME:auth-hostname>/login
AUTH_DOMAIN=<CHANGE_ME:auth-hostname>
`,
}

func TestGenerateFillCheck(t *testing.T) {
	setup(t, stack)
	run(t, 0, "", "lint")
	run(t, 1, "", "check")
	run(t, 0, "", "check", "--skip-absent")

	if out := run(t, 0, "", "generate", "--dry-run"); !strings.Contains(out, "nothing was written") {
		t.Error(out)
	}
	if _, err := os.Stat("ui.env"); err == nil {
		t.Fatal("a dry run wrote a file")
	}

	out := run(t, 0, "", "generate")
	ui, db := contract.Parse(read(t, "ui.env")), contract.Parse(read(t, "db.env"))
	password := db.Get("DB_PASSWORD").Value
	if ui.Header != nil || ui.Get("DATABASE_URL").Value != "postgresql://ui:"+password+"@db/app" || len(ui.Get("SESSION_SECRET").Value) != 48 {
		t.Error(read(t, "ui.env"))
	}
	if strings.Contains(out, password) {
		t.Error("generate printed a secret")
	}
	if info, _ := os.Stat("ui.env"); info.Mode().Perm() != 0o600 && os.PathSeparator == '/' {
		t.Error("a new env file must be private:", info.Mode())
	}

	// A bad answer is asked again; the hostname is asked once for two keys.
	out = run(t, 0, "abc\nvendor-key\nhttps://auth.example.com\nauth.example.com\n", "fill")
	if !strings.Contains(out, `leave out the leading "https://"`) || !strings.Contains(out, "at least 5") {
		t.Error(out)
	}
	if text := read(t, "ui.env"); !strings.Contains(text, "AUTH_URL=https://auth.example.com/login\nAUTH_DOMAIN=auth.example.com\n") {
		t.Error(text)
	}
	run(t, 0, "", "check", "--strict")

	before := read(t, "ui.env") + read(t, "db.env")
	run(t, 0, "", "generate")
	if read(t, "ui.env")+read(t, "db.env") != before {
		t.Error("a second generate changed files that were complete")
	}
}

func TestGenerateCompletesWithoutTouchingValues(t *testing.T) {
	setup(t, map[string]string{
		".spec.env": "KEPT=default\n# Why it exists.\n# @env len=12\nNEW=<CHANGE_ME>\n# @env required=false\nOPT=1\n",
		".env":      "# mine\r\nKEPT=custom\r\nEXTRA=1\r\n",
	})
	run(t, 0, "", "generate")
	text := read(t, ".env")
	if !strings.HasPrefix(text, "# mine\r\nKEPT=custom\r\nEXTRA=1\r\n\r\n# Why it exists.\r\n# @env len=12\r\nNEW=") || strings.Contains(text, "OPT") {
		t.Errorf("%q", text)
	}
	if strings.Contains(strings.ReplaceAll(text, "\r\n", ""), "\n") {
		t.Error("line endings were mixed")
	}
	run(t, 0, "", "check")
}

func TestFindingsNeverShowValues(t *testing.T) {
	const marker = "s3cr3tmarker"
	setup(t, map[string]string{
		"a.spec.env": "# @env len=3 type=int policy=hex one-of=x,y\nA=<CHANGE_ME>\n# @env same-as=:A\nB=<CHANGE_ME>\n# @env differs-from=:A\nC=<CHANGE_ME>\n# @env fixed\nD=1\nE=x\n# @env type=url\nF=<CHANGE_ME>\n# @env nullable\nG=\n",
		"a.env":      "A=" + marker + "\nB=" + marker + "2\nC=" + marker + "\nD=" + marker + "\nE=" + marker + "\nF=http://%zz" + marker + "\nG=\"" + marker + "$X\n" + marker + "KEY=1\"\n" + marker + " junk\n",
	})
	for _, format := range []string{"text", "json", "github"} {
		if out := run(t, 1, "", "check", "--format", format); strings.Contains(out, marker) {
			t.Errorf("%s output shows a value:\n%s", format, out)
		}
	}
}

func TestInitKeepsSecretsOut(t *testing.T) {
	const marker = "s3cr3tmarker"
	setup(t, map[string]string{".env": `# The app.
PORT=8080
DEBUG=true
HOST_URL=https://example.com/
STRIPE_KEY=` + marker + `
DB_PASSWORD="` + marker + `"
DATABASE_URL=postgres://app:` + marker + `@db/app
SIGNED=https://hooks.example.com/x?sig=` + marker + `
GENERIC=sk-` + marker + `
RANDOMISH=a8f3` + marker + `99ab12cd
# OLD_TOKEN=` + marker + `
PEM="-----BEGIN KEY-----
MII` + marker + `==
-----END KEY-----"
broken ` + marker + `
NAME='two words'
EMPTY=
MAIL_FROM=<your-address>
`})
	run(t, 0, "", "init")
	spec := read(t, ".spec.env")
	if strings.Contains(spec, marker) {
		t.Fatal(spec)
	}
	for _, want := range []string{"# The app.", "# @env type=int\nPORT=8080", "# @env type=url\nHOST_URL=https://example.com/", "app:<CHANGE_ME:password>@db/app", "NAME='two words'", "<CHANGE_ME:your-address>", "# OLD_TOKEN=\n"} {
		if !strings.Contains(spec, want) {
			t.Errorf("missing %q in\n%s", want, spec)
		}
	}
	run(t, 0, "", "lint")
	run(t, 2, "", "init") // never overwrites
}

func TestPathsAndUsage(t *testing.T) {
	setup(t, map[string]string{
		"specs/a.spec.env": "# @env-file target=../run/a.env\nA=1\n",
		"run/a.env":        "A=1\n",
		"run/b.env":        "B=1\n",
		"bad/c.spec.env":   "# @env nope\nC=1\n",
	})
	run(t, 0, "", "check", "run/a.env")
	run(t, 0, "", "check", "specs", "--strict")
	run(t, 1, "", "lint")
	run(t, 2, "", "check", "run/b.env")
	run(t, 2, "", "check", "run") // nothing selected must not pass
	run(t, 2, "", "check", "--format", "xml")
	run(t, 2, "", "nope")
	if out := run(t, 0, "", "scan"); !strings.Contains(out, "specs/a.spec.env -> run/a.env") || !strings.Contains(out, "run/b.env: no spec") {
		t.Error(out)
	}
}

func TestSecret(t *testing.T) {
	setup(t, stack)
	if out := run(t, 0, "", "secret", "ui.spec.env:SESSION_SECRET"); len(out) != 49 {
		t.Error(out)
	}
	if out := run(t, 0, "", "secret", "--len", "16", "--policy", "hex"); len(out) != 17 {
		t.Error(out)
	}
	run(t, 2, "", "secret", "ui.spec.env:VENDOR_KEY")
	run(t, 2, "", "secret", "--len", "4", "--policy", "strong-password")
}

func TestGenerateRefusesToOverwriteSpecs(t *testing.T) {
	setup(t, map[string]string{"a.spec.env": "# @env-file target=b.spec.env\nA=1\n", "c.spec.env": "A=1\n", "d.spec.env": "# @env-file target=c.env\nA=1\n"})
	run(t, 2, "", "generate", "a.spec.env")
	run(t, 2, "", "generate", "c.spec.env", "d.spec.env")
}

func TestRotate(t *testing.T) {
	files := map[string]string{
		"db.spec.env":  "# @env rotatable=service len=16 policy=alnum\nPASS=<CHANGE_ME>\n# @env rotatable=false len=4\nSALT=<CHANGE_ME>\n# @env rotatable=self len=16\nTOKEN=<CHANGE_ME>\n",
		"db.env":       "PASS=postgresql\nSALT=abcd\nTOKEN=token-value-1234\n",
		"ui.spec.env":  "# @env same-as=db.env:PASS\nPASS=<CHANGE_ME>\n# @env same-as=:PASS\nURL=postgresql://postgresql:<CHANGE_ME>@db/postgresql\nLOOSE=x\n# @env same-as=db.env:TOKEN\nTOKEN=<CHANGE_ME>\n",
		"ui.env":       "PASS=postgresql\nURL=postgresql://postgresql:postgresql@db/postgresql\nLOOSE=see-token-value-1234\nTOKEN=token-value-1234\n",
		"ui.env.local": "TOKEN=token-value-1234 \n",
	}
	setup(t, files)
	same := func() {
		t.Helper()
		for name, text := range files {
			if read(t, name) != text {
				t.Errorf("%s changed", name)
			}
		}
	}
	run(t, 2, "", "rotate", "db.env:PASS") // a service stores it
	run(t, 2, "", "rotate", "db.env:SALT")
	run(t, 2, "", "rotate", "ui.env:PASS") // a copy
	run(t, 0, "", "rotate", "db.env:PASS", "--dry-run")
	same()

	run(t, 0, "", "rotate", "db.env:PASS", "--files-only")
	pass := contract.Parse(read(t, "db.env")).Get("PASS").Value
	ui := contract.Parse(read(t, "ui.env"))
	if pass == "postgresql" || ui.Get("PASS").Value != pass || ui.Get("URL").Value != "postgresql://postgresql:"+pass+"@db/postgresql" {
		t.Error(read(t, "ui.env"))
	}

	out := run(t, 0, "", "rotate", "db.env:TOKEN")
	token := contract.Parse(read(t, "db.env")).Get("TOKEN").Value
	if token == "token-value-1234" || !strings.Contains(read(t, "ui.env.local"), token) || !strings.Contains(out, "ui.env LOOSE: holds the old value") {
		t.Error(out, read(t, "ui.env.local"))
	}
	if strings.Contains(out, token) || strings.Contains(out, "token-value-1234") {
		t.Error("rotate printed a secret")
	}
	run(t, 0, "", "check")

	// One stale copy stops everything.
	os.WriteFile("ui.env", []byte("PASS=stale\nURL=x\nLOOSE=x\nTOKEN="+token+"\n"), 0o600)
	before := read(t, "db.env")
	run(t, 2, "", "rotate", "db.env:PASS", "--files-only")
	if read(t, "db.env") != before {
		t.Error("a refused rotation changed the source")
	}
}

// A copy can hold a whole value that itself only contains the secret.
func TestRotateThroughCopies(t *testing.T) {
	files := map[string]string{
		"db.spec.env":     "# @env rotatable=self len=32 policy=alnum\nPASS=<CHANGE_ME>\n",
		"api.spec.env":    "# @env same-as=db.env:PASS\nURL=postgresql://ui:<CHANGE_ME>@db/app\n",
		"worker.spec.env": "# @env same-as=api.env:URL\nURL=<CHANGE_ME>\n",
		"job.spec.env":    "# @env same-as=worker.env:URL\nARGS=--db=<CHANGE_ME>\n",
	}
	const url = "URL=postgresql://ui:%s@db/app\n"
	expect := func(old string) string {
		t.Helper()
		pass := strings.TrimSuffix(strings.SplitN(read(t, "db.env"), "PASS=", 2)[1], "\n")
		if pass == old {
			t.Error("the secret was not rotated")
		}
		want := fmt.Sprintf(url, pass)
		for file, text := range map[string]string{"worker.env": want, "job.env": "ARGS=--db=" + strings.TrimPrefix(want, "URL=")} {
			if !strings.HasSuffix(read(t, file), "\n"+text) {
				t.Errorf("%s does not follow the secret", file)
			}
		}
		return pass
	}

	setup(t, files)
	run(t, 0, "", "generate")
	pass := expect("")
	out := run(t, 0, "", "rotate", "db.env:PASS")
	expect(pass)
	if strings.Count(out, "updated") != 3 {
		t.Errorf("each copy is updated once:\n%s", out)
	}
	run(t, 0, "", "check", "--strict")

	// The file in the middle is not on this machine: its spec says what it would hold.
	pass = expect("")
	if err := os.Remove("api.env"); err != nil {
		t.Fatal(err)
	}
	run(t, 0, "", "rotate", "db.env:PASS")
	pass = expect(pass)

	// A copy in the middle that has drifted stops everything.
	run(t, 0, "", "generate")
	if err := os.WriteFile("api.env", []byte(fmt.Sprintf(url, "stale")), 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, 2, "", "rotate", "db.env:PASS")
	if !strings.Contains(read(t, "db.env"), pass) {
		t.Error("a refused rotation changed the source")
	}
}

func TestCheckOneVariant(t *testing.T) {
	setup(t, map[string]string{".env.example": "# @env type=int\nA=1\n", ".env": "A=x\n", ".env.local": "A=2\n"})
	run(t, 0, "", "check", ".env.local")
	run(t, 1, "", "check", ".env")
	if out := run(t, 0, "", "scan"); !strings.Contains(out, ".env.example -> .env") || !strings.Contains(out, ".env.local: overrides .env") {
		t.Error(out)
	}
}
