#!/usr/bin/env bash
# Run the plugin over the repositories in repos.txt and write a JSON report.
# Usage: run.sh [report file]
#
# Fails on ERROR issues and TFLint errors that are not in allowlist.txt.
# Set CORPUS_DIR to keep the clones and reuse them in the next run.
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
report="${1:-$here/report.json}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

corpus="${CORPUS_DIR:-$work/corpus}"
mkdir -p "$corpus" "$work/plugins"
# TFLint prints paths relative to the working directory only if neither is a symlink.
corpus="$(cd "$corpus" && pwd -P)"

(cd "$here/../.." && go build -o "$work/plugins/tflint-ruleset-alicloud" .)

export GIT_TERMINAL_PROMPT=0
xargs -P 8 -n 1 "$here/clone.sh" "$corpus" < "$here/repos.txt"

# TFLint exits with 1 on errors and 2 on issues. Both are in the JSON output.
(cd "$corpus" && TFLINT_PLUGIN_DIR="$work/plugins" tflint --recursive \
  --config "$here/tflint.hcl" --format json) > "$work/result.json" || [ $? -le 2 ]

jq --rawfile allowlist "$here/allowlist.txt" -f "$here/report.jq" "$work/result.json" > "$work/report.json"
mv "$work/report.json" "$report"

jq -r '
  (.findings | group_by([.severity, .rule])[] | "\(length)\t\(.[0].severity)\t\(.[0].rule)"),
  "",
  (.failures[] | "FAIL \(.path):\(.line) \(.rule): \(.message | split("\n") | map(select(. != "")) | .[1] // .[0])"),
  (.unused_allowlist[] | "UNUSED allow-list entry: \(.rule) \(.path)"),
  "\(.failures | length) not in the allow-list"
' "$report"

jq -e '.failures == []' "$report" > /dev/null
