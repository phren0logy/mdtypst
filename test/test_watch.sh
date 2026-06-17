#!/bin/bash
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
make_stub_typst "$work/bin"
export PATH="$work/bin:$PATH"
export STUB_LOG="$work/typst.log"
cd "$work"
cat > doc.md <<'MD'
---
title: "T"
---
# Hi
MD

assert_success "$MDTYPST" watch doc.md out.pdf
assert_file ".doc.mdtypst.typ" "driver generated for watch"
assert_contains "$STUB_LOG" "watch --root / .doc.mdtypst.typ out.pdf" "single typst watch invoked with --root"
assert_failure "$MDTYPST" watch doc.md out.html
finish
