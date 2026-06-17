#!/bin/bash
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
cd "$work"

# Use a clean HOME so no user config overrides the default template.
export HOME="$work/home"
mkdir -p "$HOME"

cat > doc.md <<'MD'
---
title: "T"
show-cover: true
---
# Hi
#lorem(400)
MD

# Real compile (uses installed typst; downloads cmarker on first run).
assert_success "$MDTYPST" compile doc.md out.pdf
assert_file out.pdf "pdf produced"
# HTML output is rejected before invoking typst.
assert_failure "$MDTYPST" compile doc.md out.html
finish
