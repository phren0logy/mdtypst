#!/bin/bash
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
make_stub_typst "$work/bin"
export PATH="$work/bin:$PATH"
export STUB_LOG="$work/typst.log"
# Use a clean HOME so no user config overrides the default template.
export HOME="$work/home"
mkdir -p "$HOME"
cd "$work"
cat > doc.md <<'MD'
---
title: "T"
---
# Hi
MD

assert_success "$MDTYPST" watch doc.md out.pdf
assert_file ".doc.mdtypst.typ" "driver generated for watch"
assert_contains "$STUB_LOG" "watch --root /" "typst watch with --root / invoked"
assert_contains "$STUB_LOG" ".doc.mdtypst.typ" "driver filename present in watch invocation"
assert_contains "$STUB_LOG" "out.pdf" "output file passed to typst watch"
assert_failure "$MDTYPST" watch doc.md out.html
finish
