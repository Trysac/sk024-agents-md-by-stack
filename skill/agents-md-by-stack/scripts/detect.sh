#!/bin/sh
set -eu

if [ "$#" -lt 1 ] || [ "$#" -gt 1 ]; then
  echo "usage: detect.sh <repo>" >&2
  exit 2
fi

repo="$1"
if [ ! -d "$repo" ]; then
  echo "error: directory not found: $repo" >&2
  exit 2
fi

stacks=""
manifests=""

if [ -f "$repo/go.mod" ]; then
  stacks="${stacks} go"
  manifests="${manifests} go.mod:1"
fi

if [ -f "$repo/Cargo.toml" ]; then
  stacks="${stacks} rust"
  manifests="${manifests} Cargo.toml:1"
fi

if [ -f "$repo/pom.xml" ] || [ -f "$repo/build.gradle" ] || [ -f "$repo/build.gradle.kts" ]; then
  stacks="${stacks} jvm"
  if [ -f "$repo/pom.xml" ]; then
    manifests="${manifests} pom.xml:1"
  fi
  if [ -f "$repo/build.gradle" ]; then
    manifests="${manifests} build.gradle:1"
  fi
  if [ -f "$repo/build.gradle.kts" ]; then
    manifests="${manifests} build.gradle.kts:1"
  fi
fi

dotnet_found="0"
for f in "$repo"/*.sln "$repo"/*.csproj "$repo"/*/*.csproj "$repo"/*/*/*.csproj; do
  if [ -f "$f" ]; then
    dotnet_found="1"
    rel="${f#"$repo"/}"
    manifests="${manifests} ${rel}:1"
  fi
done
if [ "$dotnet_found" = "1" ]; then
  stacks="${stacks} dotnet"
fi

count="0"
chosen=""
for s in $stacks; do
  count=$((count + 1))
  chosen="$s"
done

if [ "$count" -eq 0 ]; then
  echo ".:1: SK024-R05 no supported stack detected (expected Go, Rust, JVM, or .NET manifest)"
  exit 1
fi

if [ "$count" -gt 1 ]; then
  echo ".:1: SK024-R05 multiple stacks detected ($stacks); choose one stack"
  exit 1
fi

echo "stack: $chosen"
for m in $manifests; do
  echo "manifest: $m"
done

if [ -f "$repo/Makefile" ]; then
  awk '
    /^[A-Za-z0-9_.-]+[[:space:]]*:/ {
      split($0, a, ":")
      if (substr(a[1], 1, 1) != ".") {
        print "command: make " a[1] " (source: Makefile:" NR ")"
      }
    }
    /^\t/ {
      line = $0
      sub(/^\t+@?/, "", line)
      print "command: " line " (source: Makefile:" NR ")"
    }
  ' "$repo/Makefile"
fi

for wf in "$repo"/.github/workflows/*.yml "$repo"/.github/workflows/*.yaml; do
  if [ -f "$wf" ]; then
    rel="${wf#"$repo"/}"
    awk -v file="$rel" '
      /run:/ {
        line = $0
        sub(/^[[:space:]]*-?[[:space:]]*run:[[:space:]]*/, "", line)
        if (line != "|" && line != ">" && length(line) > 0) {
          print "command: " line " (source: " file ":" NR ")"
        }
      }
    ' "$wf"
  fi
done

switch_stack="$chosen"
if [ "$switch_stack" = "go" ]; then
  echo "command: go build ./... (source: go.mod:1)"
  echo "command: go test ./... (source: go.mod:1)"
  echo "command: go vet ./... (source: go.mod:1)"
elif [ "$switch_stack" = "rust" ]; then
  echo "command: cargo build (source: Cargo.toml:1)"
  echo "command: cargo test (source: Cargo.toml:1)"
elif [ "$switch_stack" = "jvm" ]; then
  if [ -f "$repo/gradlew" ]; then
    echo "command: ./gradlew build (source: gradlew:1)"
    echo "command: ./gradlew test (source: gradlew:1)"
  elif [ -f "$repo/pom.xml" ]; then
    echo "command: mvn test (source: pom.xml:1)"
  else
    echo "command: gradle test (source: build.gradle:1)"
  fi
elif [ "$switch_stack" = "dotnet" ]; then
  echo "command: dotnet build (source: App.sln:1)"
  echo "command: dotnet test (source: App.sln:1)"
fi

exit 0
