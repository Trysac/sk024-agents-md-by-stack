#!/bin/sh
set -eu

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: verify.sh <repo> [file]" >&2
  exit 2
fi

repo="$1"
target="AGENTS.md"
if [ "$#" -eq 2 ]; then
  target="$2"
fi

if [ ! -d "$repo" ]; then
  echo "error: directory not found: $repo" >&2
  exit 2
fi

file_path="$repo/$target"
if [ -f "$target" ]; then
  file_path="$target"
fi

if [ ! -f "$file_path" ]; then
  echo "error: target file not found: $target" >&2
  exit 2
fi

findings="0"

if ! sh "$(dirname "$0")/detect.sh" "$repo" >/dev/null 2>&1; then
  echo "$target:1: SK024-R05 stack not detected or ambiguous"
  findings="1"
fi

line_count=$(awk 'END { print NR }' "$file_path")
if [ "$line_count" -gt 40 ]; then
  echo "$target:41: SK024-R04 file has $line_count lines, exceeding max limit of 40"
  findings="1"
fi

known_cmds=$(sh "$(dirname "$0")/detect.sh" "$repo" 2>/dev/null | sed -n 's/^command: \(.*\) (source: .*)$/\1/p' || true)

lnum="0"
while IFS= read -r line || [ -n "$line" ]; do
  lnum=$((lnum + 1))
  trimmed=$(printf '%s' "$line" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')
  if [ -z "$trimmed" ]; then
    continue
  fi
  case "$trimmed" in
    \`\`\`*) continue ;;
  esac

  if ! printf '%s' "$line" | grep -Eq '<!-- source: [^[:space:]>]+:[0-9]+ -->'; then
    echo "$target:$lnum: SK024-R02 line is missing a verifiable source reference"
    findings="1"
  fi

  if printf '%s' "$line" | grep -Eiq 'write clean code|follow best practices|keep it simple'; then
    echo "$target:$lnum: SK024-R03 generic filler phrase detected"
    findings="1"
  fi

  if printf '%s' "$line" | grep -Eq 'rm -rf|curl |wget |git reset --hard|git push --force'; then
    if ! printf '%s' "$line" | grep -Fq '[UNSAFE: CONFIRMED]'; then
      echo "$target:$lnum: SK024-R06 network or destructive command included without [UNSAFE: CONFIRMED]"
      findings="1"
    fi
  fi

  cmd=$(printf '%s' "$line" | sed -n 's/.*`\([^`]*\)`.*/\1/p')
  if [ -n "$cmd" ]; then
    case "$cmd" in
      go\ *|cargo\ *|mvn\ *|./mvnw\ *|gradle\ *|./gradlew\ *|dotnet\ *|make\ *)
        if ! printf '%s\n' "$known_cmds" | grep -Fxq "$cmd"; then
          echo "$target:$lnum: SK024-R01 command '$cmd' was not found in repository manifests, Makefile, or CI"
          findings="1"
        fi
        ;;
    esac
  fi
done < "$file_path"

if [ "$findings" -ne 0 ]; then
  exit 1
fi
exit 0
