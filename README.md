# agents-md-by-stack

Generate and verify minimal, evidence-backed `AGENTS.md` files for Go, Rust, JVM, and .NET repositories by reading manifests, Makefiles, and CI configurations without executing code.

## Install

```bash
go install github.com/Trysac/sk024-agents-md-by-stack/cmd/amd@latest
```

## Usage

Detect stack and verified commands, generate a minimal `AGENTS.md`, or verify an existing file:

```bash
amd detect ./my-repo --format md
amd gen ./my-repo --max-lines 40 --out AGENTS.md --format json
amd verify ./my-repo --file AGENTS.md --format md
```

Example library usage:

```go
rep, err := agentsmdbystack.Detect("./my-repo", agentsmdbystack.Options{})
if err != nil {
	panic(err)
}
out, _ := agentsmdbystack.FormatReport(rep, "md")
fmt.Print(out)
```

Example output (`amd verify ./my-repo --format md`):

```markdown
# Report: verify

- **Repo**: `my-repo`
- **Stack**: `go`
- **Detected stacks**: `go`
- **Findings**: 0

## Manifests

- `go.mod:1`

## Verified Commands

- **build**: `go build ./...` (source: `go.mod:1`)
- **test**: `go test ./...` (source: `Makefile:5`)
- **lint**: `make lint` (source: `Makefile:7`)
```

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Verified with no findings |
| `1` | One or more rule findings (`SK024-R01` through `SK024-R06`) |
| `2` | Usage error or unreadable input |
