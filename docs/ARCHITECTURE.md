# Architecture

## Overview

`agents-md-by-stack` (`sk024`) is structured as a zero-dependency Go library (`package agentsmdbystack`) with thin CLI wrappers under `cmd/amd` and `cmd/agents-md-by-stack`, plus a standalone POSIX `sh` Lite skill under `skill/agents-md-by-stack/`.

## Components

1. **Repository Scanner (`scanRepository`)**: Walks the repository up to a bounded depth (3 levels) and bounded file count (`MaxScannedRepoFiles = 512`), reading each manifest, `Makefile`, and CI workflow through `readBoundedFile` (`MaxInputBytes = 1 MiB`).
2. **Command Extractor (`extractRepoCommands`)**: Extracts build, test, and lint commands with exact `file:line` provenance from `Makefile` targets/recipes, `.github/workflows/*.yml` steps, and stack manifests (`go.mod`, `Cargo.toml`, `pom.xml`, `build.gradle*`, `gradlew`, `mvnw`, `*.csproj`, `*.sln`).
3. **Draft Generator (`Generate`)**: Produces a deterministic,<=40-line `AGENTS.md` with `<!-- source: file:line -->` annotations on every line.
4. **Rule Verifier (`Verify`)**: Enforces `SK024-R01` through `SK024-R06` and sorts findings deterministically by file, line, rule ID, and message.
