# Static, Source-Linked AGENTS.md Generation and Verification by Stack

Status: accepted (generated, pending human review)

## Context

Generic AGENTS.md generators include unverified commands and boilerplate advice that increase LLM token costs and reduce task success rates. Developers working in Go, Rust, JVM, and .NET repositories need a deterministic, zero-execution CLI and POSIX skill that extracts real build, test, and lint commands with exact file:line provenance.

## Decision

Implement a zero-dependency Go library (package agentsmdbystack) and CLI (amd / agents-md-by-stack) alongside POSIX sh Lite/Pro scripts. Read manifests, Makefiles, and CI workflows with strict size and file-count bounds, annotate every generated line with <!-- source: file:line -->, and verify rules SK024-R01 through SK024-R06 with deterministic JSON and Markdown outputs.

## Consequences

Every line in a generated or verified AGENTS.md is traceable to a repository file and line, no untrusted code or network command is ever executed, and both the compiled CLI and standalone POSIX sh scripts enforce identical exit codes (0, 1, 2).
