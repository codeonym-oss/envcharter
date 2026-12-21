package contract

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncodeRoundTrips(t *testing.T) {
	for _, v := range []string{"", "plain", "a b", "a # b", "#x", `a"b`, "pa$HOME", "${X}", "$$", `back\slash`, "tab\there", "`id`", "é", "a=b", "https://u:p@h/?a=1&b=2"} {
		enc, err := Encode(v)
		if err != nil {
			t.Errorf("Encode(%q): %v", v, err)
			continue
		}
		if got, hazards := Decode(enc); got != v || len(hazards) > 0 {
			t.Errorf("%q written as %s reads back as %q, hazards %v", v, enc, got, hazards)
		}
	}
	for _, v := range []string{"it's $5", "a\nb", `end $\`, "'"} {
		if enc, err := Encode(v); err == nil {
			t.Errorf("Encode(%q) = %s, want an error", v, enc)
		}
	}
}

func TestDirectiveBindsAcrossComments(t *testing.T) {
	doc := Parse("\ufeff# @env type=int\r\n\r\n# prose\r\nA=1\r\nB=2\r\n")
	if doc.Get("A").Directive.Type != "int" || doc.Get("B").Directive.Type != "" || doc.Get("A").Value != "1" || len(doc.Problems) > 0 {
		t.Errorf("%+v %+v", doc.Get("A"), doc.Problems)
	}
	if doc := Parse("# @environment is prose\nA=1"); len(doc.Problems) > 0 {
		t.Errorf("prose was read as a directive: %v", doc.Problems)
	}
}

// Whatever Decode accepts without a hazard must reach a container unchanged.
func TestAgreesWithDockerCompose(t *testing.T) {
	if exec.Command("docker", "compose", "version").Run() != nil {
		t.Skip("docker compose is not installed")
	}
	raws := []string{"plain", "a b c", "value# x", `"a # b"`, `"a" # note`, `'pa${FOO}ss'`, `'a\nb'`, `a\nb`, `a"b`, "it's",
		"a$ b", "a$1b", "a$", "a$(id)", "", `""`, "'a \"q\" b'", "a=b=c", "  padded  ", "a,b;c|d&e", "{'k': [1, 2]}", "a@b:c/d?e%20", "\"it's\""}
	var file strings.Builder
	for i, raw := range raws {
		fmt.Fprintf(&file, "K%d=%s\n", i, raw)
	}
	fmt.Fprintf(&file, "export E=1\n")
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.env"), []byte(file.String()), 0o600)
	os.WriteFile(filepath.Join(dir, "c.yaml"), []byte("services: {a: {image: x, env_file: [a.env]}}\n"), 0o600)
	cmd := exec.Command("docker", "compose", "-f", filepath.Join(dir, "c.yaml"), "config", "--format", "json")
	cmd.Env = append(os.Environ(), "FOO=expanded")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var conf struct {
		Services map[string]struct{ Environment map[string]string }
	}
	if err := json.Unmarshal(out, &conf); err != nil {
		t.Fatal(err)
	}
	env := conf.Services["a"].Environment
	for _, e := range Parse(file.String()).Entries {
		if len(e.Hazards) > 0 {
			t.Errorf("%s=%s is reported as a hazard: %v", e.Key, e.Raw, e.Hazards)
		}
		// config prints a literal $ as $$.
		if got := strings.ReplaceAll(env[e.Key], "$$", "$"); got != e.Value {
			t.Errorf("%s: compose reads %q, envcharter %q", e.Raw, got, e.Value)
		}
	}
}
