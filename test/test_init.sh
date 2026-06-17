#!/bin/bash
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
cd "$work"

# Use a clean HOME so no user config overrides the default template.
export HOME="$work/home"
mkdir -p "$HOME"

assert_success "$MDTYPST" init new.md
assert_file new.md "scaffold created"
assert_contains new.md "title:" "scaffold has frontmatter"
# Refuses to overwrite.
assert_failure "$MDTYPST" init new.md
# Scaffold compiles end-to-end.
assert_success "$MDTYPST" compile new.md new.pdf
assert_file new.pdf "scaffold compiles to pdf"
finish
