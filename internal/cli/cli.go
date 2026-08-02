package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/justinwilliams-io/stencil/internal/generate"
	"github.com/justinwilliams-io/stencil/internal/infer"
	"github.com/justinwilliams-io/stencil/internal/schema"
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
	flagYes       bool
)

// Execute runs the root command.
func Execute() error {
	root := &cobra.Command{
		Use:   "stencil [flags] [files...]",
		Short: "Generate idiomatic types from JSON samples",
		Long: `stencil infers a schema from one or more JSON samples and generates types.

Supported languages: ts, go, py, java, cs

Basic use (interactive in a terminal):
  stencil path/to/sample.json

stencil reads the sample, shows the inferred shape, asks for a type name,
then asks whether to write the result to a file.

Scripting / CI (no prompts):
  stencil -n User -l go -o user.go --yes sample.json
  echo '{"id":1}' | stencil --stdin -n User`,
		Version:       version.Short(),
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.ArbitraryArgs,
		RunE:          run,
	}
	root.SetVersionTemplate("{{.Version}}\n")

	root.Flags().StringVarP(&flagLang, "lang", "l", "ts", "target languages (comma-separated): ts, go, py, java, cs")
	root.Flags().StringVarP(&flagName, "name", "n", "", "root type name (prompted interactively if omitted in a TTY)")
	root.Flags().StringVarP(&flagOut, "out", "o", "", "output file or directory (default: stdout, or prompt in a TTY)")
	root.Flags().BoolVar(&flagStdin, "stdin", false, "read JSON from stdin")
	root.Flags().StringVar(&flagNullable, "nullable", "union", "null handling: union|optional|strict")
	root.Flags().StringVar(&flagPackage, "package", "", "package/namespace for Go, Java, or C# (default: types/Types)")
	root.Flags().BoolVar(&flagJustTypes, "just-types", true, "only generate types (no serializers)")
	root.Flags().BoolVarP(&flagYes, "yes", "y", false, "non-interactive: accept defaults, never prompt")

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
	if interactiveEnabled() {
		return runInteractive(cmd, args)
	}
	return runGenerate(cmd, args)
}

// interactiveEnabled: terminal session and user did not opt into full batch mode.
func interactiveEnabled() bool {
	if flagYes {
		return false
	}
	if !isTerminal(os.Stdin) || !isTerminal(os.Stderr) {
		return false
	}
	// Piped JSON with --stdin in a weird hybrid: if stdin is TTY, --stdin alone is odd.
	// Non-TTY stdin is already handled above.
	return true
}

func isTerminal(f *os.File) bool {
	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}

func runGenerate(cmd *cobra.Command, args []string) error {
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
		return fmt.Errorf("no input: provide JSON files or --stdin / pipe data")
	}

	name := resolveName(cmd, args)
	sch, err := infer.FromDocuments(docs, infer.Options{
		Name:     name,
		Nullable: nullable,
	})
	if err != nil {
		return err
	}

	results, err := generateAll(sch, langs)
	if err != nil {
		return err
	}
	return emitResults(cmd, sch.Name, results)
}

