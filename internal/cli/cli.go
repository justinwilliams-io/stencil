package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/justinwilliams-io/stencil/internal/generate"
	"github.com/justinwilliams-io/stencil/internal/infer"
	"github.com/justinwilliams-io/stencil/internal/util"
	"github.com/justinwilliams-io/stencil/internal/version"
)

var (
	flagLang      string
	flagName      string
	flagOut       string
	flagStdin     bool
	flagNullable  string
	flagPackage   string
	flagJustTypes bool
)

// Execute runs the root command.
func Execute() error {
	root := &cobra.Command{
		Use:           "stencil [flags] [files...]",
		Short:         "Generate idiomatic types from JSON samples",
		Long:          `stencil infers a schema from one or more JSON samples and generates types for target languages.`,
		Version:       version.Short(),
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.ArbitraryArgs,
		RunE:          run,
	}
	root.SetVersionTemplate("{{.Version}}\n")

	root.Flags().StringVarP(&flagLang, "lang", "l", "ts", "target languages (comma-separated): ts, go")
	root.Flags().StringVarP(&flagName, "name", "n", "Root", "root type name")
	root.Flags().StringVarP(&flagOut, "out", "o", "", "output file or directory (default: stdout)")
	root.Flags().BoolVar(&flagStdin, "stdin", false, "read JSON from stdin")
	root.Flags().StringVar(&flagNullable, "nullable", "union", "null handling: union|optional|strict")
	root.Flags().StringVar(&flagPackage, "package", "", "package name for Go output (default: types)")
	root.Flags().BoolVar(&flagJustTypes, "just-types", true, "only generate types (no serializers)")

	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintln(cmd.OutOrStdout(), version.String())
		},
	})

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return err
	}
	return nil
}

type genResult struct {
	lang string
	ext  string
	code string
}

func run(cmd *cobra.Command, args []string) error {
	nullable, err := infer.ParseNullableMode(flagNullable)
	if err != nil {
		return err
	}
	langs, err := generate.ParseLangs(flagLang)
	if err != nil {
		return err
	}

	docs, err := readInputs(args)
	if err != nil {
		return err
	}
	if len(docs) == 0 {
		return fmt.Errorf("no input: provide JSON files, --stdin, or pipe data")
	}

	name := flagName
	if !cmd.Flags().Changed("name") {
		if derived := deriveName(args); derived != "" {
			name = derived
		}
	}
	if name == "" {
		name = "Root"
	}

	sch, err := infer.FromDocuments(docs, infer.Options{
		Name:     name,
		Nullable: nullable,
	})
	if err != nil {
		return err
	}

	opts := generate.Options{
		Package:   flagPackage,
		JustTypes: flagJustTypes,
		Nullable:  string(nullable),
	}

	var results []genResult
	for _, lang := range langs {
		code, ext, err := generate.Run(lang, sch, opts)
		if err != nil {
			return fmt.Errorf("%s: %w", lang, err)
		}
		results = append(results, genResult{lang: lang, ext: ext, code: code})
	}

	if flagOut == "" {
		for i, r := range results {
			if i > 0 {
				sep := "//"
				if r.lang == "go" {
					sep = "//"
				}
				fmt.Fprintf(cmd.OutOrStdout(), "\n%s --- %s ---\n\n", sep, r.lang)
			}
			fmt.Fprint(cmd.OutOrStdout(), r.code)
		}
		return nil
	}

	return writeOutputs(flagOut, sch.Name, results)
}

func readInputs(files []string) ([][]byte, error) {
	var docs [][]byte

	useStdin := flagStdin
	if !useStdin && len(files) == 0 {
		stat, err := os.Stdin.Stat()
		if err == nil && (stat.Mode()&os.ModeCharDevice) == 0 {
			useStdin = true
		}
	}

	if useStdin {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, fmt.Errorf("read stdin: %w", err)
		}
		docs = append(docs, data)
	}

	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		docs = append(docs, data)
	}
	return docs, nil
}

func deriveName(files []string) string {
	if len(files) != 1 {
		return ""
	}
	base := filepath.Base(files[0])
	ext := filepath.Ext(base)
	base = strings.TrimSuffix(base, ext)
	if base == "" || base == "." {
		return ""
	}
	return util.PascalCase(base)
}

func writeOutputs(out, rootName string, results []genResult) error {
	info, err := os.Stat(out)
	isDir := err == nil && info.IsDir()
	if strings.HasSuffix(out, string(filepath.Separator)) || strings.HasSuffix(out, "/") {
		isDir = true
	}
	if len(results) > 1 {
		isDir = true
	}

	if !isDir && len(results) == 1 {
		dir := filepath.Dir(out)
		if dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		return os.WriteFile(out, []byte(results[0].code), 0o644)
	}

	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for _, r := range results {
		name := rootName
		if name == "" {
			name = "Root"
		}
		filename := util.PascalCase(name) + r.ext
		if len(results) > 1 {
			filename = util.PascalCase(name) + "." + r.lang + r.ext
		}
		// Go files conventionally lowercase.
		if r.lang == "go" && len(results) == 1 {
			filename = strings.ToLower(util.PascalCase(name)) + r.ext
		}
		path := filepath.Join(out, filename)
		if err := os.WriteFile(path, []byte(r.code), 0o644); err != nil {
			return err
		}
	}
	return nil
}
