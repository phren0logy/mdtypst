#!/bin/bash
# A RELATIVE letterhead.logo path must resolve relative to the .md (not the
# template directory). Regression test for the module-relative image() bug.
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
export HOME="$work/home"; mkdir -p "$HOME"   # isolate from real ~/.config/mdtypst
cd "$work"

# A minimal valid 1x1 PNG placed beside the .md, referenced by a RELATIVE path.
base64 -d > logo.png <<'B64'
iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4//8/AAX+Av4N70a4AAAAAElFTkSuQmCC
B64

cat > doc.md <<'MD'
---
title: "Logo Test"
show-cover: true
letterhead:
  name: "Acme"
  logo: logo.png
---
# Body
Some content.
MD

assert_success "$MDTYPST" compile doc.md out.pdf
assert_file out.pdf "compiles with a relative letterhead.logo"
finish
