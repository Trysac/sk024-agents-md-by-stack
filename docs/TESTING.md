# Testing Strategy

## Test Tiers

1. **Unit & Rule Coverage (`agentsmdbystack_test.go`)**: Exercises `Detect`, `Generate`, `Verify`, `FormatReport`, and `RunCLI` across positive and negative fixtures for all six rules (`SK024-R01`..`SK024-R06`) and all four stacks (`go`, `rust`, `jvm`, `dotnet`).
2. **Fixture Materialization**: Manifests inside `testdata/fixtures/` are stored with `.txt` suffixes (`go.mod.txt`, `Cargo.toml.txt`, `build.gradle.txt`, `*.csproj.txt`) and special folders with `.dir` suffixes (`.github.dir`). `materializeFixture` restores their real names inside `t.TempDir()` before running each test.
3. **Determinism Verification**: Runs `gen` and `verify` twice on identical inputs and asserts byte-for-byte identical JSON and Markdown outputs.
4. **Lite Skill Integration**: Executes `skill/agents-md-by-stack/scripts/detect.sh` and `verify.sh` under POSIX `sh` to verify standalone operation without compiling Go.
