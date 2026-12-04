#!/bin/sh
set -eu

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: extract-all.sh <repo> [stack]" >&2
  exit 2
fi

repo="$1"
req_stack=""
if [ "$#" -eq 2 ]; then
  req_stack="$2"
fi

if [ ! -d "$repo" ]; then
  echo "error: repository not found: $repo" >&2
  exit 2
fi

stacks=""
if [ -f "$repo/go.mod" ]; then stacks="${stacks} go"; fi
if [ -f "$repo/Cargo.toml" ]; then stacks="${stacks} rust"; fi
if [ -f "$repo/pom.xml" ] || [ -f "$repo/build.gradle" ] || [ -f "$repo/build.gradle.kts" ]; then stacks="${stacks} jvm"; fi
for f in "$repo"/*.sln "$repo"/*.csproj "$repo"/*/*.csproj "$repo"/*/*/*.csproj; do
  if [ -f "$f" ]; then
    stacks="${stacks} dotnet"
    break
  fi
done

count="0"
chosen=""
for s in $stacks; do
  count=$((count + 1))
  chosen="$s"
done

if [ -n "$req_stack" ]; then
  chosen="$req_stack"
elif [ "$count" -ne 1 ]; then
  echo ".:1: SK024-R05 stack not detected or ambiguous ($stacks)"
  exit 1
fi

echo "stack: $chosen"
switch_stack="$chosen"
if [ "$switch_stack" = "go" ]; then
  echo "# AGENTS.md <!-- source: go.mod:1 -->"
  echo "- Stack: \`go\` <!-- source: go.mod:1 -->"
  echo "- Build: \`go build ./...\` <!-- source: go.mod:1 -->"
  echo "- Test: \`go test ./...\` <!-- source: go.mod:1 -->"
  echo "- Lint: \`go vet ./...\` <!-- source: go.mod:1 -->"
elif [ "$switch_stack" = "rust" ]; then
  echo "# AGENTS.md <!-- source: Cargo.toml:1 -->"
  echo "- Stack: \`rust\` <!-- source: Cargo.toml:1 -->"
  echo "- Build: \`cargo build\` <!-- source: Cargo.toml:1 -->"
  echo "- Test: \`cargo test\` <!-- source: Cargo.toml:1 -->"
elif [ "$switch_stack" = "jvm" ]; then
  if [ -f "$repo/gradlew" ]; then
    echo "# AGENTS.md <!-- source: gradlew:1 -->"
    echo "- Stack: \`jvm\` <!-- source: gradlew:1 -->"
    echo "- Build: \`./gradlew build\` <!-- source: gradlew:1 -->"
    echo "- Test: \`./gradlew test\` <!-- source: gradlew:1 -->"
  else
    echo "# AGENTS.md <!-- source: pom.xml:1 -->"
    echo "- Stack: \`jvm\` <!-- source: pom.xml:1 -->"
    echo "- Build: \`mvn compile\` <!-- source: pom.xml:1 -->"
    echo "- Test: \`mvn test\` <!-- source: pom.xml:1 -->"
  fi
elif [ "$switch_stack" = "dotnet" ]; then
  echo "# AGENTS.md <!-- source: App.sln:1 -->"
  echo "- Stack: \`dotnet\` <!-- source: App.sln:1 -->"
  echo "- Build: \`dotnet build\` <!-- source: App.sln:1 -->"
  echo "- Test: \`dotnet test\` <!-- source: App.sln:1 -->"
fi
