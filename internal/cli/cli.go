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
	"github.com/justinwilliams-io/stencil/internal/util"
	"github.com/justinwilliams-io/stencil/internal/version"
)

var (
	flagLang        string
	flagName        string
	flagOut         string
	flagStdin       bool
	flagNullable    string
	flagPackage     string
	flagJustTypes   bool
	flagInteractive bool
)

// Execute runs the root command.
func Execute() error {
	root := &cobra.Command{
		Use:           "stencil [flags] [files...]",
		Short:         "Generate idiomatic types from JSON samples",
		Long: `stencil infers a schema from one or more JSON samples and generates types for target languages.

Supported languages: ts, go, py, java, cs

Run with no arguments in a terminal to start an interactive session, or pass -i / --interactive.`,
		Version:       version.Short(),
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.ArbitraryArgs,
		RunE:          run,
	}
	root.SetVersionTemplate("{{.Version}}\n")

	root.Flags().StringVarP(&flagLang, "lang", "l", "ts", "target languages (comma-separated): ts, go, py, java, cs")
	root.Flags().StringVarP(&flagName, "name", "n", "Root", "root type name")
	root.Flags().StringVarP(&flagOut, "out", "o", "", "output file or directory (default: stdout)")
	root.Flags().BoolVar(&flagStdin, "stdin", false, "read JSON from stdin")
	root.Flags().StringVar(&flagNullable, "nullable", "union", "null handling: union|optional|strict")
	root.Flags().StringVar(&flagPackage, "package", "", "package/namespace (Go package, Java package, C# namespace; default: types/Types)")
	root.Flags().BoolVar(&flagJustTypes, "just-types", true, "only generate types (no serializers)")
	root.Flags().BoolVarP(&flagInteractive, "interactive", "i", false, "prompt for options interactively")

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
	// Interactive when forced, or when nothing was supplied and stdin is a TTY.
	if flagInteractive || shouldAutoInteractive(cmd, args) {
		if err := runInteractive(cmd, args); err != nil {
			return err
		}
		// runInteractive fills flags/args via side effects on package vars and returns
		// after generation; it performs the full pipeline itself.
		return nil
	}
	return runGenerate(cmd, args)
}

func shouldAutoInteractive(cmd *cobra.Command, args []string) bool {
	if flagStdin || len(args) > 0 {
		return false
	}
	// Any explicit non-default-ish flags mean the user is scripting; stay non-interactive.
	// Still allow auto-interactive when only version-like empty invocation.
	if cmd.Flags().Changed("lang") || cmd.Flags().Changed("name") ||
		cmd.Flags().Changed("out") || cmd.Flags().Changed("nullable") ||
		cmd.Flags().Changed("package") || cmd.Flags().Changed("just-types") ||
		cmd.Flags().Changed("stdin") {
		return false
	}
	stdinTTY := isTerminal(os.Stdin)
	stderrTTY := isTerminal(os.Stderr)
	return stdinTTY && stderrTTY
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
		return fmt.Errorf("no input: provide JSON files, --stdin, pipe data, or run interactively (-i)")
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
				fmt.Fprintf(cmd.OutOrStdout(), "\n// --- %s ---\n\n", r.lang)
			}
			fmt.Fprint(cmd.OutOrStdout(), r.code)
		}
		return nil
	}

	return writeOutputs(flagOut, sch.Name, results)
}

