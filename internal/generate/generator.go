package generate

import (
	"fmt"
	"strings"

	"github.com/justinwilliams-io/stencil/internal/generate/csharp"
	"github.com/justinwilliams-io/stencil/internal/generate/golang"
	"github.com/justinwilliams-io/stencil/internal/generate/java"
	"github.com/justinwilliams-io/stencil/internal/generate/python"
	"github.com/justinwilliams-io/stencil/internal/generate/typescript"
	"github.com/justinwilliams-io/stencil/internal/schema"
)

// Options shared by language generators.
type Options struct {
	Package   string
	JustTypes bool
	Nullable  string
}

// Generator produces source code from an intermediate schema.
type Generator interface {
	Name() string
	FileExtension() string
	Generate(s *schema.Schema, opts Options) (string, error)
}

type tsAdapter struct {
	typescript.Generator
}

func (a tsAdapter) Generate(s *schema.Schema, _ Options) (string, error) {
	return a.Generator.Generate(s)
}

type goAdapter struct {
	golang.Generator
}

func (a goAdapter) Generate(s *schema.Schema, opts Options) (string, error) {
	return a.Generator.Generate(s, golang.Options{Package: opts.Package})
}

type pyAdapter struct {
	python.Generator
}

func (a pyAdapter) Generate(s *schema.Schema, opts Options) (string, error) {
	return a.Generator.Generate(s, python.Options{Package: opts.Package})
}

type javaAdapter struct {
	java.Generator
}

func (a javaAdapter) Generate(s *schema.Schema, opts Options) (string, error) {
	return a.Generator.Generate(s, java.Options{Package: opts.Package})
}

type csAdapter struct {
	csharp.Generator
}

func (a csAdapter) Generate(s *schema.Schema, opts Options) (string, error) {
	return a.Generator.Generate(s, csharp.Options{Package: opts.Package})
}

// Registry of built-in generators.
var registry = map[string]Generator{
	"ts":         tsAdapter{},
	"typescript": tsAdapter{},
	"go":         goAdapter{},
	"golang":     goAdapter{},
	"py":         pyAdapter{},
	"python":     pyAdapter{},
	"java":       javaAdapter{},
	"cs":         csAdapter{},
	"csharp":     csAdapter{},
	"c#":         csAdapter{},
}

var supportedLangs = "ts, go, py, java, cs"

// Canonical maps aliases to the short language key used in filenames/separators.
var canonical = map[string]string{
	"typescript": "ts",
	"golang":     "go",
	"python":     "py",
	"csharp":     "cs",
	"c#":         "cs",
}

// Get returns a generator by language key.
func Get(lang string) (Generator, error) {
	key := strings.ToLower(strings.TrimSpace(lang))
	g, ok := registry[key]
	if !ok {
		return nil, fmt.Errorf("unsupported language %q (supported: %s)", lang, supportedLangs)
	}
	return g, nil
}

// ParseLangs splits a comma-separated language list.
func ParseLangs(s string) ([]string, error) {
	if strings.TrimSpace(s) == "" {
		return []string{"ts"}, nil
	}
	parts := strings.Split(s, ",")
	var out []string
	seen := map[string]bool{}
	for _, p := range parts {
		p = strings.ToLower(strings.TrimSpace(p))
		if p == "" {
			continue
		}
		if _, err := Get(p); err != nil {
			return nil, err
		}
		if c, ok := canonical[p]; ok {
			p = c
		}
		if seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	if len(out) == 0 {
		return []string{"ts"}, nil
	}
	return out, nil
}

// SupportedLangs returns the human-readable supported language list.
func SupportedLangs() string {
	return supportedLangs
}

// Run generates code for one language.
func Run(lang string, s *schema.Schema, opts Options) (string, string, error) {
	g, err := Get(lang)
	if err != nil {
		return "", "", err
	}
	code, err := g.Generate(s, opts)
	if err != nil {
		return "", "", err
	}
	return code, g.FileExtension(), nil
}
