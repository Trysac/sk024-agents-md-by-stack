#!/bin/sh
set -eu

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: audit.sh <repo> [file]" >&2
  exit 2
fi

repo="$1"
target="AGENTS.md"
if [ "$#" -eq 2 ]; then
  target="$2"
fi

file_path="$repo/$target"
if [ ! -f "$file_path" ]; then
  echo "error: missing file $file_path" >&2
  exit 2
fi

findings="0"
line_count=$(awk 'END { print NR }' "$file_path")
if [ "$line_count" -gt 40 ]; then
  echo "$target:41: SK024-R04 file has $line_count lines, exceeding max limit of 40"
  findings="1"
fi

lnum="0"
while IFS= read -r line || [ -n "$line" ]; do
  lnum=$((lnum + 1))
  if [ -z "$line" ]; then
    continue
  fi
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
      echo "$target:$lnum: SK024-R06 network or destructive command without [UNSAFE: CONFIRMED]"
      findings="1"
    fi
  fi
done < "$file_path"

if [ "$findings" -ne 0 ]; then
  exit 1
fi
exit 0