func runInteractive(cmd *cobra.Command, args []string) error {
	in := bufio.NewReader(os.Stdin)
	out := os.Stderr // prompts on stderr so stdout stays clean for piping code if desired

	fmt.Fprintln(out, "stencil interactive mode")
	fmt.Fprintln(out, "Press Enter to accept [defaults]. Ctrl-C to cancel.")
	fmt.Fprintln(out)

	// Input sources
	var files []string
	var jsonBlob string
	if len(args) > 0 {
		files = args
		fmt.Fprintf(out, "Using files: %s\n", strings.Join(files, ", "))
	} else {
		path := promptString(in, out, "JSON file path (leave empty to paste JSON)", "")
		if path != "" {
			files = []string{path}
		} else {
			fmt.Fprintln(out, "Paste JSON, then an empty line (or EOF):")
			jsonBlob = readMultiline(in)
			if strings.TrimSpace(jsonBlob) == "" {
				return fmt.Errorf("no JSON input provided")
			}
		}
	}

	defName := flagName
	if defName == "" || defName == "Root" {
		if d := deriveName(files); d != "" {
			defName = d
		} else {
			defName = "Root"
		}
	}
	name := promptString(in, out, "Root type name", defName)
	if name == "" {
		name = "Root"
	}

	lang := promptString(in, out, fmt.Sprintf("Language(s) (%s)", generate.SupportedLangs()), defaultLangForPrompt())
	if lang == "" {
		lang = "ts"
	}

	nullable := promptChoice(in, out, "Null handling", []string{"union", "optional", "strict"}, flagNullable)
	if nullable == "" {
		nullable = "union"
	}

	pkgDefault := flagPackage
	if pkgDefault == "" {
		pkgDefault = defaultPackageForLangs(lang)
	}
	pkg := promptString(in, out, "Package / namespace (Go, Java, C#)", pkgDefault)

	outPath := promptString(in, out, "Output path (file or dir; empty = stdout)", flagOut)

	// Apply into flag vars used by runGenerate.
	flagName = name
	flagLang = lang
	flagNullable = nullable
	flagPackage = pkg
	flagOut = outPath
	// Mark name as changed so deriveName is not reapplied incorrectly.
	_ = cmd.Flags().Set("name", name)

	if jsonBlob != "" {
		// Feed pasted JSON via a temp path through docs directly.
		nullableMode, err := infer.ParseNullableMode(flagNullable)
		if err != nil {
			return err
		}
		langs, err := generate.ParseLangs(flagLang)
		if err != nil {
			return err
		}
		sch, err := infer.FromDocuments([][]byte{[]byte(jsonBlob)}, infer.Options{
			Name:     flagName,
			Nullable: nullableMode,
		})
		if err != nil {
			return err
		}
		opts := generate.Options{
			Package:   flagPackage,
			JustTypes: flagJustTypes,
			Nullable:  string(nullableMode),
		}
		var results []genResult
		for _, l := range langs {
			code, ext, err := generate.Run(l, sch, opts)
			if err != nil {
				return fmt.Errorf("%s: %w", l, err)
			}
			results = append(results, genResult{lang: l, ext: ext, code: code})
		}
		if flagOut == "" {
			for i, r := range results {
				if i > 0 {
					fmt.Fprintf(cmd.OutOrStdout(), "\n// --- %s ---\n\n", r.lang)
				}
				fmt.Fprint(cmd.OutOrStdout(), r.code)
			}
			fmt.Fprintln(out, "\nDone (wrote to stdout).")
			return nil
		}
		if err := writeOutputs(flagOut, sch.Name, results); err != nil {
			return err
		}
		fmt.Fprintf(out, "\nWrote output to %s\n", flagOut)
		return nil
	}

	if err := runGenerate(cmd, files); err != nil {
		return err
	}
	if flagOut != "" {
		fmt.Fprintf(out, "\nWrote output to %s\n", flagOut)
	} else {
		fmt.Fprintln(out, "\nDone (wrote to stdout).")
	}
	return nil
}

func defaultLangForPrompt() string {
	if flagLang != "" {
		return flagLang
	}
	return "ts"
}

func defaultPackageForLangs(lang string) string {
	langs, err := generate.ParseLangs(lang)
	if err != nil || len(langs) == 0 {
		return "types"
	}
	for _, l := range langs {
		switch l {
		case "cs":
			return "Types"
		case "go", "java":
			return "types"
		}
	}
	return "types"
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

func promptChoice(in *bufio.Reader, out io.Writer, label string, choices []string, def string) string {
	fmt.Fprintf(out, "%s (%s) [%s]: ", label, strings.Join(choices, "|"), def)
	line, err := in.ReadString('\n')
	if err != nil && len(strings.TrimSpace(line)) == 0 {
		return def
	}
	line = strings.ToLower(strings.TrimSpace(line))
	if line == "" {
		return def
	}
	for _, c := range choices {
		if line == c {
			return c
		}
	}
	fmt.Fprintf(out, "  (unknown %q, using %s)\n", line, def)
	return def
}

func readMultiline(in *bufio.Reader) string {
	var b strings.Builder
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			if line != "" {
				b.WriteString(line)
			}
			break
		}
		// Empty line ends paste when we already have content.
		if strings.TrimRight(line, "\r\n") == "" && b.Len() > 0 {
			break
		}
		b.WriteString(line)
	}
	return b.String()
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
		// Conventional lowercase module/file names.
		return util.SnakeCase(rootName) + ext
	case "java", "cs":
		// Public type name should match the file name.
		return base + ext
	default:
		return base + ext
	}
}
