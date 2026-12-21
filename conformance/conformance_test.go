package conformance

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/codeonym-oss/envcharter/internal/contract"
	"github.com/codeonym-oss/envcharter/internal/project"
)

var update = flag.Bool("update", false, "rewrite expected.json")

type want struct {
	Code string `json:"code"`
	File string `json:"file"`
	Line int    `json:"line,omitempty"`
	Key  string `json:"key,omitempty"`
}

func TestConformance(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		dir := entry.Name()
		if !entry.IsDir() {
			continue
		}
		t.Run(dir, func(t *testing.T) {
			root, _ := filepath.Abs(dir)
			specs, _ := project.Discover(root)
			p := &project.Project{Specs: specs, Read: project.ReadFile}
			got := []want{}
			add := func(list []contract.Finding, err error) {
				if err != nil {
					t.Fatal(err)
				}
				for _, f := range list {
					rel, _ := filepath.Rel(root, f.File)
					got = append(got, want{f.Code, filepath.ToSlash(rel), f.Line, f.Key})
					if contract.Codes[f.Code] == "" {
						t.Errorf("%s is not documented", f.Code)
					}
				}
			}
			for _, s := range specs {
				add(p.Lint(s))
				files, err := p.Files(s)
				add(nil, err)
				for _, env := range files {
					list, _, err := p.Check(s, env)
					add(list, err)
				}
			}
			file := filepath.Join(dir, "expected.json")
			if *update {
				b, _ := json.MarshalIndent(got, "", "  ")
				os.WriteFile(file, append(b, '\n'), 0o644)
				return
			}
			var exp []want
			b, _ := os.ReadFile(file)
			if err := json.Unmarshal(b, &exp); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, exp) {
				t.Errorf("got  %v\nwant %v", got, exp)
			}
		})
	}
}
