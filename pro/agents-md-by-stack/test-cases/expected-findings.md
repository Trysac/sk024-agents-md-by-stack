# Pro Test Cases and Expected Findings

| Case | Input Summary | Expected Finding | Exit Code |
|---|---|---|---|
| 1. Go + Makefile | `go.mod` + `Makefile` with `lint` target | None (`go test ./...` and `make lint` detected) | `0` |
| 2. Rust + CI | `Cargo.toml` + CI workflow with `cargo clippy` | None (`cargo test` and `cargo clippy` detected) | `0` |
| 3. Gradle Wrapper | `build.gradle` + `gradlew` | None (`./gradlew build` and `./gradlew test` selected) | `0` |
| 4. .NET Multi-project | `App.sln` + two `.csproj` files | None (`dotnet test` at root) | `0` |
| 5. Invented Command | `AGENTS.md` with `cargo clippy` in a Go repo | `SK024-R01` | `1` |
| 6. No Manifests | Empty folder without manifests | `SK024-R05` | `1` |
| 7. Over 40 Lines | 41-line `AGENTS.md` | `SK024-R04` | `1` |
