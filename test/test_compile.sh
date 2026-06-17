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
Body.
MD
echo "HANDWRITTEN" > doc.typ   # must never be clobbered

assert_success "$MDTYPST" compile doc.md
assert_file    ".doc.mdtypst.typ" "driver generated beside md"
assert_contains ".doc.mdtypst.typ" '@preview/cmarker:0.1.8' "driver pins cmarker"
assert_contains ".doc.mdtypst.typ" 'read("doc.md")' "driver reads the md by basename"
assert_contains ".doc.mdtypst.typ" 'template as doc' "driver imports template"
assert_contains "doc.typ" "HANDWRITTEN" "hand-written .typ untouched"

# --- basename escaping: filename with a double quote ---
qname='weird".md'
printf '%s\n' '# Q' > "$qname"
assert_success "$MDTYPST" compile "$qname"
assert_file    '.weird".mdtypst.typ' "driver generated for quoted-name md"
assert_contains '.weird".mdtypst.typ' 'read("weird\".md")' "basename quote escaped in driver"

finish
