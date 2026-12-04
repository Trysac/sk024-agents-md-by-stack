# Pro Rules Catalog (`SK024-R01`..`SK024-R06`)

## SK024-R01: Command Not in Manifests, Makefile, or CI

### Before
```markdown
# AGENTS.md <!-- source: go.mod:1 -->
- Lint: `golangci-lint run --fast` <!-- source: go.mod:1 -->
```

### After
```markdown
# AGENTS.md <!-- source: go.mod:1 -->
- Lint: `make lint` <!-- source: Makefile:7 -->
```

## SK024-R02: Line Without Verifiable Source

### Before
```markdown
# AGENTS.md
- Test: `cargo test`
```

### After
```markdown
# AGENTS.md <!-- source: Cargo.toml:1 -->
- Test: `cargo test` <!-- source: Cargo.toml:1 -->
```

## SK024-R03: Generic Filler Section

### Before
```markdown
- Please write clean code and follow best practices. <!-- source: go.mod:1 -->
```

### After
Remove the line completely; keep only concrete commands.

## SK024-R04: File Above 40-Line Cap

### Before
A 95-line `AGENTS.md` duplicating architecture essays and directory trees.

### After
A 12-line `AGENTS.md` listing stack, manifests, and verified build/test/lint commands.

## SK024-R05: Stack Not Detected or Multiple Stacks Unchosen

### Before
Running generation in an empty directory or polyglot monorepo without `--stack`.

### After
Pass `--stack go`, `--stack rust`, `--stack jvm`, or `--stack dotnet`.

## SK024-R06: Network or Destructive Command Without Marker

### Before
```markdown
- Reset: `rm -rf ./target` <!-- source: Makefile:12 -->
```

### After
```markdown
- Reset: `make clean` (`rm -rf ./target`) [UNSAFE: CONFIRMED] <!-- source: Makefile:12 -->
```
