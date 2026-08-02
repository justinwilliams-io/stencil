# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] - 2026-08-02

### Added

- Python dataclass generator (`-l py` / `-l python`)
- Java POJO generator with Jackson annotations (`-l java`)
- C# class generator with System.Text.Json attributes (`-l cs` / `-l csharp` / `-l c#`)
- Interactive terminal flow: `stencil sample.json` shows inferred shape, asks for a type name, prints code, then asks whether to write a file
- `-y` / `--yes` to skip prompts for scripts/CI
- `util.SnakeCase` for Python/Go-style file and field names
- `--package` extended to Java packages and C# namespaces

### Changed

- Supported languages: TypeScript, Go, Python, Java, C#
- Multi-language directory output uses idiomatic filenames per target (e.g. `user.go`, `user.py`, `User.java`)
- Interactive mode prompts only for type name and file write; language/package/nullable stay optional flags with defaults

## [0.2.0] - 2026-07-31

### Added

- Go struct generator (`-l go` / `-l golang`)
- `--package` flag honored for Go output
- GitHub Actions CI (test, vet, build, smoke)
- `stencil version` subcommand and `-v` / `--version`

### Changed

- Supported languages: TypeScript and Go

## [0.1.0] - 2026-07-31

### Added

- CLI: infer types from one or more JSON samples
- Intermediate language-agnostic schema (IR)
- Multi-sample merge (optional fields, type unions)
- TypeScript interface generator
- Null handling modes: `union`, `optional`, `strict`
- stdin / file inputs and optional `-o` output
- MIT license

[Unreleased]: https://github.com/justinwilliams-io/stencil/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/justinwilliams-io/stencil/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/justinwilliams-io/stencil/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/justinwilliams-io/stencil/releases/tag/v0.1.0
