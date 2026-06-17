#!/bin/bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export HOME="$(mktemp -d)"
out="$(mktemp -d)/report.pdf"
"$ROOT/mdtypst" compile "$ROOT/examples/report.md" "$out"
[ -s "$out" ] || { echo "FAIL: empty/no PDF"; exit 1; }
if command -v pdfinfo >/dev/null 2>&1; then
  pages="$(pdfinfo "$out" | awk '/^Pages:/ {print $2}')"
  echo "pages=$pages"
  [ "${pages:-0}" -ge 2 ] || { echo "FAIL: expected multi-page (cover + body), got $pages"; exit 1; }
fi
echo "SMOKE OK: $out"