func runInteractive(cmd *cobra.Command, args []string) error {
	in := bufio.NewReader(os.Stdin)
	errOut := os.Stderr

	docs, files, err := readInputsInteractive(in, args)
	if err != nil {
		return err
	}
	if len(docs) == 0 {
		return fmt.Errorf("no input: pass a JSON file path, e.g. stencil sample.json")
	}

	nullable, err := infer.ParseNullableMode(flagNullable)
	if err != nil {
		return err
	}
	langs, err := generate.ParseLangs(flagLang)
	if err != nil {
		return err
	}

	// Infer a provisional shape so we can show it before naming.
	probeName := "Root"
	if d := deriveName(files); d != "" {
		probeName = d
	}
	if cmd.Flags().Changed("name") && flagName != "" {
		probeName = flagName
	}

	sch, err := infer.FromDocuments(docs, infer.Options{
		Name:     probeName,
		Nullable: nullable,
	})
	if err != nil {
		return err
	}

	fmt.Fprintln(errOut, "Inferred shape:")
	fmt.Fprint(errOut, formatShape(sch))
	fmt.Fprintln(errOut)

	// Name
	name := probeName
	if !cmd.Flags().Changed("name") || flagName == "" {
		name = promptString(in, errOut, "Type name", probeName)
		if name == "" {
			name = probeName
		}
		if name != sch.Name {
			sch, err = infer.FromDocuments(docs, infer.Options{
				Name:     name,
				Nullable: nullable,
			})
			if err != nil {
				return err
			}
		}
	} else {
		name = flagName
		if name != sch.Name {
			sch, err = infer.FromDocuments(docs, infer.Options{
				Name:     name,
				Nullable: nullable,
			})
			if err != nil {
				return err
			}
		}
	}

	results, err := generateAll(sch, langs)
	if err != nil {
		return err
	}

	// Always show the generated code on stdout first so the user sees it.
	for i, r := range results {
		if i > 0 {
			fmt.Fprintf(cmd.OutOrStdout(), "\n// --- %s ---\n\n", r.lang)
		}
		fmt.Fprint(cmd.OutOrStdout(), r.code)
	}

	// File write prompt (skip if -o already set).
	if cmd.Flags().Changed("out") && flagOut != "" {
		if err := writeOutputs(flagOut, sch.Name, results); err != nil {
			return err
		}
		fmt.Fprintf(errOut, "\nWrote %s\n", flagOut)
		return nil
	}

	if !promptYesNo(in, errOut, "Write to a file?", true) {
		fmt.Fprintln(errOut, "OK — left output on stdout only.")
		return nil
	}

	defPath := defaultOutPath(sch.Name, results)
	outPath := promptString(in, errOut, "Output path", defPath)
	if outPath == "" {
		outPath = defPath
	}
	if err := writeOutputs(outPath, sch.Name, results); err != nil {
		return err
	}
	fmt.Fprintf(errOut, "Wrote %s\n", outPath)
	return nil
}

func generateAll(sch *schema.Schema, langs []string) ([]genResult, error) {
	opts := generate.Options{
		Package:   flagPackage,
		JustTypes: flagJustTypes,
		Nullable:  flagNullable,
	}
	var results []genResult
	for _, lang := range langs {
		code, ext, err := generate.Run(lang, sch, opts)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", lang, err)
		}
		results = append(results, genResult{lang: lang, ext: ext, code: code})
	}
	return results, nil
}

func emitResults(cmd *cobra.Command, rootName string, results []genResult) error {
	if flagOut == "" {
		for i, r := range results {
			if i > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "\n// --- %s ---\n\n", r.lang)
			}
			fmt.Fprint(cmd.OutOrStdout(), r.code)
		}
		return nil
	}
	return writeOutputs(flagOut, rootName, results)
}

func resolveName(cmd *cobra.Command, args []string) string {
	if cmd.Flags().Changed("name") && flagName != "" {
		return flagName
	}
	if d := deriveName(args); d != "" {
		return d
	}
	if flagName != "" {
		return flagName
	}
	return "Root"
}

func defaultOutPath(rootName string, results []genResult) string {
	if len(results) == 0 {
		return util.SnakeCase(rootName) + ".txt"
	}
	if len(results) > 1 {
		// Directory for multi-lang.
		return util.SnakeCase(rootName) + "_types"
	}
	r := results[0]
	return outputFilename(rootName, r.lang, r.ext)
}

func formatShape(s *schema.Schema) string {
	s = schema.NormalizeSchema(s)
	var b strings.Builder
	root := s.Name
	if root == "" {
		root = "Root"
	}
	writeShapeType(&b, root, s.Root, 0)
	// Nested definitions (already named types pulled out of the tree).
	names := make([]string, 0, len(s.Definitions))
	for name := range s.Definitions {
		names = append(names, name)
	}
	// stable order
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			if names[j] < names[i] {
				names[i], names[j] = names[j], names[i]
			}
		}
	}
	for _, name := range names {
		b.WriteByte('\n')
		writeShapeType(&b, name, s.Definitions[name], 0)
	}
	return b.String()
}

