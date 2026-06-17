#!/bin/bash
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
make_stub_typst "$work/bin"
export PATH="$work/bin:$PATH"

# All three present → check succeeds.
cat > "$work/bin/typst" <<'STUB'
#!/bin/bash
case "$1" in
  fonts) printf '%s\n' "$STUB_FONTS_LINES" ;;
esac
exit 0
STUB
chmod +x "$work/bin/typst"

export STUB_FONTS_LINES=$'Equity OT A\nConcourse OT 3\nTriplicate OT B\nArial'
assert_success "$MDTYPST" check

export STUB_FONTS_LINES=$'Arial\nGeorgia'
assert_failure "$MDTYPST" check
finish
