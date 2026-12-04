# Rules Reference

Every rule enforced by `agents-md-by-stack` has a stable identifier, severity `error`, and deterministic check.

## SK024-R01 — Unverified Command

- **What**: A shell command in `AGENTS.md` does not appear in any repository manifest, `Makefile`, script, or CI workflow.
- **Why**: Hallucinated or outdated commands waste agent context tokens and cause immediate tool execution failures.
- **Fix**: Replace the command with one extracted from `Makefile`, CI workflows, or the stack's manifest (`amd detect <repo>`).
- **Heuristic caveat**: Inline backtick spans starting with known build/test tool binaries (`go`, `cargo`, `mvn`, `./gradlew`, `dotnet`, `make`, etc.) are treated as candidate commands.

## SK024-R02 — Missing Verifiable Source

- **What**: A non-empty line in `AGENTS.md` lacks a `<!-- source: file:line -->` (or `(source: file:line)`) annotation, or points to a non-existent file/line.
- **Why**: Every claim in the agent context file must be traceable to a real line in the repository.
- **Fix**: Add `<!-- source: path/to/file:line -->` referencing the exact manifest, `Makefile`, or workflow line.
- **Heuristic caveat**: Empty lines and Markdown code-fence delimiters (` ``` `) are exempt.

## SK024-R03 — Generic Filler Section

- **What**: The file contains generic advice such as `"write clean code"`, `"follow best practices"`, or `"keep it simple"`.
- **Why**: Generic filler inflates context cost (~20% increase observed in benchmarks) and lowers task completion accuracy.
- **Fix**: Remove generic prose and keep only concrete build, test, and lint commands.
- **Heuristic caveat**: Matches known boilerplate instructions case-insensitively.

## SK024-R04 — File Exceeds Maximum Line Budget

- **What**: The generated or verified `AGENTS.md` has more lines than `--max-lines` (default `40`).
- **Why**: Long context files dilute attention and increase per-turn token usage.
- **Fix**: Trim non-essential sections so the file stays within 40 lines.
- **Heuristic caveat**: Counts total lines separated by LF.

## SK024-R05 — Stack Not Detected or Ambiguous

- **What**: No supported stack manifest (`go.mod`, `Cargo.toml`, `pom.xml`, `build.gradle*`, `*.csproj`, `*.sln`) was found, or multiple stacks were found without `--stack`.
- **Why**: Guessing a stack produces invalid commands.
- **Fix**: Run in a Go, Rust, JVM, or .NET repository root, or pass `--stack <go|rust|jvm|dotnet>`.
- **Heuristic caveat**: Scans up to depth 3 skipping vendor, build, and `testdata` directories.

## SK024-R06 — Unmarked Network or Destructive Command

- **What**: A command uses network transfer (`curl`, `wget`, `ssh`, `nc`) or destructive operations (`rm -rf`, `git reset --hard`, `git push --force`) without an explicit `[UNSAFE: CONFIRMED]` marker.
- **Why**: Automated coding agents should not run destructive or network-fetching commands unless explicitly reviewed and marked by a human.
- **Fix**: Remove the unsafe command from `AGENTS.md`, or append `[UNSAFE: CONFIRMED]` after human verification.
- **Heuristic caveat**: Scans line text for destructive and network command tokens.