func writeShapeType(b *strings.Builder, name string, t schema.Type, indent int) {
	pad := strings.Repeat("  ", indent)
	t = schema.Normalize(t)
	switch v := t.(type) {
	case schema.ObjectType:
		fmt.Fprintf(b, "%s%s\n", pad, name)
		for _, f := range v.Fields {
			opt := ""
			if f.Optional {
				opt = "?"
			}
			fmt.Fprintf(b, "%s  %s%s: %s\n", pad, f.Name, opt, shapeTypeInline(f.Type))
		}
	default:
		fmt.Fprintf(b, "%s%s = %s\n", pad, name, shapeTypeInline(t))
	}
}

func shapeTypeInline(t schema.Type) string {
	t = schema.Normalize(t)
	switch v := t.(type) {
	case schema.AnyType:
		return "any"
	case schema.NullType:
		return "null"
	case schema.BoolType:
		return "bool"
	case schema.StringType:
		return "string"
	case schema.IntegerType:
		return "int"
	case schema.NumberType:
		return "number"
	case schema.NamedType:
		return v.Name
	case schema.ArrayType:
		return "array<" + shapeTypeInline(v.Elem) + ">"
	case schema.ObjectType:
		return "object"
	case schema.UnionType:
		parts := make([]string, len(v.Variants))
		for i, x := range v.Variants {
			parts[i] = shapeTypeInline(x)
		}
		return strings.Join(parts, " | ")
	default:
		return "any"
	}
}

func promptString(in *bufio.Reader, out io.Writer, label, def string) string {
	if def != "" {
		fmt.Fprintf(out, "%s [%s]: ", label, def)
	} else {
		fmt.Fprintf(out, "%s: ", label)
	}
	line, err := in.ReadString('\n')
	if err != nil && len(strings.TrimSpace(line)) == 0 {
		return def
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def
	}
	return line
}

func promptYesNo(in *bufio.Reader, out io.Writer, label string, defYes bool) bool {
	hint := "Y/n"
	if !defYes {
		hint = "y/N"
	}
	fmt.Fprintf(out, "%s [%s]: ", label, hint)
	line, err := in.ReadString('\n')
	if err != nil && len(strings.TrimSpace(line)) == 0 {
		return defYes
	}
	line = strings.ToLower(strings.TrimSpace(line))
	if line == "" {
		return defYes
	}
	switch line {
	case "y", "yes":
		return true
	case "n", "no":
		return false
	default:
		return defYes
	}
}

func readInputsInteractive(in *bufio.Reader, files []string) (docs [][]byte, usedFiles []string, err error) {
	if len(files) > 0 {
		for _, path := range files {
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, nil, fmt.Errorf("read %s: %w", path, err)
			}
			docs = append(docs, data)
		}
		return docs, files, nil
	}
	if flagStdin {
		// Interactive + --stdin is unusual; read remaining stdin once.
		data, err := io.ReadAll(in)
		if err != nil {
			return nil, nil, fmt.Errorf("read stdin: %w", err)
		}
		return [][]byte{data}, nil, nil
	}
	// No files: ask once for a path.
	path := promptString(in, os.Stderr, "JSON file", "")
	if path == "" {
		return nil, nil, fmt.Errorf("no input: pass a JSON file path, e.g. stencil sample.json")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", path, err)
	}
	return [][]byte{data}, []string{path}, nil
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
		filename := outputFilename(name, r.lang, r.ext)
		path := filepath.Join(out, filename)
		if err := os.WriteFile(path, []byte(r.code), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func outputFilename(rootName, lang, ext string) string {
	base := util.PascalCase(rootName)
	switch lang {
	case "go", "py":
		return util.SnakeCase(rootName) + ext
	case "java", "cs":
		return base + ext
	default:
		return base + ext
	}
}
