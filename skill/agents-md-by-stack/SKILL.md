---
name: agents-md-by-stack
description: "Generate a minimal, verified AGENTS.md for Go, Rust, JVM or .NET repos by reading the project: real build, test and lint commands, no generic filler. Use when creating or auditing agent context files."
---

# agents-md-by-stack (Lite)

Generate and verify a minimal `AGENTS.md` (maximum 40 lines) backed by real repository sources (`go.mod`, `Cargo.toml`, `pom.xml`, `build.gradle`, `*.csproj`, `Makefile`, and CI workflows).

## When to Use

- Creating a minimal `AGENTS.md` or `CLAUDE.md` for a Go, Rust, JVM, or .NET project.
- Extracting real build, test, and lint commands from manifests, `Makefile`, and CI.
- Auditing an existing `AGENTS.md` to remove generic filler and unverified commands.

## Agent Flow

1. Run `sh skill/agents-md-by-stack/scripts/detect.sh <repo>` to identify the stack and extract real commands with `file:line` sources.
2. Compose the `AGENTS.md` draft using only the discovered commands, annotating every line with `<!-- source: file:line -->`.
3. Run `sh skill/agents-md-by-stack/scripts/verify.sh <repo> [AGENTS.md]` to check rules `SK024-R01` through `SK024-R06`.
4. Ask the user only for details that cannot be inferred from the repository.
5. Deliver the verified `AGENTS.md` within the 40-line cap.

## Running the POSIX Scripts

```sh
sh skill/agents-md-by-stack/scripts/detect.sh /path/to/repo
sh skill/agents-md-by-stack/scripts/verify.sh /path/to/repo AGENTS.md
```

Exit codes:
- `0`: Verified, no findings.
- `1`: Findings printed as `file:line: RULE message`.
- `2`: Usage error.
