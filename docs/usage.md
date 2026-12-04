# CLI and Library Usage

`agents-md-by-stack` (`amd`) statically inspects a repository root to detect its stack (`go`, `rust`, `jvm`, or `dotnet`), extract real commands from manifests, `Makefile`, and CI workflows, generate a concise `AGENTS.md`, and verify existing agent context files.

## Commands

### `amd detect <repo>`

Scans `<repo>` for stack manifests (`go.mod`, `Cargo.toml`, `pom.xml`, `build.gradle`, `build.gradle.kts`, `*.csproj`, `*.sln`, `Directory.Build.props`), `Makefile`, and `.github/workflows/*.yml`.

Flags:
- `--stack <go|rust|jvm|dotnet>`: disambiguate when a repository contains multiple stacks.
- `--format <json|md>`: output format (default `json`).

### `amd gen <repo>`

Composes a minimal `AGENTS.md` draft where every line carries a `<!-- source: file:line -->` reference.

Flags:
- `--max-lines <int>`: maximum allowed lines in the generated file (default `40`).
- `--out <path>`: write the generated `AGENTS.md` to `<path>`.
- `--stack <go|rust|jvm|dotnet>`: select stack in multi-stack repositories.
- `--format <json|md>`: report output format (default `json`).

### `amd verify <repo>`

Verifies `AGENTS.md` (or `CLAUDE.md`) against rules `SK024-R01` through `SK024-R06`.

Flags:
- `--file <path>`: path to the context file to verify (defaults to `AGENTS.md` or `CLAUDE.md` in `<repo>`).
- `--max-lines <int>`: maximum allowed lines (default `40`).
- `--stack <go|rust|jvm|dotnet>`: select stack in multi-stack repositories.
- `--format <json|md>`: report output format (default `json`).

## Exit Codes

- `0`: Completed with zero findings.
- `1`: One or more findings (`SK024-R01`..`SK024-R06`) were detected.
- `2`: Invalid CLI arguments, missing files, or input exceeding safety limits.
