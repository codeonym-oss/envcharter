package project

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const specSuffix = ".spec.env"

// Templates are the suffixes of files that show what an env file looks like.
var Templates = []string{".example", ".sample", ".template", ".dist"}

// notEnvRE matches endings that make NAME.env.ENDING something else: a backup,
// an encrypted copy, or code such as vite.env.ts.
var notEnvRE = regexp.MustCompile(`(?i)^(|.*~|(bak|backup).*|old|orig|save|sw[op]|tmp|rej|vault|enc|gpg|age|asc|zip|gz|tgz|tar|[cm]?[jt]sx?|json5?|ya?ml|toml|ini|py|rb|go|php|sh|md|txt|html|css|map|lock)$`)

// IsEnv reports whether path is named like an env file: NAME.env, or NAME.env
// with suffixes such as .local or .example. NAME can be empty.
func IsEnv(path string) bool {
	name := filepath.Base(path)
	if strings.HasSuffix(name, ".env") {
		return true
	}
	_, suffixes, ok := cutLast(name, ".env.")
	return ok && !slices.ContainsFunc(strings.Split(suffixes, "."), notEnvRE.MatchString)
}

func cutLast(s, sep string) (before, after string, ok bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}

// IsSpecName reports whether path is named *.spec.env or .spec.env.
func IsSpecName(path string) bool { return strings.HasSuffix(filepath.Base(path), specSuffix) }

// templateOf returns the env file a template such as .env.example stands for.
func templateOf(path string) (string, bool) {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext), slices.Contains(Templates, ext) && IsEnv(path)
}

// IsTemplate reports whether path is named like .env.example.
func IsTemplate(path string) bool {
	_, ok := templateOf(path)
	return ok
}

// baseOf returns the env file a variant overrides: .env for .env.local and
// .local.env, ui.env for ui.env.prod and ui.prod.env.
func baseOf(path string) (string, bool) {
	dir, name := filepath.Split(path)
	if stem, ok := strings.CutSuffix(name, ".env"); ok {
		before, _, ok := cutLast(stem, ".")
		return dir + before + ".env", ok
	}
	return strings.TrimSuffix(path, filepath.Ext(path)), IsEnv(path)
}
