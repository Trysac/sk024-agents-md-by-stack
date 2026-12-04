# Minimal AGENTS.md Checklist (Lite)

## Rules Checked

- **SK024-R01**: Every command in `AGENTS.md` exists in repository manifests, `Makefile`, or CI workflows.
- **SK024-R02**: Every non-empty line carries a `<!-- source: file:line -->` comment pointing to a real file and line.
- **SK024-R03**: No generic filler phrases (`write clean code`, `follow best practices`, `keep it simple`).
- **SK024-R04**: Total line count is at most 40 lines.
- **SK024-R05**: Exactly one supported stack (`go`, `rust`, `jvm`, `dotnet`) is detected or selected.
- **SK024-R06**: No unmarked network or destructive commands (`curl`, `wget`, `rm -rf`, `git reset --hard`).

## Minimal Template

```markdown
# AGENTS.md <!-- source: go.mod:1 -->
- Stack: `go` <!-- source: go.mod:1 -->
- Manifest: `go.mod` <!-- source: go.mod:1 -->
## Commands <!-- source: Makefile:1 -->
- Build: `go build ./...` <!-- source: Makefile:2 -->
- Test: `go test ./...` <!-- source: Makefile:5 -->
- Lint: `make lint` <!-- source: Makefile:7 -->
```
