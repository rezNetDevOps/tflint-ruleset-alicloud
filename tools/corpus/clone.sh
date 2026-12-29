#!/usr/bin/env bash
# Clone one repository of the corpus. Usage: clone.sh <directory> <owner/name>
set -eu

target="$1/$2"
[ -d "$target" ] && exit 0

for attempt in 1 2; do
  rm -rf "$target.tmp"
  if git clone --quiet --depth 1 "https://github.com/$2.git" "$target.tmp"; then
    mv "$target.tmp" "$target"
    exit 0
  fi
done
echo "failed to clone $2" >&2
exit 1
