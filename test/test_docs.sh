#!/bin/bash
source "$(dirname "$0")/helpers.sh"
assert_no_file "$ROOT/template.typ" "old pandoc template removed"
assert_no_file "$ROOT/example.md"   "old example removed"
assert_contains "$ROOT/.gitignore" ".mdtypst.typ" "driver pattern ignored"
if grep -riqE 'pandoc' "$ROOT/README.md" "$ROOT/CLAUDE.md" "$ROOT/TEMPLATE_GUIDE.md" "$ROOT/config.toml.example"; then
  echo "  FAIL: stale pandoc reference in docs"; _fail=$((_fail+1))
else _pass=$((_pass+1)); fi
assert_contains "$ROOT/CLAUDE.md" "cmarker" "CLAUDE.md mentions cmarker"
finish
