---
name: agents-md-by-stack
description: "Generate a minimal, verified AGENTS.md for Go, Rust, JVM or .NET repos by reading the project: real build, test and lint commands, no generic filler. Use when creating or auditing agent context files."
---

# agents-md-by-stack (Pro)

Complete multi-stack workflow, deep extractors, before/after remediation patterns, and verification templates for generating and auditing minimal, source-verified `AGENTS.md` and `CLAUDE.md` files.

## When to Use

- Generating a minimal `AGENTS.md` or `CLAUDE.md` for Go, Rust, JVM (Maven/Gradle), or .NET repositories.
- Auditing existing agent context files against `SK024-R01` through `SK024-R06`.
- Compressing bloated, generic agent instructions into <=40 source-linked lines.

## Pro Agent Flow

1. **Detect Stack & Wrapper Scripts**: Run `sh pro/agents-md-by-stack/scripts/extract-all.sh <repo>` or `amd detect <repo>` to identify stack manifests (`go.mod`, `Cargo.toml`, `pom.xml`, `build.gradle`, `*.csproj`, `*.sln`), wrapper scripts (`./gradlew`, `./mvnw`), `Makefile` targets, and CI workflow steps.
2. **Extract Verified Commands**: Collect build, test, and lint commands with exact `file:line` sources.
3. **Draft Minimal Context File**: Compose `AGENTS.md` using only verified facts and `<!-- source: file:line -->` annotations on every line.
4. **Verify Rules SK024-R01..R06**: Run `sh pro/agents-md-by-stack/scripts/audit.sh <repo> AGENTS.md` or `amd verify <repo> --file AGENTS.md`.
5. **Ask Only Missing Facts**: Query the developer only when ambiguity remains (e.g., multi-stack repository without a primary target).
6. **Emit Verification Report**: Populate `pro/agents-md-by-stack/templates/report.md` with findings and line budget metrics.
