# Before and After Examples by Stack

## Go Repository with Makefile

### Before (Bloated & Unverified — Triggers R01, R02, R03)
```markdown
# Project Guidelines
Always write clean code and follow best practices.
Run tests with `go test -race ./pkg/...` and lint with `golint ./...`.
```

### After (Verified — 0 Findings)
```markdown
# AGENTS.md <!-- source: go.mod:1 -->
- Stack: `go` <!-- source: go.mod:1 -->
- Manifest: `go.mod` <!-- source: go.mod:1 -->
## Commands <!-- source: Makefile:1 -->
- Build: `go build ./...` <!-- source: Makefile:2 -->
- Test: `go test ./...` <!-- source: Makefile:5 -->
- Lint: `make lint` <!-- source: Makefile:7 -->
```

## Rust Repository with CI

### Before (Missing Sources & Hallucinated Flags)
```markdown
# Rust Agent Context
Use `cargo nextest run` for testing.
```

### After (Verified Against Cargo.toml and CI)
```markdown
# AGENTS.md <!-- source: Cargo.toml:1 -->
- Stack: `rust` <!-- source: Cargo.toml:1 -->
- Manifest: `Cargo.toml` <!-- source: Cargo.toml:1 -->
## Commands <!-- source: Cargo.toml:1 -->
- Build: `cargo build` <!-- source: Cargo.toml:1 -->
- Test: `cargo test` <!-- source: .github/workflows/ci.yml:7 -->
- Lint: `cargo clippy -- -D warnings` <!-- source: .github/workflows/ci.yml:8 -->
```
