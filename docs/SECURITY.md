# Security Policy & Threat Model

## Threat Model

`agents-md-by-stack` processes untrusted repository files (`AGENTS.md`, `Makefile`, CI workflows, and build manifests).

### Guarantees

1. **Never executes repository code**: Commands in `Makefile`, `gradlew`, `Cargo.toml`, or `AGENTS.md` are parsed strictly as text and never executed.
2. **No network or environment access**: Neither the Go library nor the POSIX `sh` scripts perform network calls or read environment variables.
3. **Bounded resource consumption**: Every inspected file is capped at `MaxInputBytes` (1 MiB) and repository traversal is capped at depth 3 and `MaxScannedRepoFiles` (512 files).
4. **Destructive command detection (`SK024-R06`)**: Flags `rm -rf`, `curl`, `wget`, `git reset --hard`, and `git push --force` unless explicitly marked with `[UNSAFE: CONFIRMED]`.
