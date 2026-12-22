// Package docs holds the documentation site. Its test keeps the reference
// complete and the example specs valid.
package docs

import (
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/codeonym-oss/envcharter/internal/cli"
	"github.com/codeonym-oss/envcharter/internal/contract"
)

func headings(t *testing.T, path string) []string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range regexp.MustCompile("(?m)^##+ `?([^`\n\r]+)").FindAllStringSubmatch(string(text), -1) {
		out = append(out, m[1])
	}
	return out
}

func same(t *testing.T, page string, documented, want []string) {
	t.Helper()
	for _, w := range want {
		if !slices.Contains(documented, w) {
			t.Errorf("%s has no heading for %s", page, w)
		}
	}
	for _, d := range documented {
		if !slices.Contains(want, d) {
			t.Errorf("%s describes %s, which does not exist", page, d)
		}
	}
}

func TestReferenceIsComplete(t *testing.T) {
	var codes, findings, directives []string
	for code := range contract.Codes {
		codes = append(codes, code)
	}
	for _, h := range headings(t, "reference/findings.md") {
		if strings.HasPrefix(h, "E-") || strings.HasPrefix(h, "W-") {
			findings = append(findings, h)
		}
	}
	same(t, "findings.md", findings, codes)

	for name := range contract.Docs {
		directives = append(directives, name)
	}
	documented := slices.DeleteFunc(headings(t, "reference/directives.md"), func(h string) bool {
		return strings.ToLower(h) != h // section titles
	})
	same(t, "directives.md", documented, directives)

	help, err := os.CreateTemp(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer help.Close()
	cli.Main([]string{"help"}, "", os.Stdin, help, io.Discard)
	text, err := os.ReadFile(help.Name())
	if err != nil {
		t.Fatal(err)
	}
	page := headings(t, "reference/cli.md")
	for _, m := range regexp.MustCompile(`(?m)^  ([a-z]+)  `).FindAllStringSubmatch(string(text), -1) {
		if m[1] != "version" && !slices.Contains(page, m[1]) {
			t.Errorf("cli.md has no heading for %s", m[1])
		}
	}
}

func TestExamplesAreValid(t *testing.T) {
	var out strings.Builder
	if code := cli.Main([]string{"lint", "--strict", "examples"}, "", os.Stdin, &out, &out); code != 0 {
		t.Error(out.String())
	}
}
